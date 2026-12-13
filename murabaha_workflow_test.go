package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestMurabahaWorkflow(t *testing.T) {
	db, server, path, primary, secondary := fixtureServer(t)
	amina := signInTest(t, server, fixtureEmail, primary)
	omar := signInTest(t, server, secondFixtureEmail, secondary)
	const drafts = "/api/murabaha/drafts"
	created := decodeTest[draftDetail](t, callTest(t, server, http.MethodPost, drafts,
		[]byte(`{"itemId":"SP-E-LAPTOP"}`), amina), http.StatusCreated)
	resource := drafts + "/" + created.Reference
	actions := resource + "/actions"
	post := func(action string, cookie *http.Cookie) *http.Response {
		body, err := json.Marshal(map[string]string{"action": action})
		if err != nil {
			t.Fatal(err)
		}
		return callTest(t, server, http.MethodPost, actions, body, cookie)
	}
	expect := func(action string, cookie *http.Cookie, code int) {
		t.Helper()
		decodeTest[map[string]string](t, post(action, cookie), code)
	}
	expect("submitted", nil, http.StatusUnauthorized)
	expect("submitted", omar, http.StatusNotFound)
	expect("created", amina, http.StatusBadRequest)
	expect("possession_recorded", amina, http.StatusConflict)
	decodeTest[map[string]string](t, callTest(t, server, http.MethodPost, actions,
		[]byte(`{"action":"submitted","actor":"bank"}`), amina), http.StatusBadRequest)

	if _, err := db.Exec(`CREATE TRIGGER test_workflow_failure BEFORE INSERT ON murabaha_draft_events
		WHEN NEW.kind = 'submitted' BEGIN SELECT RAISE(ABORT, 'workflow action rollback test'); END`); err != nil {
		t.Fatal(err)
	}
	expect("submitted", amina, http.StatusInternalServerError)
	got := decodeTest[draftDetail](t, callTest(t, server, http.MethodGet, resource, nil, amina), http.StatusOK)
	if !reflect.DeepEqual(got, created) {
		t.Fatalf("failed or invalid actions changed the draft: %+v", got)
	}
	if _, err := db.Exec(`DROP TRIGGER test_workflow_failure`); err != nil {
		t.Fatal(err)
	}

	steps := []string{"submitted", "verified", "supplier_purchased", "possession_recorded"}
	previous := created
	for i, step := range steps {
		if i+1 < len(steps) {
			expect(steps[i+1], amina, http.StatusConflict)
		}
		got := decodeTest[draftDetail](t, post(step, amina), http.StatusOK)
		if got.Status != step || len(got.Events) != i+2 || got.Events[i+1].Kind != step ||
			!reflect.DeepEqual(got.Events[:i+1], previous.Events) || got.TotalFils != 440000 {
			t.Fatalf("unexpected outcome for %s: %+v", step, got)
		}
		expect(step, amina, http.StatusConflict)
		previous = got
	}
	expect("submitted", amina, http.StatusConflict)
	expect("verified", omar, http.StatusNotFound)
	if got := decodeTest[accountList](t, callTest(t, server, http.MethodGet, "/api/accounts", nil, amina), http.StatusOK); got.TotalFils != 950000 {
		t.Fatalf("simulation changed account balances: %+v", got)
	}
	if got := decodeTest[[]activityItem](t, callTest(t, server, http.MethodGet, "/api/activity", nil, amina), http.StatusOK); len(got) != 0 {
		t.Fatalf("simulation posted banking activity: %+v", got)
	}
	server.Close()
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	opened, err := openDemoDB(t.Context(), path, "")
	if err != nil {
		t.Fatal(err)
	}
	defer opened.Close()
	restarted := httptest.NewServer(newHandler(opened, "workflow-restart"))
	defer restarted.Close()
	got = decodeTest[draftDetail](t, callTest(t, restarted, http.MethodGet, resource, nil, amina), http.StatusOK)
	if !reflect.DeepEqual(got, previous) {
		t.Fatalf("workflow changed after restart: %+v", got)
	}
}

func TestMurabahaConcurrentSubmission(t *testing.T) {
	_, server, _, password, _ := fixtureServer(t)
	cookie := signInTest(t, server, fixtureEmail, password)
	const drafts = "/api/murabaha/drafts"
	created := decodeTest[draftDetail](t, callTest(t, server, http.MethodPost, drafts,
		[]byte(`{"itemId":"SP-E-LAPTOP"}`), cookie), http.StatusCreated)
	resource := drafts + "/" + created.Reference
	statuses := make(chan int, 2)
	start := make(chan struct{})
	for range 2 {
		r := requestTest(t, server, http.MethodPost, resource+"/actions", []byte(`{"action":"submitted"}`), cookie)
		go func() {
			<-start
			response, err := server.Client().Do(r)
			if err != nil {
				t.Error(err)
				statuses <- 0
				return
			}
			defer response.Body.Close()
			statuses <- response.StatusCode
		}()
	}
	close(start)
	counts := map[int]int{}
	counts[<-statuses]++
	counts[<-statuses]++
	if counts[http.StatusOK] != 1 || counts[http.StatusConflict] != 1 {
		t.Fatalf("concurrent submission statuses: %v", counts)
	}
	got := decodeTest[draftDetail](t, callTest(t, server, http.MethodGet, resource, nil, cookie), http.StatusOK)
	if got.Status != "submitted" || len(got.Events) != 2 || got.Events[1].Kind != "submitted" {
		t.Fatalf("concurrent submission recorded an invalid history: %+v", got)
	}
}
