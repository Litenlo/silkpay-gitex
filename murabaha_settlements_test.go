package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestSyntheticSettlementLifecycle(t *testing.T) {
	db, _, path, primary, secondary := fixtureServer(t)
	var clock atomic.Int64
	clock.Store(time.Date(2027, 1, 31, 12, 0, 0, 0, dubaiTime).Unix())
	now := func() time.Time { return time.Unix(clock.Load(), 0) }
	openServer := func(db *sql.DB) *httptest.Server {
		api := newCustomerAPI(db)
		api.now = now
		mux := http.NewServeMux()
		api.register(mux)
		api.registerEquipment(mux)
		api.registerOffers(mux)
		s := httptest.NewServer(mux)
		t.Cleanup(s.Close)
		return s
	}
	server := openServer(db)
	amina := signInTest(t, server, fixtureEmail, primary)
	omar := signInTest(t, server, secondFixtureEmail, secondary)
	draft := decodeTest[draftDetail](t, callTest(t, server, "POST", "/api/murabaha/drafts", []byte(`{"itemId":"SP-E-LAPTOP"}`), amina), 201)
	base := "/api/murabaha/drafts/" + draft.Reference
	for _, action := range []string{"submitted", "verified", "supplier_purchased", "possession_recorded"} {
		statusTest(t, callTest(t, server, "POST", base+"/actions", []byte(`{"action":"`+action+`"}`), amina), 200)
	}
	agreement := decodeTest[murabahaAgreement](t, callTest(t, server, "POST", base+"/offer/accept", []byte(`{"offerVersion":1}`), amina), 201)
	endpoint := "/api/murabaha/agreements/" + agreement.Reference
	read := func(settled int64) settlementSummary {
		t.Helper()
		got := decodeTest[agreementDetail](t, callTest(t, server, "GET", endpoint, nil, amina), 200)
		summary := got.SettlementSummary
		if !reflect.DeepEqual(got.murabahaAgreement, agreement) || summary.Currency != "AED" || summary.ScheduledFils != 440000 || summary.SettledFils != settled || summary.RemainingFils != 440000-settled || len(summary.Installments) != 4 {
			t.Fatalf("unexpected agreement detail: %+v", got)
		}
		return summary
	}
	for _, row := range read(0).Installments {
		if row.State != "upcoming" || row.Settlement != nil {
			t.Fatalf("unexpected initial row: %+v", row)
		}
	}
	foreign := decodeTest[map[string]string](t, callTest(t, server, "GET", endpoint, nil, omar), 404)
	unknown := decodeTest[map[string]string](t, callTest(t, server, "GET", endpoint+"-missing", nil, omar), 404)
	if !reflect.DeepEqual(foreign, unknown) {
		t.Fatalf("foreign and unknown reads differ: %v %v", foreign, unknown)
	}
	statusTest(t, callTest(t, server, "GET", endpoint, nil, nil), 401)
	if response := callTest(t, server, "POST", endpoint+"/settlements", []byte(`{}`), amina); response.StatusCode != 404 {
		t.Fatalf("customer unexpectedly has a settlement write route: %d", response.StatusCode)
	}

	for _, tc := range []struct {
		event, ref string
		sequence   int
		want       error
	}{
		{"invalid", agreement.Reference, 1, errInvalidSettlement},
		{"DEMO-SET-001", agreement.Reference, 0, errInvalidSettlement},
		{"DEMO-SET-001", agreement.Reference, 5, errSettlementTarget},
		{"DEMO-SET-001", draft.Reference, 1, errSettlementTarget},
		{"DEMO-SET-001", "MA-00000000000000000000000000000000", 1, errSettlementTarget},
	} {
		if _, _, err := recordSyntheticSettlement(t.Context(), db, tc.event, tc.ref, tc.sequence, now); !errors.Is(err, tc.want) {
			t.Fatalf("invalid event %+v returned %v", tc, err)
		}
	}
	exec := func(statement string) {
		t.Helper()
		if _, err := db.ExecContext(t.Context(), statement); err != nil {
			t.Fatal(err)
		}
	}
	exec(`CREATE TRIGGER test_settlement_failure BEFORE INSERT ON murabaha_settlements BEGIN SELECT RAISE(ABORT,'test rollback'); END;`)
	if _, _, err := recordSyntheticSettlement(t.Context(), db, "DEMO-SET-001", agreement.Reference, 1, now); err == nil {
		t.Fatal("expected insertion failure")
	}
	exec(`DROP TRIGGER test_settlement_failure`)
	read(0)
	exec(`ALTER TABLE murabaha_settlements RENAME TO test_hidden_settlements`)
	statusTest(t, callTest(t, server, "GET", endpoint, nil, amina), 500)
	exec(`ALTER TABLE test_hidden_settlements RENAME TO murabaha_settlements`)
	read(0)

	// Competing writers use independent SQLite connections, like separate demo commands.
	otherDB, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { otherDB.Close() })
	concurrent := func(sequence int, first, second string) [2]struct {
		value   installmentSettlement
		created bool
		err     error
	} {
		var result [2]struct {
			value   installmentSettlement
			created bool
			err     error
		}
		var group sync.WaitGroup
		start := make(chan struct{})
		for i, event := range []string{first, second} {
			group.Go(func() {
				<-start
				result[i].value, result[i].created, result[i].err = recordSyntheticSettlement(t.Context(), otherDB, event, agreement.Reference, sequence, now)
			})
		}
		close(start)
		group.Wait()
		return result
	}
	equal := concurrent(1, "DEMO-SET-001", "DEMO-SET-001")
	if equal[0].err != nil || equal[1].err != nil || equal[0].created == equal[1].created || equal[0].value != equal[1].value {
		t.Fatalf("invalid concurrent replay: %+v", equal)
	}
	first := equal[0].value
	if got := read(110000).Installments[0]; got.State != "settled" || got.Settlement == nil || *got.Settlement != first || first.AmountFils != 110000 {
		t.Fatalf("incorrect first settlement read: %+v", got)
	}
	for _, tc := range []struct {
		event    string
		sequence int
	}{{"DEMO-CONFLICT", 1}, {"DEMO-SET-001", 2}} {
		if _, _, err := recordSyntheticSettlement(t.Context(), db, tc.event, agreement.Reference, tc.sequence, now); !errors.Is(err, errSettlementConflict) {
			t.Fatalf("event conflict returned %v", err)
		}
	}

	server.Close()
	otherDB.Close()
	db.Close()
	db, err = openDemoDB(t.Context(), path, "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	server = openServer(db)
	clock.Add(60)
	if got := read(110000).Installments[0].Settlement; got == nil || *got != first {
		t.Fatalf("saved record changed after restart: %+v", got)
	}
	// Exercise the local runner too, with the same database and a later clock.
	t.Setenv("SILKPAY_DB", path)
	var output bytes.Buffer
	if err := runSettlementCommand([]string{"record-demo-settlement", "DEMO-SET-001", agreement.Reference, "1"}, &output); err != nil {
		t.Fatal(err)
	}
	var receipt struct {
		Status     string
		Settlement installmentSettlement
	}
	if err := json.Unmarshal(output.Bytes(), &receipt); err != nil || receipt.Status != "already_recorded" || receipt.Settlement != first {
		t.Fatalf("invalid CLI replay: %s (%v)", output.String(), err)
	}
	otherDB, err = sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer otherDB.Close()
	competing := concurrent(4, "DEMO-SET-004", "DEMO-COMPETING-004")
	if !((competing[0].created && competing[0].err == nil && errors.Is(competing[1].err, errSettlementConflict)) ||
		(competing[1].created && competing[1].err == nil && errors.Is(competing[0].err, errSettlementConflict))) {
		t.Fatalf("unexpected competing outcomes: %+v", competing)
	}
	read(220000)
	for sequence, event := range map[int]string{2: "DEMO-SET-002", 3: "DEMO-SET-003"} {
		if _, created, err := recordSyntheticSettlement(t.Context(), db, event, agreement.Reference, sequence, now); err != nil || !created {
			t.Fatalf("could not settle %d: %v", sequence, err)
		}
	}
	read(440000)
	for query, want := range map[string]int{
		`SELECT count(*) FROM murabaha_settlements`:               4,
		`SELECT count(*) FROM murabaha_agreements`:                1,
		`SELECT count(*) FROM activity`:                           1,
		`SELECT count(*) FROM account_activity`:                   0,
		`SELECT balance_fils FROM accounts WHERE id = 'SP-A-CUR'`: 750000,
		`SELECT balance_fils FROM accounts WHERE id = 'SP-A-SAV'`: 200000,
	} {
		var got int
		if err := db.QueryRowContext(t.Context(), query).Scan(&got); err != nil || got != want {
			t.Fatalf("%s: got %d, want %d (%v)", query, got, want, err)
		}
	}
}

