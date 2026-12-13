package main

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"testing"
)

func TestEquipmentDraftLifecycle(t *testing.T) {
	db, server, path, primary, secondary := fixtureServer(t)
	amina := signInTest(t, server, fixtureEmail, primary)
	omar := signInTest(t, server, secondFixtureEmail, secondary)
	const endpoint = "/api/murabaha/drafts"
	body := []byte(`{"itemId":"SP-E-LAPTOP"}`)
	get := func(path string, cookie *http.Cookie) *http.Response {
		return callTest(t, server, http.MethodGet, path, nil, cookie)
	}
	post := func(body []byte, cookie *http.Cookie) *http.Response {
		return callTest(t, server, http.MethodPost, endpoint, body, cookie)
	}
	exec := func(stmt string) {
		t.Helper()
		if _, err := db.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	statusTest(t, get("/api/equipment", nil), http.StatusUnauthorized)
	statusTest(t, post(body, nil), http.StatusUnauthorized)
	statusTest(t, get(endpoint, nil), http.StatusUnauthorized)
	if got := decodeTest[map[string][]equipmentDraft](t, get(endpoint, amina), http.StatusOK)["drafts"]; got == nil || len(got) != 0 {
		t.Fatalf("expected an empty draft list: %+v", got)
	}
	exec(`INSERT INTO equipment VALUES ('UNOWNED', 'Not bank-owned', '/assets/work-laptop-kit.png', 0, 1, 0, 1)`)
	items := decodeTest[map[string][]equipmentItem](t, get("/api/equipment", amina), http.StatusOK)["items"]
	if len(items) != 1 || items[0].ID != "SP-E-LAPTOP" || items[0].ImagePath != "/assets/work-laptop-kit.png" {
		t.Fatalf("unexpected eligible catalogue: %+v", items)
	}
	statusTest(t, post([]byte(`{"itemId":"UNOWNED"}`), amina), http.StatusNotFound)
	statusTest(t, post([]byte(`{"itemId":"SP-E-LAPTOP","costFils":1}`), amina), http.StatusBadRequest)
	exec(`CREATE TRIGGER test_draft_event_failure BEFORE INSERT ON murabaha_draft_events
		BEGIN SELECT RAISE(ABORT, 'draft audit rollback test'); END`)
	statusTest(t, post(body, amina), http.StatusInternalServerError)
	if got := decodeTest[map[string][]equipmentDraft](t, get(endpoint, amina), http.StatusOK)["drafts"]; len(got) != 0 {
		t.Fatalf("draft remained after event failure: %+v", got)
	}
	exec(`DROP TRIGGER test_draft_event_failure`)
	created := decodeTest[draftDetail](t, post(body, amina), http.StatusCreated)
	if created.Reference == "" || created.Item.CostFils != 400000 || created.Item.ProfitFils != 40000 || created.TotalFils != 440000 ||
		created.FeeFils != 0 || created.UpfrontFils != 0 || created.Status != "draft" || created.Currency != "AED" ||
		!slices.Equal(created.Installments, []int64{110000, 110000, 110000, 110000}) ||
		!slices.Equal(created.Events, []draftEvent{{Kind: "created", OccurredAt: created.CreatedAt}}) {
		t.Fatalf("incorrect draft and estimate: %+v", created)
	}
	resource := endpoint + "/" + created.Reference
	statusTest(t, get(resource, nil), http.StatusUnauthorized)
	statusTest(t, get(resource, omar), http.StatusNotFound)
	if got := decodeTest[map[string][]equipmentDraft](t, get(endpoint, omar), http.StatusOK)["drafts"]; len(got) != 0 {
		t.Fatalf("another owner can list drafts: %+v", got)
	}
	if got := decodeTest[map[string][]equipmentDraft](t, get(endpoint, amina), http.StatusOK)["drafts"]; len(got) != 1 || got[0] != created.equipmentDraft {
		t.Fatalf("missing saved draft: %+v", got)
	}
	exec(`UPDATE equipment SET cost_fils = 500000, bank_owned = 0 WHERE id = 'SP-E-LAPTOP'`)
	statusTest(t, post(body, amina), http.StatusNotFound)
	if got := decodeTest[accountList](t, get("/api/accounts", amina), http.StatusOK); got.TotalFils != 950000 || got.Accounts[0].BalanceFils != 750000 || got.Accounts[1].BalanceFils != 200000 {
		t.Fatalf("draft changed deposit balances: %+v", got)
	}
	if got := decodeTest[[]activityItem](t, get("/api/activity", amina), http.StatusOK); len(got) != 0 {
		t.Fatalf("draft appeared as posted banking activity: %+v", got)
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
	s := httptest.NewServer(newHandler(opened, "draft-restart"))
	defer s.Close()
	got := decodeTest[draftDetail](t, callTest(t, s, http.MethodGet, resource, nil, amina), http.StatusOK)
	if !reflect.DeepEqual(got, created) {
		t.Fatalf("estimate or history changed after restart: %+v", got)
	}
}

func TestEquipmentEstimateRemainderAndLimits(t *testing.T) {
	v := equipmentDraft{Item: equipmentItem{CostFils: 101, ProfitFils: 0, InstallmentCount: 4}}
	got, ok := draftEstimate(v)
	if !ok || !slices.Equal(got.Installments, []int64{26, 25, 25, 25}) {
		t.Fatalf("lost a remainder fil: %+v", got)
	}
	v.Item.CostFils, v.Item.ProfitFils = maxEstimateFils, 1
	if _, ok := draftEstimate(v); ok {
		t.Fatal("accepted an unsafe AED total")
	}
}
