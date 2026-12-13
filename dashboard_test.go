package main

import (
	"bytes"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func requestTest(t *testing.T, server *httptest.Server, method, path string, body []byte, cookie *http.Cookie) *http.Request {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, server.URL+path, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	return req
}

func sendTest(t *testing.T, server *httptest.Server, request *http.Request) *http.Response {
	t.Helper()
	response, err := server.Client().Do(request)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { response.Body.Close() })
	return response
}

func callTest(t *testing.T, server *httptest.Server, method, path string, body []byte, cookie *http.Cookie) *http.Response {
	t.Helper()
	return sendTest(t, server, requestTest(t, server, method, path, body, cookie))
}

func statusTest(t *testing.T, r *http.Response, code int) {
	t.Helper()
	if r.StatusCode != code || r.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("%s %s returned %d, cache %q; want %d and no-store", r.Request.Method, r.Request.URL.Path, r.StatusCode, r.Header.Get("Cache-Control"), code)
	}
}

func decodeTest[T any](t *testing.T, r *http.Response, code int) T {
	t.Helper()
	defer r.Body.Close()
	statusTest(t, r, code)
	var value T
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&value); err != nil {
		t.Fatal(err)
	}
	return value
}

func loginJSON(email, password string) []byte {
	body, _ := json.Marshal(map[string]string{"email": email, "password": password})
	return body
}

func signInTest(t *testing.T, s *httptest.Server, email, password string) *http.Cookie {
	t.Helper()
	r := callTest(t, s, http.MethodPost, "/api/sign-in", loginJSON(email, password), nil)
	user := decodeTest[customer](t, r, http.StatusOK)
	cookies := r.Cookies()
	if !strings.EqualFold(user.Email, email) || len(cookies) != 1 {
		t.Fatal("sign-in did not return the expected profile and one cookie")
	}
	c := cookies[0]
	if c.Name != sessionCookie || c.Path != "/" || c.Domain != "" || !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || c.MaxAge != int(sessionTTL/time.Second) {
		t.Fatal("invalid session cookie attributes")
	}
	return c
}

func fixtureServer(t *testing.T) (*sql.DB, *httptest.Server, string, string, string) {
	t.Helper()
	primary, secondary := hex.EncodeToString(randBytes(24)), hex.EncodeToString(randBytes(24))
	t.Setenv("SILKPAY_SECOND_DEMO_PASSWORD", secondary)
	path := filepath.Join(t.TempDir(), "dashboard.sqlite")
	db, err := openDemoDB(t.Context(), path, primary)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	s := httptest.NewServer(newHandler(db, "integration-test"))
	t.Cleanup(s.Close)
	return db, s, path, primary, secondary
}

