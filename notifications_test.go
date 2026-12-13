package main

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
)

func TestTransferNotifications(t *testing.T) {
	db, server, path, primary, secondary := fixtureServer(t)
	amina := signInTest(t, server, fixtureEmail, primary)
	omar := signInTest(t, server, secondFixtureEmail, secondary)
	const inboxPath = "/api/notifications"
	readPath := func(ref string) string { return inboxPath + "/" + ref + "/read" }
	inbox := func(s *httptest.Server, cookie *http.Cookie) notificationInbox {
		t.Helper()
		response := callTest(t, s, http.MethodGet, inboxPath, nil, cookie)
		if response.Header.Get("Cache-Control") != "no-store" {
			t.Fatal("notification feed must not be cached")
		}
		return decodeTest[notificationInbox](t, response, http.StatusOK)
	}
	assertEmpty := func(cookie *http.Cookie) {
		t.Helper()
		got := inbox(server, cookie)
		if got.Items == nil || len(got.Items) != 0 || got.UnreadCount != 0 {
			t.Fatalf("expected an empty inbox: %+v", got)
		}
	}
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	quotePath := "/api/transfers/quote"
	quote := func(amount string) transferRecord {
		t.Helper()
		return decodeTest[transferRecord](t, callTest(t, server, http.MethodPost, quotePath,
			transferPayload("SP-A-CUR", "SP-A-SAV", amount), amina), http.StatusCreated)
	}
	confirm := func(v transferRecord) *http.Response {
		t.Helper()
		return callTest(t, server, http.MethodPost, "/api/transfers/"+v.Reference+"/confirm", nil, amina)
	}

	statusTest(t, callTest(t, server, http.MethodGet, inboxPath, nil, nil), http.StatusUnauthorized)
	statusTest(t, callTest(t, server, http.MethodPut, readPath("unknown"), nil, nil), http.StatusUnauthorized)
	assertEmpty(amina)
	posted := quote("250")
	rolledBack := quote("1")
	statusTest(t, callTest(t, server, http.MethodPost, quotePath, transferPayload("SP-A-CUR", "SP-A-SAV", "7500.01"), amina), http.StatusConflict)
	exec(`CREATE TRIGGER notification_test_abort BEFORE UPDATE OF posted_at ON transfer_quotes BEGIN SELECT RAISE(ABORT, 'fixture rollback'); END;`)
	statusTest(t, confirm(rolledBack), http.StatusInternalServerError)
	exec(`DROP TRIGGER notification_test_abort; INSERT INTO activity VALUES ('SP-A', 'AGREEMENT', 'murabaha', 100, 5), ('SP-A', 'NO-RECEIPT', 'transfer', 100, 5);`)
	assertEmpty(amina)
	for _, ref := range []string{posted.Reference, rolledBack.Reference, "AGREEMENT", "NO-RECEIPT"} {
		statusTest(t, callTest(t, server, http.MethodPut, readPath(ref), nil, amina), http.StatusNotFound)
	}

	receipt := decodeTest[transferRecord](t, confirm(posted), http.StatusOK)
	decodeTest[transferRecord](t, confirm(posted), http.StatusOK)
	got := inbox(server, amina)
	if len(got.Items) != 1 || got.UnreadCount != 1 {
		t.Fatalf("posting must create exactly one unread alert: %+v", got)
	}
	item := got.Items[0]
	if item.Reference != posted.Reference || item.AmountFils != 25000 || item.Currency != "AED" || item.PostedAt != receipt.PostedAt || item.Direction != "internal" || item.ReadAt != nil {
		t.Fatalf("unexpected alert: %+v", item)
	}
	if item.SourceID != receipt.SourceID || item.SourceName != receipt.SourceName || item.DestinationID != receipt.TargetID || item.DestinationName != receipt.TargetName {
		t.Fatalf("notification account identity differs from receipt: notification %+v, receipt %+v", item, receipt)
	}
	assertEmpty(omar)
	for _, ref := range []string{posted.Reference, "unknown"} {
		response := decodeTest[map[string]string](t, callTest(t, server, http.MethodPut, readPath(ref), nil, omar), http.StatusNotFound)
		if response["error"] != "Notification not found." {
			t.Fatalf("unexpected unavailable response: %v", response)
		}
	}
	statusTest(t, callTest(t, server, http.MethodGet, "/api/transfers/"+posted.Reference, nil, omar), http.StatusNotFound)
	statusTest(t, callTest(t, server, http.MethodPut, readPath(posted.Reference), []byte(`{"readAt":"forged"}`), amina), http.StatusBadRequest)
	statusTest(t, callTest(t, server, http.MethodGet, "/api/transfers/"+posted.Reference, nil, amina), http.StatusOK)
	if inbox(server, amina).UnreadCount != 1 {
		t.Fatal("opening a normal receipt marked the alert")
	}

	var replies [2]*http.Response
	var failures [2]error
	var wg sync.WaitGroup
	for i := range replies {
		req := requestTest(t, server, http.MethodPut, readPath(posted.Reference), nil, amina)
		wg.Go(func() { replies[i], failures[i] = server.Client().Do(req) })
	}
	wg.Wait()
	var marks [2]notificationMarker
	for i, resp := range replies {
		if failures[i] != nil {
			t.Fatal(failures[i])
		}
		marks[i] = decodeTest[notificationMarker](t, resp, http.StatusOK)
	}
	if marks[0] != marks[1] || marks[0].Reference != posted.Reference || marks[0].ReadAt == "" {
		t.Fatalf("concurrent marker changed first read: %+v", marks)
	}
	got = inbox(server, amina)
	if got.UnreadCount != 0 || len(got.Items) != 1 || got.Items[0].ReadAt == nil || *got.Items[0].ReadAt != marks[0].ReadAt {
		t.Fatalf("read state not reflected: %+v", got)
	}
	balance := decodeTest[accountList](t, callTest(t, server, http.MethodGet, "/api/accounts", nil, amina), http.StatusOK)
	if balance.Accounts[0].BalanceFils != 725000 || balance.Accounts[1].BalanceFils != 225000 {
		t.Fatalf("inbox or rollback affected balances: %+v", balance)
	}
	second := quote("5")
	decodeTest[transferRecord](t, confirm(second), http.StatusOK)
	// Force the tie to make the reference tie-breaker independent of test timing.
	exec(`UPDATE transfer_quotes SET posted_at = (SELECT posted_at FROM transfer_quotes WHERE reference = ?) WHERE reference = ?`, posted.Reference, second.Reference)
	refs := []string{posted.Reference, second.Reference}
	slices.Sort(refs)
	slices.Reverse(refs)
	got = inbox(server, amina)
	if len(got.Items) != 2 || got.UnreadCount != 1 || got.Items[0].Reference != refs[0] || got.Items[1].Reference != refs[1] {
		t.Fatalf("new alert or tie-breaker incorrect: %+v", got)
	}

	statusTest(t, callTest(t, server, http.MethodPost, "/api/sign-out", nil, amina), http.StatusNoContent)
	amina = signInTest(t, server, fixtureEmail, primary)
	server.Close()
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := openDemoDB(t.Context(), path, "")
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	restarted := httptest.NewServer(newHandler(reopened, "notification-restart"))
	defer restarted.Close()
	if after := inbox(restarted, amina); len(after.Items) != 2 || after.UnreadCount != 1 {
		t.Fatalf("restart or new session lost state: %+v", after)
	}
	if replay := decodeTest[notificationMarker](t, callTest(t, restarted, http.MethodPut, readPath(posted.Reference), nil, amina), http.StatusOK); replay != marks[0] {
		t.Fatalf("replay after restart changed first read: %+v", replay)
	}
}
