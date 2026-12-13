package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestMurabahaServicingHistory(t *testing.T) {
	db, fixture, path, primary, secondary := fixtureServer(t)
	var clock atomic.Int64
	clock.Store(time.Now().Unix())
	api := newCustomerAPI(db)
	api.now = func() time.Time { return time.Unix(clock.Load(), 0) }
	mux := http.NewServeMux()
	api.register(mux)
	api.registerEquipment(mux)
	api.registerOffers(mux)
	api.registerServicing(mux)
	server := httptest.NewServer(mux)
	defer server.Close()
	amina := signInTest(t, server, fixtureEmail, primary)
	draft := decodeTest[draftDetail](t, callTest(t, server, "POST", "/api/murabaha/drafts", []byte(`{"itemId":"SP-E-LAPTOP"}`), amina), 201)
	base := "/api/murabaha/drafts/" + draft.Reference
	for _, action := range []string{"submitted", "verified", "supplier_purchased", "possession_recorded"} {
		statusTest(t, callTest(t, server, "POST", base+"/actions", []byte(`{"action":"`+action+`"}`), amina), 200)
	}
	clock.Add(86400)
	amina = signInTest(t, server, fixtureEmail, primary)
	omar := signInTest(t, server, secondFixtureEmail, secondary)
	statusTest(t, callTest(t, server, "POST", base+"/offer/issue", nil, amina), 201)
	agreement := decodeTest[murabahaAgreement](t, callTest(t, server, "POST", base+"/offer/accept", []byte(`{"offerVersion":2}`), amina), 201)
	endpoint := "/api/murabaha/agreements/" + agreement.Reference + "/servicing-requests"
	type history struct {
		OfferVersion int
		Requests     []servicingRequest
	}
	initial := decodeTest[history](t, callTest(t, server, "GET", endpoint, nil, amina), 200)
	if initial.OfferVersion != 2 || initial.Requests == nil || len(initial.Requests) != 0 {
		t.Fatalf("incorrect initial history: %+v", initial)
	}
	body := func(version int, topic, key string) []byte {
		return fmt.Appendf(nil, `{"offerVersion":%d,"topic":%q,"submissionKey":%q}`, version, topic, key)
	}
	const key = "same-submission-key-001"
	payload := body(2, "schedule", key)
	for method, data := range map[string][]byte{"GET": nil, "POST": payload} {
		statusTest(t, callTest(t, server, method, endpoint, data, nil), 401)
		foreign := decodeTest[map[string]string](t, callTest(t, server, method, endpoint, data, omar), 404)
		missing := decodeTest[map[string]string](t, callTest(t, server, method, "/api/murabaha/agreements/unknown/servicing-requests", data, omar), 404)
		if !reflect.DeepEqual(foreign, missing) {
			t.Fatalf("%s leaks agreement ownership", method)
		}
	}
	for _, version := range []int{1, 3} {
		result := decodeTest[map[string]string](t, callTest(t, server, "POST", endpoint, body(version, "schedule", key), amina), 409)
		if result["reason"] != "wrong_agreement_version" {
			t.Fatalf("incorrect version error: %v", result)
		}
	}
	statusTest(t, callTest(t, server, "POST", endpoint, body(0, "schedule", key), amina), 400)
	statusTest(t, callTest(t, server, "POST", endpoint, body(2, "payment", key), amina), 400)
	statusTest(t, callTest(t, server, "POST", endpoint, body(2, "schedule", "short"), amina), 400)

	var responses [2]*http.Response
	var failures [2]error
	var group sync.WaitGroup
	for i := range responses {
		req := requestTest(t, server, "POST", endpoint, payload, amina)
		group.Go(func() { responses[i], failures[i] = server.Client().Do(req) })
	}
	group.Wait()
	var codes []int
	var items [2]servicingRequest
	for i, response := range responses {
		if failures[i] != nil {
			t.Fatal(failures[i])
		}
		codes = append(codes, response.StatusCode)
		items[i] = decodeTest[servicingRequest](t, response, response.StatusCode)
	}
	slices.Sort(codes)
	receipt := items[0]
	stamp := dubaiTimestamp(clock.Load())
	if !slices.Equal(codes, []int{200, 201}) || !reflect.DeepEqual(receipt, items[1]) || receipt.Reference == "" ||
		receipt.OfferVersion != 2 || receipt.Topic != "schedule" || receipt.Status != "replied" || receipt.Reply != servicingReplies["schedule"] ||
		!slices.Equal(receipt.Events, []servicingEvent{{"submitted", stamp}, {"replied", stamp}}) {
		t.Fatalf("incorrect replay or timeline: %v %+v", codes, items)
	}
	statusTest(t, callTest(t, server, "POST", endpoint, body(2, "agreement", key), amina), 409)
	statusTest(t, callTest(t, server, "POST", endpoint, payload, omar), 404)
	clock.Add(1)
	statement := decodeTest[servicingRequest](t, callTest(t, server, "POST", endpoint, body(2, "statement", "statement-submission-001"), amina), 201)
	clock.Add(1)
	agreementHelp := decodeTest[servicingRequest](t, callTest(t, server, "POST", endpoint, body(2, "agreement", "agreement-submission-001"), amina), 201)
	if statement.Reply == agreementHelp.Reply || statement.Reply == receipt.Reply || agreementHelp.Reply == receipt.Reply {
		t.Fatal("expected topic-specific replies")
	}
	before := history{2, []servicingRequest{agreementHelp, statement, receipt}}
	if got := decodeTest[history](t, callTest(t, server, "GET", endpoint, nil, amina), 200); !reflect.DeepEqual(got, before) {
		t.Fatalf("incorrect history: %+v", got)
	}
	for query, want := range map[string]int{
		`SELECT count(*) FROM murabaha_servicing_requests`:      3,
		`SELECT count(*) FROM murabaha_agreements`:              1,
		`SELECT count(*) FROM account_activity`:                 0,
		`SELECT count(*) FROM activity`:                         1,
		`SELECT balance_fils FROM accounts WHERE id='SP-A-CUR'`: 750000,
	} {
		var got int
		if err := db.QueryRowContext(t.Context(), query).Scan(&got); err != nil || got != want {
			t.Fatalf("%s: got %d, want %d (%v)", query, got, want, err)
		}
	}
	server.Close()
	fixture.Close()
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := openDemoDB(t.Context(), path, "")
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	restarted := httptest.NewServer(newHandler(reopened, "servicing-restart"))
	defer restarted.Close()
	amina = signInTest(t, restarted, fixtureEmail, primary)
	if got := decodeTest[history](t, callTest(t, restarted, "GET", endpoint, nil, amina), 200); !reflect.DeepEqual(got, before) {
		t.Fatalf("restart changed history: %+v", got)
	}
	if replay := decodeTest[servicingRequest](t, callTest(t, restarted, "POST", endpoint, payload, amina), 200); !reflect.DeepEqual(replay, receipt) {
		t.Fatalf("restart changed receipt: %+v", replay)
	}
}
