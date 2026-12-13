package main

import (
	"net/http"
	"testing"
	"time"
)

func TestMonthlyInsightsLedger(t *testing.T) {
	db, server, _, primary, secondary := fixtureServer(t)
	amina := signInTest(t, server, fixtureEmail, primary)
	omar := signInTest(t, server, secondFixtureEmail, secondary)
	// A UAE month begins the prior UTC evening, including in a leap year.
	start := time.Date(2028, time.January, 31, 20, 0, 0, 0, time.UTC).Unix()
	end := time.Date(2028, time.February, 29, 20, 0, 0, 0, time.UTC).Unix()
	if _, err := db.Exec(`INSERT INTO activity VALUES
		('SP-A', 'BEFORE', 'transfer', 1, ?),
		('SP-A', 'AT-START', 'transfer', 12550, ?),
		('SP-A', 'AT-LAST', 'transfer', 275, ?),
		('SP-A', 'AFTER', 'transfer', 8, ?),
		('SP-A', 'AGREEMENT', 'murabaha', 440000, ?),
		('SP-A', 'NO-LEG', 'transfer', 999, ?),
		('SP-B', 'AT-START', 'transfer', 512, ?);
		INSERT INTO account_activity VALUES
		('SP-A', 'SP-A-CUR', 'BEFORE', 'debit'),
		('SP-A', 'SP-A-CUR', 'AT-START', 'debit'),
		('SP-A', 'SP-A-SAV', 'AT-START', 'credit'),
		('SP-A', 'SP-A-CUR', 'AT-LAST', 'credit'),
		('SP-A', 'SP-A-CUR', 'AFTER', 'credit'),
		('SP-B', 'SP-B-CUR', 'AT-START', 'credit');`, start-1, start, end-1, end, start, start, start); err != nil {
		t.Fatal(err)
	}
	const base = "/api/accounts/"
	const suffix = "/insights?month="
	for _, tc := range []struct {
		month, id, name string
		cookie          *http.Cookie
		in, out, net    int64
	}{
		{"2028-01", "SP-A-CUR", "Everyday Current", amina, 0, 1, -1},
		{"2028-02", "SP-A-CUR", "Everyday Current", amina, 275, 12550, -12275},
		{"2028-02", "SP-A-SAV", "Savings", amina, 12550, 0, 12550},
		{"2028-03", "SP-A-CUR", "Everyday Current", amina, 8, 0, 8},
		{"2028-04", "SP-A-CUR", "Everyday Current", amina, 0, 0, 0},
		{"2028-02", "SP-B-CUR", "Everyday Current", omar, 512, 0, 512},
	} {
		t.Run(tc.id+"/"+tc.month, func(t *testing.T) {
			got := decodeTest[monthlyAccountInsights](t, callTest(t, server, "GET", base+tc.id+suffix+tc.month, nil, tc.cookie), http.StatusOK)
			want := monthlyAccountInsights{tc.id, tc.name, "AED", tc.month, tc.in, tc.out, tc.net}
			if got != want {
				t.Fatalf("got %+v, want %+v", got, want)
			}
		})
	}
	for _, month := range []string{"", "0000-02", "2028-2", "2028-13", "2028-02-01", "2028-02&month=2028-03", "%ZZ"} {
		statusTest(t, callTest(t, server, "GET", base+"SP-A-CUR"+suffix+month, nil, amina), http.StatusBadRequest)
	}
	statusTest(t, callTest(t, server, "GET", base+"SP-A-CUR"+suffix+"2028-02", nil, nil), http.StatusUnauthorized)
	statusTest(t, callTest(t, server, "GET", base+"SP-A-CUR"+suffix+"2028-02", nil, omar), http.StatusNotFound)
	statusTest(t, callTest(t, server, "GET", base+"SP-B-CUR"+suffix+"2028-02", nil, amina), http.StatusNotFound)
	statusTest(t, callTest(t, server, "GET", base+"missing"+suffix+"2028-02", nil, amina), http.StatusNotFound)
}

func TestDefaultInsightsMonthUsesUAETime(t *testing.T) {
	before := time.Date(2027, time.December, 31, 19, 59, 59, 0, time.UTC)
	for _, tc := range []struct {
		now  time.Time
		want string
	}{{before, "2027-12"}, {before.Add(time.Second), "2028-01"}} {
		start, err := parseInsightsMonth("", tc.now)
		if err != nil || start.Format(monthLayout) != tc.want || start.Day() != 1 || start.Hour() != 0 || start.Location() != dubaiTime {
			t.Fatalf("at %s: got %s (%v), want local start of %s", tc.now, start, err, tc.want)
		}
	}
}
