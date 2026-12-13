package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCustomerMonthlyInsightsReconcileStatements(t *testing.T) {
	db, _, _, primary, secondary := fixtureServer(t)
	api := newCustomerAPI(db)
	api.now = func() time.Time { return time.Date(2028, 2, 29, 20, 0, 0, 0, time.UTC) }
	mux := http.NewServeMux()
	api.register(mux)
	api.registerMonthlyInsights(mux)
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	amina := signInTest(t, server, fixtureEmail, primary)
	omar := signInTest(t, server, secondFixtureEmail, secondary)
	start := time.Date(2028, 1, 31, 20, 0, 0, 0, time.UTC).Unix()
	end := start + 29*86400
	if _, err := db.Exec(`INSERT INTO activity VALUES
		('SP-A','INTERNAL','transfer',25000,?),
		('SP-A','SENT','transfer',12550,?), ('SP-B','SENT','transfer',12550,?),
		('SP-A','RECEIVED','transfer',7525,?), ('SP-B','RECEIVED','transfer',7525,?),
		('SP-A','MURABAHA','murabaha',440000,?), ('SP-A','NO-LEG','transfer',9,?),
		('SP-A','AFTER','transfer',8,?), ('SP-A','BEFORE','transfer',4,?),
		('SP-A','JAN-INTERNAL','transfer',1,?);
		INSERT INTO account_activity VALUES
		('SP-A','SP-A-CUR','INTERNAL','debit'), ('SP-A','SP-A-SAV','INTERNAL','credit'),
		('SP-A','SP-A-CUR','SENT','debit'), ('SP-B','SP-B-CUR','SENT','credit'),
		('SP-A','SP-A-CUR','RECEIVED','credit'), ('SP-B','SP-B-CUR','RECEIVED','debit'),
		('SP-A','SP-A-CUR','AFTER','credit'), ('SP-A','SP-A-CUR','BEFORE','debit'),
		('SP-A','SP-A-CUR','JAN-INTERNAL','debit'), ('SP-A','SP-A-SAV','JAN-INTERNAL','credit');`,
		start, start, start, end-1, end-1, start, start, end, start-1, start-1); err != nil {
		t.Fatal(err)
	}
	const base = "/api/insights/monthly"
	for _, tc := range []struct {
		cookie *http.Cookie
		ids    []string
		want   monthlyInsights
	}{
		{amina, []string{"SP-A-CUR", "SP-A-SAV"}, monthlyInsights{"2028-02", "AED", "Asia/Dubai", "2028-02-01", "2028-02-29", 7525, 12550, -5025, 2}},
		{omar, []string{"SP-B-CUR"}, monthlyInsights{"2028-02", "AED", "Asia/Dubai", "2028-02-01", "2028-02-29", 12550, 7525, 5025, 2}},
	} {
		res := callTest(t, server, "GET", base+"?month=2028-02", nil, tc.cookie)
		if res.Header.Get("Cache-Control") != "no-store" {
			t.Fatal("protected totals must not be cached")
		}
		got := decodeTest[monthlyInsights](t, res, http.StatusOK)
		if got != tc.want {
			t.Fatalf("got %+v, want %+v", got, tc.want)
		}
		byRef := map[string][]activityItem{}
		for _, id := range tc.ids {
			statement := decodeTest[accountDetail](t, callTest(t, server, "GET", "/api/accounts/"+id+"?from=2028-02-01&to=2028-02-29", nil, tc.cookie), http.StatusOK)
			for _, entry := range statement.Activity {
				byRef[entry.Reference] = append(byRef[entry.Reference], entry)
			}
		}
		var in, out, net, count int64
		for _, entries := range byRef {
			for _, entry := range entries {
				if entry.Direction == "credit" {
					net += entry.AmountFils
					if len(entries) == 1 {
						in += entry.AmountFils
					}
				} else {
					net -= entry.AmountFils
					if len(entries) == 1 {
						out += entry.AmountFils
					}
				}
			}
			if len(entries) == 1 {
				count++
			}
		}
		if in != got.IncomeFils || out != got.OutgoingsFils || net != got.NetFils || count != got.IncludedMovementCount {
			t.Fatalf("statement reconciliation failed: %d %d %d %d vs %+v", in, out, net, count, got)
		}
	}
	for _, tc := range []struct {
		month          string
		in, out, count int64
	}{
		{"2027-12", 0, 0, 0}, {"2028-01", 0, 4, 1}, {"2028-03", 8, 0, 1},
	} {
		got := decodeTest[monthlyInsights](t, callTest(t, server, "GET", base+"?month="+tc.month, nil, amina), http.StatusOK)
		if got.IncomeFils != tc.in || got.OutgoingsFils != tc.out || got.IncludedMovementCount != tc.count {
			t.Fatalf("%s: %+v", tc.month, got)
		}
	}
	months := decodeTest[map[string]string](t, callTest(t, server, "GET", "/api/insights/months", nil, amina), http.StatusOK)
	if months["currentMonth"] != "2028-03" {
		t.Fatal(months)
	}
	for _, query := range []string{"", "?month=", "?month=2028-2", "?month=2028-04", "?month=2028-02&month=2028-02", "?month=2028-13"} {
		statusTest(t, callTest(t, server, "GET", base+query, nil, amina), http.StatusBadRequest)
	}
	statusTest(t, callTest(t, server, "GET", base+"?month=2028-02", nil, nil), http.StatusUnauthorized)
	if _, err := db.Exec(`UPDATE activity SET amount_fils = 9007199254740992 WHERE customer_id = 'SP-A' AND reference = 'SENT'`); err != nil {
		t.Fatal(err)
	}
	statusTest(t, callTest(t, server, "GET", base+"?month=2028-02", nil, amina), http.StatusInternalServerError)
}
