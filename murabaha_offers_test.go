package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestFirmOfferTerms(t *testing.T) {
	for _, tc := range []struct {
		year    int
		expense int64
		dates   []string
		amounts []int64
	}{
		{2027, 0, []string{"2027-02-28", "2027-03-31", "2027-04-30", "2027-05-31"}, []int64{110000, 110000, 110000, 110000}},
		{2028, 102, []string{"2028-02-29", "2028-03-31", "2028-04-30", "2028-05-31"}, []int64{110026, 110026, 110025, 110025}},
	} {
		total, schedule, err := offerTerms(time.Date(tc.year, 1, 31, 0, 0, 0, 0, dubaiTime), 400000, tc.expense, 40000, 4)
		if err != nil || total != 440000+tc.expense || len(schedule) != len(tc.dates) {
			t.Fatalf("invalid schedule %v %v %v", total, schedule, err)
		}
		for i, installment := range schedule {
			if installment != (offerInstallment{i + 1, tc.dates[i], tc.amounts[i]}) {
				t.Fatalf("unexpected installment %+v", installment)
			}
		}
	}
	for _, terms := range [][3]int64{{maxEstimateFils, 1, 0}, {10, -1, 0}, {1, 0, 0}, {10, 0, maxEstimateFils}} {
		if _, _, err := offerTerms(time.Now(), terms[0], terms[1], terms[2], 4); err == nil {
			t.Fatalf("accepted invalid terms %v", terms)
		}
	}
}

