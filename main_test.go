package main

import (
	"crypto/pbkdf2"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestSeedAndRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "demo.sqlite")
	password := string(randBytes(24))
	db, err := openDemoDB(t.Context(), path, password)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var customers, iterations int
	var email string
	var salt, hash []byte
	if err := db.QueryRow(`SELECT count(*) FROM customers`).Scan(&customers); err != nil || customers != 2 {
		t.Fatalf("customer count = %d, err = %v", customers, err)
	}
	if err := db.QueryRow(`SELECT email, password_salt, password_hash, password_iterations FROM customers WHERE id = 'SP-A'`).Scan(&email, &salt, &hash, &iterations); err != nil {
		t.Fatal(err)
	}
	derived, err := pbkdf2.Key(sha256.New, password, salt, iterations, 32)
	if err != nil || email != fixtureEmail || len(salt) != 16 || iterations != passwordIterations || subtle.ConstantTimeCompare(hash, derived) != 1 {
		t.Fatal("synthetic customer credential was not seeded as a salted hash")
	}
	var accounts int
	if err := db.QueryRow(`SELECT count(*) FROM accounts`).Scan(&accounts); err != nil || accounts != 3 {
		t.Fatalf("account count = %d, err = %v", accounts, err)
	}
	for _, want := range []struct {
		id, owner string
		balance   int64
	}{{"SP-A-CUR", "SP-A", 750000}, {"SP-A-SAV", "SP-A", 200000}, {"SP-B-CUR", "SP-B", 100000}} {
		var balance int64
		var storage string
		if err := db.QueryRow(`SELECT balance_fils, typeof(balance_fils) FROM accounts WHERE id = ? AND customer_id = ? AND currency = 'AED'`, want.id, want.owner).Scan(&balance, &storage); err != nil || balance != want.balance || storage != "integer" {
			t.Fatalf("%s: balance = %d (%s), want %d integer; err = %v", want.id, balance, storage, want.balance, err)
		}
	}
	var cost, profit int64
	var owned, installments int
	if err := db.QueryRow(`SELECT cost_fils, profit_fils, bank_owned, installment_count FROM equipment WHERE display_name = 'Work Laptop Kit'`).Scan(&cost, &profit, &owned, &installments); err != nil || cost != 400000 || profit != 40000 || owned != 1 || installments != 4 {
		t.Fatalf("equipment = %d/%d/%d/%d; err = %v", cost, profit, owned, installments, err)
	}
	if _, err := db.Exec(`UPDATE accounts SET balance_fils = 1.5 WHERE id = 'SP-A-CUR'`); err == nil {
		t.Fatal("SQLite accepted fractional fils")
	}
	if _, err := db.Exec(`UPDATE accounts SET customer_id = 'missing' WHERE id = 'SP-A-CUR'`); err == nil {
		t.Fatal("SQLite accepted an account with no customer")
	}
	if _, err := db.Exec(`UPDATE accounts SET balance_fils = 725000 WHERE id = 'SP-A-CUR'`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := openDemoDB(t.Context(), path, "different-on-restart")
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	var balance int64
	var reopenedHash []byte
	if err := reopened.QueryRow(`SELECT a.balance_fils, c.password_hash FROM accounts a JOIN customers c ON a.customer_id = c.id WHERE a.id = 'SP-A-CUR'`).Scan(&balance, &reopenedHash); err != nil || balance != 725000 || subtle.ConstantTimeCompare(hash, reopenedHash) != 1 {
		t.Fatalf("restart did not preserve balance and password hash; balance = %d; err = %v", balance, err)
	}
}

