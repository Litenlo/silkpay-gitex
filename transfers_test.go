package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func transferPayload(from, to, amount string) []byte {
	body, _ := json.Marshal(map[string]string{"sourceId": from, "destinationId": to, "amount": amount})
	return body
}

func TestTransferPostingAndReplay(t *testing.T) {
	db, server, path, primary, secondary := fixtureServer(t)
	amina := signInTest(t, server, fixtureEmail, primary)
	omar := signInTest(t, server, secondFixtureEmail, secondary)
	const quotePath = "/api/transfers/quote"
	body := transferPayload("SP-A-CUR", "SP-A-SAV", "250.01")
	statusTest(t, callTest(t, server, http.MethodPost, quotePath, body, nil), http.StatusUnauthorized)
	quote := decodeTest[transferRecord](t, callTest(t, server, http.MethodPost, quotePath, body, amina), http.StatusCreated)
	if quote.AmountFils != 25001 || quote.FeeFils != 0 || quote.DebitFils != 25001 || quote.SourceName != "Everyday Current" || quote.TargetName != "Savings" || quote.PostedAt != "" {
		t.Fatalf("unexpected quote: %+v", quote)
	}
	base := "/api/transfers/" + quote.Reference
	confirm := base + "/confirm"
	statusTest(t, callTest(t, server, http.MethodGet, base, nil, amina), http.StatusNotFound)
	statusTest(t, callTest(t, server, http.MethodPost, confirm, nil, omar), http.StatusNotFound)
	statusTest(t, callTest(t, server, http.MethodPost, confirm, []byte(`{"amount":"1"}`), amina), http.StatusBadRequest)
	readAccounts := func() accountList {
		return decodeTest[accountList](t, callTest(t, server, http.MethodGet, "/api/accounts", nil, amina), http.StatusOK)
	}
	if before := readAccounts(); before.Accounts[0].BalanceFils != 750000 || before.Accounts[1].BalanceFils != 200000 {
		t.Fatalf("quote changed balances: %+v", before)
	}
	// Concurrent duplicate confirmations must both resolve to the same saved receipt.
	var responses [2]*http.Response
	var errs [2]error
	var wg sync.WaitGroup
	for i := range responses {
		req := requestTest(t, server, http.MethodPost, confirm, nil, amina)
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			responses[i], errs[i] = server.Client().Do(req)
		}(i)
	}
	wg.Wait()
	var receipts [2]transferRecord
	for i, resp := range responses {
		if errs[i] != nil {
			t.Fatal(errs[i])
		}
		receipts[i] = decodeTest[transferRecord](t, resp, http.StatusOK)
	}
	if receipts[0] != receipts[1] || receipts[0].PostedAt == "" || receipts[0].Reference != quote.Reference {
		t.Fatalf("confirmation did not replay: %+v", receipts)
	}
	if after := readAccounts(); after.TotalFils != 950000 || after.Accounts[0].BalanceFils != 724999 || after.Accounts[1].BalanceFils != 225001 {
		t.Fatalf("unexpected after balances: %+v", after)
	}
	for id, direction := range map[string]string{"SP-A-CUR": "debit", "SP-A-SAV": "credit"} {
		v := decodeTest[accountDetail](t, callTest(t, server, http.MethodGet, "/api/accounts/"+id+"?direction="+direction, nil, amina), http.StatusOK)
		if len(v.Activity) != 1 || v.Activity[0].Reference != quote.Reference || v.Activity[0].AmountFils != 25001 || v.Activity[0].Direction != direction {
			t.Fatalf("bad %s ledger entry: %+v", id, v.Activity)
		}
	}
	feed := decodeTest[[]activityItem](t, callTest(t, server, http.MethodGet, "/api/activity", nil, amina), http.StatusOK)
	if len(feed) != 1 || feed[0].Reference != quote.Reference || feed[0].Direction != "internal" {
		t.Fatalf("bad customer activity: %+v", feed)
	}
	statusTest(t, callTest(t, server, http.MethodGet, base, nil, omar), http.StatusNotFound)
	var storage string
	if err := db.QueryRow(`SELECT typeof(amount_fils) FROM transfer_quotes WHERE reference = ?`, quote.Reference).Scan(&storage); err != nil || storage != "integer" {
		t.Fatalf("unexpected SQLite type %q: %v", storage, err)
	}
	server.Close()
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := openDemoDB(t.Context(), path, "")
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	s := httptest.NewServer(newHandler(reopened, "transfer-restart"))
	defer s.Close()
	for method, endpoint := range map[string]string{http.MethodGet: base, http.MethodPost: confirm} {
		if got := decodeTest[transferRecord](t, callTest(t, s, method, endpoint, nil, amina), http.StatusOK); got != receipts[0] {
			t.Fatalf("receipt changed on reopen: %+v", got)
		}
	}
}

