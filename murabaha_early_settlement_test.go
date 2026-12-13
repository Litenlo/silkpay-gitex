package main

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync/atomic"
	"testing"
	"time"
)

func TestEarlySettlementEstimate(t *testing.T) {
	db, _, _, primary, secondary := fixtureServer(t)
	var clock atomic.Int64
	clock.Store(time.Now().Unix())
	now := func() time.Time { return time.Unix(clock.Load(), 0) }
	api := newCustomerAPI(db)
	api.now = now
	mux := http.NewServeMux()
	api.register(mux)
	api.registerEquipment(mux)
	api.registerOffers(mux)
	server := httptest.NewServer(mux)
	defer server.Close()

	amina := signInTest(t, server, fixtureEmail, primary)
	draft := decodeTest[draftDetail](t, callTest(t, server, "POST", "/api/murabaha/drafts", []byte(`{"itemId":"SP-E-LAPTOP"}`), amina), 201)
	base := "/api/murabaha/drafts/" + draft.Reference
	for _, action := range []string{"submitted", "verified", "supplier_purchased", "possession_recorded"} {
		statusTest(t, callTest(t, server, "POST", base+"/actions", []byte(`{"action":"`+action+`"}`), amina), 200)
	}
	// Give the second version a distinct total and a nonuniform schedule.
	if _, err := db.ExecContext(t.Context(), `UPDATE murabaha_drafts SET cost_fils = cost_fils + 1 WHERE reference = ?`, draft.Reference); err != nil {
		t.Fatal(err)
	}
	clock.Add(86400)
	amina = signInTest(t, server, fixtureEmail, primary)
	omar := signInTest(t, server, secondFixtureEmail, secondary)
	defer func() { server.CloseClientConnections() }()
	decodeTest[offerReview](t, callTest(t, server, "POST", base+"/offer/issue", nil, amina), 201)
	agreement := decodeTest[murabahaAgreement](t, callTest(t, server, "POST", base+"/offer/accept", []byte(`{"offerVersion":2}`), amina), 201)
	endpoint := "/api/murabaha/agreements/" + agreement.Reference
	// Recalculating from the draft or selecting the initial version would now produce a different amount.
	if _, err := db.ExecContext(t.Context(), `UPDATE murabaha_drafts SET cost_fils = cost_fils + 19 WHERE reference = ?`, draft.Reference); err != nil {
		t.Fatal(err)
	}
	read := func(settled, outstanding int64, settledSequences map[int]bool) {
		t.Helper()
		detail := decodeTest[agreementDetail](t, callTest(t, server, "GET", endpoint, nil, amina), 200)
		want := earlySettlementEstimate{CalculatedAt: dubaiTimestamp(clock.Load()), Currency: "AED", OfferVersion: 2, PreviouslySettledFils: settled, OutstandingFils: outstanding}
		if detail.EarlySettlementEstimate != want || !reflect.DeepEqual(detail.murabahaAgreement, agreement) {
			t.Fatalf("estimate = %+v, want %+v from accepted agreement", detail.EarlySettlementEstimate, want)
		}
		for i, amount := range []int64{110001, 110000, 110000, 110000} {
			item, progress := detail.Offer.Installments[i], detail.SettlementSummary.Installments[i]
			if item.AmountFils != amount || item.Sequence != i+1 || progress.Sequence != item.Sequence ||
				(progress.Settlement != nil) != settledSequences[item.Sequence] ||
				(progress.Settlement != nil && progress.Settlement.AmountFils != amount) {
				t.Fatalf("incorrect itemization: %+v %+v", item, progress)
			}
		}
	}
	checkStored := func(records int) {
		t.Helper()
		for query, want := range map[string]int{
			`SELECT count(*) FROM murabaha_settlements`:             records,
			`SELECT count(*) FROM murabaha_agreements`:              1,
			`SELECT count(*) FROM activity`:                         1,
			`SELECT count(*) FROM account_activity`:                 0,
			`SELECT balance_fils FROM accounts WHERE id='SP-A-CUR'`: 750000,
			`SELECT balance_fils FROM accounts WHERE id='SP-A-SAV'`: 200000,
		} {
			var got int
			if err := db.QueryRowContext(t.Context(), query).Scan(&got); err != nil || got != want {
				t.Fatalf("%s: got %d, want %d (%v)", query, got, want, err)
			}
		}
	}
	statusTest(t, callTest(t, server, "GET", endpoint, nil, nil), 401)
	foreign := decodeTest[map[string]string](t, callTest(t, server, "GET", endpoint, nil, omar), 404)
	missing := decodeTest[map[string]string](t, callTest(t, server, "GET", endpoint+"-missing", nil, omar), 404)
	if !reflect.DeepEqual(foreign, missing) {
		t.Fatalf("foreign and missing agreements must be indistinguishable: %v, %v", foreign, missing)
	}
	writeAttempt := callTest(t, server, "POST", endpoint, []byte(`{}`), amina)
	writeAttempt.Body.Close()
	if writeAttempt.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("agreement detail accepted a write method: %d", writeAttempt.StatusCode)
	}
	clock.Add(90) // Calculation time is not the saved acceptance time.
	read(0, 440001, nil)
	checkStored(0)
	settle := func(sequence int, event string) {
		t.Helper()
		if _, created, err := recordSyntheticSettlement(t.Context(), db, event, agreement.Reference, sequence, now); err != nil || !created {
			t.Fatalf("synthetic settlement %d: created=%t, err=%v", sequence, created, err)
		}
	}
	settle(1, "DEMO-ESTIMATE-1")
	for range 2 {
		read(110001, 330000, map[int]bool{1: true})
	}
	checkStored(1)
	settle(2, "DEMO-ESTIMATE-2")
	settle(3, "DEMO-ESTIMATE-3")
	settle(4, "DEMO-ESTIMATE-4")
	read(440001, 0, map[int]bool{1: true, 2: true, 3: true, 4: true})
	checkStored(4)
}
