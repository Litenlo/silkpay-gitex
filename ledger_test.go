package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAccountStatement(t *testing.T) {
	db, server, path, primary, secondary := fixtureServer(t)
	amina := signInTest(t, server, fixtureEmail, primary)
	omar := signInTest(t, server, secondFixtureEmail, secondary)
	start := time.Date(2026, time.December, 8, 0, 0, 0, 0, dubaiTime).Unix()
	const day = 24 * 60 * 60

	// Synthetic posted legs are written only to the disposable integration database.
	if _, err := db.Exec(`INSERT INTO activity VALUES
		('SP-A', 'BEFORE', 'transfer', 100, ?),
		('SP-A', 'AT-START', 'transfer', 12550, ?),
		('SP-A', 'A-LATE', 'transfer', 275, ?),
		('SP-A', 'Z-LATE', 'transfer', 4999, ?),
		('SP-A', 'AFTER', 'transfer', 501, ?),
		('SP-A', 'AGREEMENT', 'murabaha', 440000, ?),
		('SP-B', 'AT-START', 'transfer', 12550, ?);
		INSERT INTO account_activity VALUES
		('SP-A', 'SP-A-CUR', 'BEFORE', 'debit'),
		('SP-A', 'SP-A-CUR', 'AT-START', 'debit'),
		('SP-A', 'SP-A-CUR', 'A-LATE', 'credit'),
		('SP-A', 'SP-A-CUR', 'Z-LATE', 'debit'),
		('SP-A', 'SP-A-SAV', 'Z-LATE', 'credit'),
		('SP-A', 'SP-A-CUR', 'AFTER', 'debit'),
		('SP-B', 'SP-B-CUR', 'AT-START', 'credit');`, start-1, start, start+day-1, start+day-1, start+day, start, start); err != nil {
		t.Fatal(err)
	}
	const current = "/api/accounts/SP-A-CUR"
	const sameDay = "from=2026-12-08&to=2026-12-08"
	for _, test := range []struct {
		query string
		refs  []string
	}{
		{"", []string{"AFTER", "Z-LATE", "A-LATE", "AT-START", "BEFORE"}},
		{sameDay, []string{"Z-LATE", "A-LATE", "AT-START"}},
		{sameDay + "&direction=debit", []string{"Z-LATE", "AT-START"}},
		{sameDay + "&direction=credit", []string{"A-LATE"}},
		{"from=2026-12-09", []string{"AFTER"}},
		{"to=2026-12-07", []string{"BEFORE"}},
		{"from=2026-12-10", nil},
	} {
		t.Run(test.query, func(t *testing.T) {
			got := decodeTest[accountDetail](t, callTest(t, server, http.MethodGet, current+"?"+test.query, nil, amina), http.StatusOK)
			if got.BalanceFils != 750000 || got.Currency != "AED" || got.Activity == nil || len(got.Activity) != len(test.refs) {
				t.Fatalf("unexpected account statement: %+v", got)
			}
			for i, ref := range test.refs {
				if got.Activity[i].Reference != ref {
					t.Fatalf("wrong references or order: %+v", got.Activity)
				}
			}
		})
	}
	for _, query := range []string{"from=2026-02-29", "to=2026-12-8", "from=2026-12-09&to=2026-12-08", "direction=internal", "direction=credit&direction=debit", "from=%ZZ"} {
		statusTest(t, callTest(t, server, http.MethodGet, current+"?"+query, nil, amina), http.StatusBadRequest)
	}
	statusTest(t, callTest(t, server, http.MethodGet, current+"?"+sameDay, nil, nil), http.StatusUnauthorized)
	statusTest(t, callTest(t, server, http.MethodGet, current+"?"+sameDay, nil, omar), http.StatusNotFound)
	statusTest(t, callTest(t, server, http.MethodGet, current+"?direction=internal", nil, omar), http.StatusNotFound)
	other := decodeTest[accountDetail](t, callTest(t, server, http.MethodGet, "/api/accounts/SP-B-CUR?"+sameDay+"&direction=credit", nil, omar), http.StatusOK)
	if len(other.Activity) != 1 || other.Activity[0].Direction != "credit" || other.Activity[0].Reference != "AT-START" {
		t.Fatalf("wrong recipient ledger: %+v", other.Activity)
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
	var storageType string
	if err := reopened.QueryRow(`SELECT typeof(amount_fils) FROM activity WHERE customer_id = ? AND reference = ?`, "SP-A", "AT-START").Scan(&storageType); err != nil || storageType != "integer" {
		t.Fatalf("fils not stored as SQLite integer: %q, %v", storageType, err)
	}
	s := httptest.NewServer(newHandler(reopened, "statement-restart-test"))
	defer s.Close()
	got := decodeTest[accountDetail](t, callTest(t, s, http.MethodGet, current+"?"+sameDay+"&direction=debit", nil, amina), http.StatusOK)
	if len(got.Activity) != 2 {
		t.Fatalf("statement did not survive reopening: %+v", got)
	}
	entry := got.Activity[1]
	if entry.Reference != "AT-START" || entry.AmountFils != 12550 || entry.Direction != "debit" || entry.OccurredAt.Format(time.RFC3339) != "2026-12-08T00:00:00+04:00" {
		t.Fatalf("persisted statement detail changed: %+v", entry)
	}
}