func TestTransferRejectionsAndRollback(t *testing.T) {
	db, s, _, primary, _ := fixtureServer(t)
	amina := signInTest(t, s, fixtureEmail, primary)
	const current, savings, path = "SP-A-CUR", "SP-A-SAV", "/api/transfers/quote"
	post := func(path string, body []byte) *http.Response {
		return callTest(t, s, http.MethodPost, path, body, amina)
	}
	for _, amount := range []string{"0", "0.00", "-1", "1.001", "1e2", "1.", "90071992547409.92", "99999999999999999.99"} {
		statusTest(t, post(path, transferPayload(current, savings, amount)), http.StatusBadRequest)
	}
	statusTest(t, post(path, transferPayload(current, current, "1")), http.StatusBadRequest)
	statusTest(t, post(path, transferPayload(current, "SP-B-CUR", "1")), http.StatusNotFound)
	statusTest(t, post(path, transferPayload("SP-B-CUR", savings, "1")), http.StatusNotFound)
	statusTest(t, post(path, transferPayload(current, savings, "7500.01")), http.StatusConflict)
	quote := func(amount string) string {
		t.Helper()
		return decodeTest[transferRecord](t, post(path, transferPayload(current, savings, amount)), http.StatusCreated).Reference
	}
	exec := func(stmt string, args ...any) {
		t.Helper()
		if _, err := db.Exec(stmt, args...); err != nil {
			t.Fatal(err)
		}
	}
	confirm := func(ref string, code int) {
		t.Helper()
		statusTest(t, post("/api/transfers/"+ref+"/confirm", nil), code)
	}
	expired := quote("3")
	exec(`UPDATE transfer_quotes SET expires_at = 0 WHERE reference = ?`, expired)
	confirm(expired, http.StatusConflict)
	stale := quote("7499")
	exec(`UPDATE accounts SET balance_fils = 749800 WHERE id = ?`, current)
	confirm(stale, http.StatusConflict)
	failed := quote("1.5")
	exec(`CREATE TRIGGER test_credit_leg_failure BEFORE INSERT ON account_activity WHEN NEW.direction = 'credit'
		BEGIN SELECT RAISE(ABORT, 'integration test rollback'); END;`)
	confirm(failed, http.StatusInternalServerError)
	for query, want := range map[string]int64{
		`SELECT balance_fils FROM accounts WHERE id = 'SP-A-CUR'`:          749800,
		`SELECT balance_fils FROM accounts WHERE id = 'SP-A-SAV'`:          200000,
		`SELECT count(*) FROM activity`:                                    0,
		`SELECT count(*) FROM account_activity`:                            0,
		`SELECT count(*) FROM transfer_quotes WHERE posted_at IS NOT NULL`: 0,
	} {
		var got int64
		if err := db.QueryRow(query).Scan(&got); err != nil || got != want {
			t.Fatalf("%s: got %d (%v), want %d", query, got, err, want)
		}
	}
	exec(`DROP TRIGGER test_credit_leg_failure`)
	confirm(failed, http.StatusOK)
}