func TestUpgradeFromBootstrap(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bootstrap.sqlite")
	old, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer old.Close()
	ctx := t.Context()
	password := "fixture-" + t.Name()
	tx, err := old.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if err := initializeBootstrap(ctx, tx, password); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(`UPDATE accounts SET balance_fils = 750125 WHERE id = 'SP-A-CUR'`); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}
	db, err := openDemoDB(ctx, path, "not-the-existing-password")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var version int
	if err := db.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil || version != 10 {
		t.Fatalf("version = %d, error = %v", version, err)
	}
	server := httptest.NewServer(newHandler(db, "migration"))
	defer server.Close()
	cookie := signInTest(t, server, fixtureEmail, password)
	v := decodeTest[accountList](t, callTest(t, server, http.MethodGet, "/api/accounts", nil, cookie), http.StatusOK)
	if v.TotalFils != 950125 || len(v.Accounts) != 2 {
		t.Fatalf("migration changed balances: %+v", v)
	}
}

func TestHealthAndStaticRoutes(t *testing.T) {
	db, err := openDemoDB(t.Context(), filepath.Join(t.TempDir(), "demo.sqlite"), "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	server := httptest.NewServer(newHandler(db, "tested-build"))
	defer server.Close()
	for _, tc := range []struct {
		path, mime string
		status     int
	}{
		{"/", "text/html", 200}, {"/style.css", "text/css", 200}, {"/ui.js", "javascript", 200}, {"/recipient_views.js", "javascript", 200}, {"/insight_views.js", "javascript", 200}, {"/agreement_views.js", "javascript", 200},
		{"/assets/welcome-mobile-480.jpg", "image/jpeg", 200},
		{"/assets/welcome-mobile-768.jpg", "image/jpeg", 200},
		{"/assets/welcome-desktop-720.jpg", "image/jpeg", 200},
		{"/assets/welcome-desktop-1440.jpg", "image/jpeg", 200},
		{"/assets/catalogue-mobile-480.jpg", "image/jpeg", 200},
		{"/assets/catalogue-mobile-768.jpg", "image/jpeg", 200},
		{"/assets/catalogue-desktop-720.jpg", "image/jpeg", 200},
		{"/assets/catalogue-desktop-1440.jpg", "image/jpeg", 200},
		{"/assets/work-laptop-kit.png", "image/png", 200}, {"/assets/", "text/plain", 404}, {"/main.go", "text/plain", 404},
		{"/.local/center-agent.key", "text/plain", 404}, {"/silkpay.sqlite", "text/plain", 404},
	} {
		t.Run(tc.path, func(t *testing.T) {
			r, err := server.Client().Get(server.URL + tc.path)
			if err != nil {
				t.Fatal(err)
			}
			defer r.Body.Close()
			body, err := io.ReadAll(r.Body)
			if err != nil || len(body) == 0 || r.StatusCode != tc.status || !strings.Contains(r.Header.Get("Content-Type"), tc.mime) || r.Header.Get("X-Content-Type-Options") != "nosniff" {
				t.Fatalf("status = %d, MIME = %q, bytes = %d; err = %v", r.StatusCode, r.Header.Get("Content-Type"), len(body), err)
			}
		})
	}
	assertHealth := func(code int, status string) {
		t.Helper()
		r, err := server.Client().Get(server.URL + "/health")
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		var health map[string]string
		if err := json.NewDecoder(r.Body).Decode(&health); err != nil || r.StatusCode != code || r.Header.Get("Cache-Control") != "no-store" || health["status"] != status || health["sha"] != "tested-build" {
			t.Fatalf("health = %v, code = %d, err = %v", health, r.StatusCode, err)
		}
	}
	assertHealth(http.StatusOK, "ok")
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	assertHealth(http.StatusServiceUnavailable, "unavailable")
}

func TestConfig(t *testing.T) {
	t.Setenv("PORT", "8765")
	t.Setenv("SILKPAY_DB", "some-demo.sqlite")
	t.Setenv("SILKPAY_SHA", "configured-sha")
	got, err := loadConfig()
	if err != nil || got != (config{port: "8765", dbPath: "some-demo.sqlite", sha: "configured-sha"}) {
		t.Fatalf("config = %+v, err = %v", got, err)
	}
	t.Setenv("PORT", "65536")
	if _, err := loadConfig(); err == nil {
		t.Fatal("accepted invalid port")
	}
}