func TestSessionLifecycle(t *testing.T) {
	db, s, path, password, _ := fixtureServer(t)
	for _, p := range []string{"/api/session", "/api/accounts", "/api/accounts/SP-A-CUR", "/api/activity", "/api/activity/REF"} {
		statusTest(t, callTest(t, s, http.MethodGet, p, nil, nil), http.StatusUnauthorized)
	}
	invalid := func(email string) string {
		return decodeTest[map[string]string](t, callTest(t, s, http.MethodPost, "/api/sign-in", loginJSON(email, "not-the-fixture"), nil), http.StatusUnauthorized)["error"]
	}
	if got := invalid(fixtureEmail); got != "Email or password is incorrect." || got != invalid("absent@example.test") {
		t.Fatal("sign-in errors disclose account existence")
	}
	statusTest(t, callTest(t, s, http.MethodPost, "/api/sign-in", nil, nil), http.StatusUnsupportedMediaType)
	statusTest(t, callTest(t, s, http.MethodPost, "/api/sign-in", []byte(`{} {}`), nil), http.StatusBadRequest)

	cookie := signInTest(t, s, strings.ToUpper(fixtureEmail), password)
	var stored []byte
	if err := db.QueryRow(`SELECT token_hash FROM sessions WHERE customer_id = 'SP-A'`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if len(stored) != 32 || bytes.Equal(stored, []byte(cookie.Value)) {
		t.Fatal("session token was not stored as a hash")
	}
	if profile := decodeTest[customer](t, callTest(t, s, http.MethodGet, "/api/session", nil, cookie), http.StatusOK); profile.ID != "SP-A" {
		t.Fatal("wrong signed-in profile")
	}
	crossOrigin := requestTest(t, s, http.MethodPost, "/api/sign-out", nil, cookie)
	crossOrigin.Header.Set("Origin", "https://example.test")
	crossOrigin.Header.Set("Sec-Fetch-Site", "cross-site")
	statusTest(t, sendTest(t, s, crossOrigin), http.StatusForbidden)
	statusTest(t, callTest(t, s, http.MethodGet, "/api/session", nil, cookie), http.StatusOK)

	rotated := callTest(t, s, http.MethodPost, "/api/sign-in", loginJSON(fixtureEmail, password), cookie)
	_ = decodeTest[customer](t, rotated, http.StatusOK)
	cookies := rotated.Cookies()
	if len(cookies) != 1 || cookies[0].Value == cookie.Value {
		t.Fatal("session token did not rotate")
	}
	statusTest(t, callTest(t, s, http.MethodGet, "/api/session", nil, cookie), http.StatusUnauthorized)
	cookie = cookies[0]

	s.Close()
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := openDemoDB(t.Context(), path, "")
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	s = httptest.NewServer(newHandler(reopened, "integration-test"))
	defer s.Close()
	statusTest(t, callTest(t, s, http.MethodGet, "/api/session", nil, cookie), http.StatusOK)
	if _, err := reopened.Exec(`UPDATE sessions SET expires_at = ?`, time.Now().Add(-time.Minute).Unix()); err != nil {
		t.Fatal(err)
	}
	statusTest(t, callTest(t, s, http.MethodGet, "/api/accounts", nil, cookie), http.StatusUnauthorized)
	cookie = signInTest(t, s, fixtureEmail, password)
	logout := callTest(t, s, http.MethodPost, "/api/sign-out", nil, cookie)
	statusTest(t, logout, http.StatusNoContent)
	if c := logout.Cookies(); len(c) != 1 || c[0].MaxAge >= 0 {
		t.Fatal("sign-out did not clear the browser cookie")
	}
	statusTest(t, callTest(t, s, http.MethodGet, "/api/accounts/SP-A-CUR", nil, cookie), http.StatusUnauthorized)
}

func TestDashboardOwnershipAndAED(t *testing.T) {
	db, s, _, primary, secondary := fixtureServer(t)
	amina := signInTest(t, s, fixtureEmail, primary)
	omar := signInTest(t, s, secondFixtureEmail, secondary)
	get := func(path string, cookie *http.Cookie) *http.Response {
		return callTest(t, s, http.MethodGet, path, nil, cookie)
	}
	for _, want := range []struct {
		cookie   *http.Cookie
		total    int64
		accounts []account
	}{
		{amina, 950000, []account{{ID: "SP-A-CUR", Name: "Everyday Current", Currency: "AED", BalanceFils: 750000}, {ID: "SP-A-SAV", Name: "Savings", Currency: "AED", BalanceFils: 200000}}},
		{omar, 100000, []account{{ID: "SP-B-CUR", Name: "Everyday Current", Currency: "AED", BalanceFils: 100000}}},
	} {
		got := decodeTest[accountList](t, get("/api/accounts", want.cookie), http.StatusOK)
		if got.Currency != "AED" || got.TotalFils != want.total || len(got.Accounts) != len(want.accounts) {
			t.Fatalf("wrong portfolio: %+v", got)
		}
		for i := range want.accounts {
			if got.Accounts[i] != want.accounts[i] {
				t.Fatalf("wrong account: %+v", got.Accounts[i])
			}
		}
		if v := decodeTest[[]activityItem](t, get("/api/activity", want.cookie), http.StatusOK); v == nil || len(v) != 0 {
			t.Fatal("fresh activity must be an empty array")
		}
	}
	if empty := decodeTest[accountDetail](t, get("/api/accounts/SP-A-CUR", amina), http.StatusOK); empty.BalanceFils != 750000 || empty.Activity == nil || len(empty.Activity) != 0 {
		t.Fatal("wrong fresh account detail")
	}
	for _, tc := range []struct {
		path   string
		cookie *http.Cookie
	}{{"/api/accounts/SP-A-SAV", omar}, {"/api/accounts/SP-B-CUR", amina}, {"/api/accounts/missing", amina}} {
		v := decodeTest[map[string]string](t, get(tc.path, tc.cookie), http.StatusNotFound)
		if v["error"] != "Account not found." {
			t.Fatal("cross-owner account response differs from missing account")
		}
	}
	// Insert synthetic posted rows only into this disposable DB. This ticket
	// tests the persisted read model; it does not implement payment mutations.
	if _, err := db.Exec(`INSERT INTO activity VALUES
		('SP-A', 'A-OWN', 'transfer', 25000, 1780000000),
		('SP-A', 'B-SHARED', 'transfer', 12550, 1780000000),
		('SP-B', 'B-SHARED', 'transfer', 12550, 1780000000),
		('SP-A', 'C-SALE', 'murabaha', 440000, 1780000001);
		INSERT INTO account_activity VALUES
		('SP-A','SP-A-CUR','A-OWN','debit'), ('SP-A','SP-A-SAV','A-OWN','credit'),
		('SP-A','SP-A-CUR','B-SHARED','debit'), ('SP-B','SP-B-CUR','B-SHARED','credit');`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO account_activity VALUES ('SP-B','SP-A-SAV','B-SHARED','credit')`); err == nil {
		t.Fatal("SQLite accepted an activity leg for an account owned by another customer")
	}
	feed := decodeTest[[]activityItem](t, get("/api/activity", amina), http.StatusOK)
	if len(feed) != 3 || feed[0].Reference != "C-SALE" || feed[0].AmountFils != 440000 || feed[0].Direction != "" || feed[1].Reference != "B-SHARED" || feed[1].AmountFils != 12550 || feed[2].Reference != "A-OWN" || feed[2].Direction != "internal" {
		t.Fatalf("wrong owner feed or unstable ordering: %+v", feed)
	}
	if _, offset := feed[0].OccurredAt.Zone(); offset != 4*60*60 {
		t.Fatal("activity timestamp not in UAE time")
	}
	current := decodeTest[accountDetail](t, get("/api/accounts/SP-A-CUR", amina), http.StatusOK)
	savings := decodeTest[accountDetail](t, get("/api/accounts/SP-A-SAV", amina), http.StatusOK)
	if len(current.Activity) != 2 || current.Activity[0].Direction != "debit" || current.Activity[1].Reference != "A-OWN" || len(savings.Activity) != 1 || savings.Activity[0].Direction != "credit" {
		t.Fatal("incorrect account legs")
	}
	otherFeed := decodeTest[[]activityItem](t, get("/api/activity", omar), http.StatusOK)
	if len(otherFeed) != 1 || otherFeed[0].Reference != "B-SHARED" || otherFeed[0].Direction != "credit" {
		t.Fatal("second customer's activity is wrong or contains private items")
	}
	shared := decodeTest[activityItem](t, get("/api/activity/B-SHARED", omar), http.StatusOK)
	if shared.Direction != "credit" || shared.AmountFils != 12550 {
		t.Fatal("shared reference did not resolve to the recipient's event")
	}
	for _, reference := range []string{"A-OWN", "C-SALE", "missing"} {
		r := get("/api/activity/"+reference, omar)
		statusTest(t, r, http.StatusNotFound)
		body, err := io.ReadAll(r.Body)
		if err != nil || string(body) != "{\"error\":\"Activity not found.\"}\n" {
			t.Fatal("private and nonexistent activity must be indistinguishable")
		}
	}
}