func TestSettlementProjectionDubaiBoundaryAndExactFils(t *testing.T) {
	start := time.Date(2027, 1, 31, 12, 0, 0, 0, dubaiTime)
	total, schedule, err := offerTerms(start, 400000, 0, 40001, 4)
	if err != nil {
		t.Fatal(err)
	}
	offer := offerSnapshot{Currency: "AED", TotalFils: total, Installments: schedule}
	recorded := map[int]installmentSettlement{4: {Reference: "DEMO-SET-004", AmountFils: 110000, RecordedAt: dubaiTimestamp(start.Unix())}}
	boundary := time.Date(2027, 2, 27, 20, 0, 0, 0, time.UTC)
	for i, instant := range []time.Time{boundary.Add(-time.Second), boundary} {
		got, err := projectSettlements(offer, recorded, instant)
		if err != nil || got.ScheduledFils != 440001 || got.SettledFils != 110000 || got.RemainingFils != 330001 || got.Installments[0].State != []string{"upcoming", "unsettled"}[i] || got.Installments[3].State != "settled" {
			t.Fatalf("incorrect exact/Dubai projection: %+v (%v)", got, err)
		}
	}
	offer.Installments[1].AmountFils = maxEstimateFils
	if _, err := projectSettlements(offer, recorded, boundary); !errors.Is(err, errSettlementData) {
		t.Fatalf("unsafe total was not rejected: %v", err)
	}
}
