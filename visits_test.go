package main

import (
	"bytes"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Each first visit owns one disposable database only after sign-in succeeds.
func TestShowcaseGuestAdmission(t *testing.T) {
	visitors := newVisits()
	defer visitors.expire(time.Now().Add(time.Hour))
	site := showcase(visitors, "silkpay.example.test")
	login := func(body []byte, want int, cookies ...*http.Cookie) []*http.Cookie {
		t.Helper()
		req := httptest.NewRequest("POST", "https://silkpay.example.test/bank/api/sign-in", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		for _, cookie := range cookies {
			req.AddCookie(cookie)
		}
		rec := httptest.NewRecorder()
		site.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("sign-in returned %d, want %d", rec.Code, want)
		}
		if visitors.creating != 0 || len(visitors.signIns) != 0 {
			t.Fatal("sign-in retained a reservation")
		}
		return rec.Result().Cookies()
	}
	for _, test := range []struct {
		body []byte
		want int
	}{
		{[]byte("{"), 400},
		{loginJSON(fixtureEmail, "incorrect"), 401},
	} {
		cookies := login(test.body, test.want)
		if len(visitors.guests) != 0 || len(cookies) != 0 {
			t.Fatal("failed first sign-in retained a guest or issued cookies")
		}
	}
	cookies := login(loginJSON(fixtureEmail, "demo-only"), 200)
	if len(cookies) != 2 || len(visitors.guests) != 1 {
		t.Fatal("new guest is missing the visit or session")
	}
	for _, c := range cookies {
		if !c.Secure || !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || c.Path != "/bank/" {
			t.Fatalf("incorrect public cookie scope for %s", c.Name)
		}
	}
	login(loginJSON(fixtureEmail, "incorrect"), 401, cookies...)
	if len(visitors.guests) != 1 {
		t.Fatal("failed reauthentication removed the existing guest")
	}
	req := httptest.NewRequest("GET", "https://silkpay.example.test/bank/api/session", nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	site.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatal("existing browser session no longer works")
	}
}

func TestShowcasePublicOrigin(t *testing.T) {
	site := showcase(newVisits(), "silkpay.example.test")
	for _, test := range []struct {
		host, method, path, origin string
		want                       int
	}{
		{"silkpay.example.test", "GET", "/health", "", 200},
		{"localhost", "GET", "/health", "", 403},
		{"silkpay.example.test", "POST", "/bank/api/reset", "https://different.example.test", 403},
		{"silkpay.example.test", "POST", "/tour/api/reset", "https://silkpay.example.test", 204},
	} {
		req := httptest.NewRequest(test.method, "https://"+test.host+test.path, nil)
		if test.origin != "" {
			req.Header.Set("Origin", test.origin)
		}
		rec := httptest.NewRecorder()
		site.ServeHTTP(rec, req)
		if rec.Code != test.want {
			t.Errorf("%s %s got %d, want %d", test.method, test.path, rec.Code, test.want)
		}
		if test.want < 400 && (rec.Header().Get("X-Content-Type-Options") != "nosniff" || !strings.Contains(rec.Header().Get("Content-Security-Policy"), "frame-ancestors 'self'")) {
			t.Fatal("missing response policy")
		}
	}
}

func TestGuestRetirement(t *testing.T) {
	visitors := newVisits()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	sc := scope{path: "/tour/"}
	key := sc.path + "unit-test"
	g := &guest{db: db, last: time.Now()}
	visitors.guests[key] = g
	if visitors.acquire(key) != g {
		t.Fatal("visit missing")
	}

	// A reset detaches the old visit immediately. The in-flight request
	// must keep its connection until the last release.
	visitors.reset(httptest.NewRecorder(), sc, key)
	if visitors.acquire(key) != nil {
		t.Fatal("reset visit still reachable")
	}
	if err := db.PingContext(t.Context()); err != nil {
		t.Fatal("active request lost its connection", err)
	}
	visitors.release(g)
	if db.PingContext(t.Context()) == nil {
		t.Fatal("retired visit kept its connection")
	}
}

func TestGuestCapacity(t *testing.T) {
	visitors := newVisits()
	site := showcase(visitors, "")
	login := func(want int) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "http://localhost/bank/api/sign-in", bytes.NewReader(loginJSON(fixtureEmail, "demo-only")))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		site.ServeHTTP(rec, req)
		if rec.Code != want || len(visitors.guests) != 0 || len(rec.Result().Cookies()) != 0 {
			t.Fatalf("unavailable capacity should return %d without a guest, got %d", want, rec.Code)
		}
	}
	visitors.creating = maxGuests
	login(http.StatusServiceUnavailable)
	visitors.creating = 0
	for range cap(visitors.signIns) {
		visitors.signIns <- struct{}{}
	}
	login(http.StatusTooManyRequests)
}