func TestVersionedOfferLifecycle(t *testing.T) {
	db, sessions, path, primary, secondary := fixtureServer(t)
	amina := signInTest(t, sessions, fixtureEmail, primary)
	omar := signInTest(t, sessions, secondFixtureEmail, secondary)
	var clock atomic.Int64
	clock.Store(time.Now().Unix())
	api := newCustomerAPI(db)
	api.now = func() time.Time { return time.Unix(clock.Load(), 0) }
	mux := http.NewServeMux()
	api.register(mux)
	api.registerEquipment(mux)
	api.registerOffers(mux)
	server := httptest.NewServer(mux)
	defer server.Close()
	draft := decodeTest[draftDetail](t, callTest(t, server, "POST", "/api/murabaha/drafts", []byte(`{"itemId":"SP-E-LAPTOP"}`), amina), 201)
	base := "/api/murabaha/drafts/" + draft.Reference
	read := func() offerReview {
		return decodeTest[offerReview](t, callTest(t, server, "GET", base+"/offer", nil, amina), 200)
	}
	payload := func(version int) []byte {
		value, _ := json.Marshal(map[string]int{"offerVersion": version})
		return value
	}
	accept := func(version int, cookie *http.Cookie) *http.Response {
		return callTest(t, server, "POST", base+"/offer/accept", payload(version), cookie)
	}
	reason := func(response *http.Response, want string) {
		t.Helper()
		got := decodeTest[map[string]string](t, response, 409)
		if got["reason"] != want {
			t.Fatalf("conflict %v, want %s", got, want)
		}
	}
	action := func(kind string) {
		statusTest(t, callTest(t, server, "POST", base+"/actions", []byte(`{"action":"`+kind+`"}`), amina), 200)
	}
	for _, kind := range []string{"submitted", "verified", "supplier_purchased"} {
		action(kind)
	}
	if got := read(); got.State != "awaiting_possession" || got.Offer != nil {
		t.Fatalf("premature offer: %+v", got)
	}
	reason(accept(1, amina), "awaiting_possession")
	reason(callTest(t, server, "POST", base+"/offer/issue", nil, amina), "awaiting_possession")
	action("possession_recorded")
	v1 := read().Offer
	if v1 == nil || v1.Version != 1 || v1.TotalFils != 440000 || v1.ExpenseFils != 0 || v1.UpfrontFils != 0 || !reflect.DeepEqual(v1, read().Offer) {
		t.Fatalf("incorrect or unstable firm offer %+v", v1)
	}
	statusTest(t, callTest(t, server, "GET", base+"/offer", nil, omar), 404)
	statusTest(t, accept(1, omar), 404)
	statusTest(t, accept(1, nil), 401)
	statusTest(t, callTest(t, server, "POST", base+"/offer/accept", []byte(`{"offerVersion":1,"markupFils":0}`), amina), 400)
	statusTest(t, callTest(t, server, "POST", base+"/offer/issue", []byte(`{"permittedExpenseFils":1}`), amina), 400)
	statusTest(t, accept(99, amina), 404)
	clock.Add(86400)
	amina = signInTest(t, server, fixtureEmail, primary)
	omar = signInTest(t, server, secondFixtureEmail, secondary)
	if got := read(); got.State != "expired" || got.Offer != nil {
		t.Fatalf("deadline did not expire: %+v", got)
	}
	reason(accept(1, amina), "expired")
	issue := func() *offerSnapshot {
		t.Helper()
		return decodeTest[offerReview](t, callTest(t, server, "POST", base+"/offer/issue", nil, amina), 201).Offer
	}
	v2 := issue()
	if v2.Version != 2 {
		t.Fatalf("wrong reissue version: %+v", v2)
	}
	reason(accept(1, amina), "superseded")
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO murabaha_offer_retirements VALUES ('SP-A',?,2,'withdrawn')`, draft.Reference)
	reason(accept(2, amina), "withdrawn")
	v3 := issue()
	exec(`CREATE TRIGGER test_agreement_failure BEFORE INSERT ON murabaha_agreements BEGIN SELECT RAISE(ABORT,'test rollback'); END;`)
	statusTest(t, accept(v3.Version, amina), 500)
	var count int
	if err := db.QueryRow(`SELECT count(*) FROM activity`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("orphan activity: %d (%v)", count, err)
	}
	exec(`DROP TRIGGER test_agreement_failure`)
	// Concurrent duplicate acceptance must produce one creation and one replay.
	var responses [2]*http.Response
	var errs [2]error
	var wg sync.WaitGroup
	for i := range responses {
		req := requestTest(t, server, "POST", base+"/offer/accept", payload(v3.Version), amina)
		wg.Add(1)
		go func() { defer wg.Done(); responses[i], errs[i] = server.Client().Do(req) }()
	}
	wg.Wait()
	var codes []int
	var agreements [2]murabahaAgreement
	for i, res := range responses {
		if errs[i] != nil {
			t.Fatal(errs[i])
		}
		codes = append(codes, res.StatusCode)
		agreements[i] = decodeTest[murabahaAgreement](t, res, res.StatusCode)
	}
	slices.Sort(codes)
	agreement := agreements[0]
	if !slices.Equal(codes, []int{200, 201}) || agreement.Reference == "" || agreement.Status != "active" || agreement.OfferVersion != 3 || !reflect.DeepEqual(agreements[0], agreements[1]) || !reflect.DeepEqual(agreement.Offer, *v3) {
		t.Fatalf("inconsistent concurrent acceptance: %v %+v", codes, agreements)
	}
	clock.Add(86400)
	amina = signInTest(t, server, fixtureEmail, primary)
	omar = signInTest(t, server, secondFixtureEmail, secondary)
	if got := decodeTest[murabahaAgreement](t, accept(v3.Version, amina), 200); !reflect.DeepEqual(got, agreement) {
		t.Fatalf("late replay changed agreement: %+v", got)
	}
	statusTest(t, accept(v3.Version, omar), 404)
	reason(accept(2, amina), "already_accepted")
	reason(callTest(t, server, "POST", base+"/offer/issue", nil, amina), "already_accepted")
	endpoint := "/api/murabaha/agreements/" + agreement.Reference
	statusTest(t, callTest(t, server, "GET", endpoint, nil, omar), 404)
	statusTest(t, callTest(t, server, "GET", endpoint, nil, nil), 401)
	if got := decodeTest[map[string][]murabahaAgreement](t, callTest(t, server, "GET", "/api/murabaha/agreements", nil, omar), 200); len(got["agreements"]) != 0 {
		t.Fatalf("foreign list leaked %v", got)
	}
	for query, want := range map[string]int{
		`SELECT count(*) FROM murabaha_agreements`: 1, `SELECT count(*) FROM activity`: 1,
		`SELECT amount_fils FROM activity WHERE kind='murabaha'`: 440000, `SELECT count(*) FROM account_activity`: 0,
		`SELECT balance_fils FROM accounts WHERE id='SP-A-CUR'`: 750000, `SELECT balance_fils FROM accounts WHERE id='SP-A-SAV'`: 200000,
	} {
		if err := db.QueryRow(query).Scan(&count); err != nil || count != want {
			t.Fatalf("%s got %d (%v), want %d", query, count, err, want)
		}
	}
	exec(`UPDATE equipment SET cost_fils = cost_fils + 10000`)
	if _, err := db.Exec(`UPDATE murabaha_offers SET asset_name = 'edited'`); err == nil {
		t.Fatal("snapshot was mutable")
	}
	server.Close()
	sessions.Close()
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := openDemoDB(t.Context(), path, "")
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	restarted := httptest.NewServer(newHandler(reopened, "agreement-restart"))
	defer restarted.Close()
	if got := decodeTest[agreementDetail](t, callTest(t, restarted, "GET", endpoint, nil, amina), 200); !reflect.DeepEqual(got.murabahaAgreement, agreement) {
		t.Fatalf("restart changed accepted snapshot: %+v", got)
	}
}
