package main

import (
	"database/sql"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestSavedRecipientsPersistenceAndIsolation(t *testing.T) {
	db, server, path, primary, secondary := fixtureServer(t)
	amina := signInTest(t, server, fixtureEmail, primary)
	omar := signInTest(t, server, secondFixtureEmail, secondary)
	const base = "/api/recipients"
	list := func(s *httptest.Server, cookie *http.Cookie) []savedRecipient {
		return decodeTest[[]savedRecipient](t, callTest(t, s, "GET", base, nil, cookie), 200)
	}
	add := func(cookie *http.Cookie) savedRecipient {
		return decodeTest[savedRecipient](t, callTest(t, server, "POST", base,
			[]byte(`{"name":"  Demo Supplier  ","reference":" demo-1042 "}`), cookie), 201)
	}
	if got := list(server, amina); got == nil || len(got) != 0 {
		t.Fatalf("expected an empty array, got %#v", got)
	}
	active, archived, other := add(amina), add(amina), add(omar)
	if _, err := hex.DecodeString(active.ID); err != nil || len(active.ID) != 32 || active.ID == archived.ID || active.ID == other.ID || active.Name != "Demo Supplier" || active.Reference != "DEMO-1042" {
		t.Fatalf("invalid saved recipient: %+v (%v)", active, err)
	}
	if got := list(server, omar); !slices.Equal(got, []savedRecipient{other}) {
		t.Fatalf("Omar saw unexpected recipients: %+v", got)
	}
	name := []byte(`{"name":"Office Supplies"}`)
	for _, op := range []struct {
		method string
		path   string
		body   []byte
	}{{"PATCH", base + "/" + active.ID, name}, {"DELETE", base + "/" + archived.ID, nil}} {
		statusTest(t, callTest(t, server, op.method, op.path, op.body, nil), 401)
		statusTest(t, callTest(t, server, op.method, op.path, op.body, omar), 404)
	}
	renameURL := base + "/" + active.ID
	crossOrigin := requestTest(t, server, "PATCH", renameURL, name, amina)
	crossOrigin.Header.Set("Sec-Fetch-Site", "cross-site")
	crossOrigin.Header.Set("Origin", "https://different.example.test")
	res, err := server.Client().Do(crossOrigin)
	if err != nil {
		t.Fatal(err)
	}
	statusTest(t, res, 403)
	renamed := decodeTest[savedRecipient](t, callTest(t, server, "PATCH", renameURL, name, amina), 200)
	if renamed != (savedRecipient{ID: active.ID, Name: "Office Supplies", Reference: active.Reference}) {
		t.Fatalf("rename changed identity or reference: %+v", renamed)
	}
	archiveURL := base + "/" + archived.ID
	statusTest(t, callTest(t, server, "DELETE", archiveURL, nil, amina), 204)
	statusTest(t, callTest(t, server, "PATCH", archiveURL, name, amina), 404)
	statusTest(t, callTest(t, server, "DELETE", archiveURL, nil, amina), 404)
	if got := list(server, amina); !slices.Equal(got, []savedRecipient{renamed}) {
		t.Fatalf("Amina saw unexpected active recipients: %+v", got)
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
	restarted := httptest.NewServer(newHandler(reopened, "recipient-restart"))
	defer restarted.Close()
	if got := list(restarted, amina); !slices.Equal(got, []savedRecipient{renamed}) {
		t.Fatalf("Amina's directory changed after restart: %+v", got)
	}
	if got := list(restarted, omar); !slices.Equal(got, []savedRecipient{other}) {
		t.Fatalf("Omar's directory changed after restart: %+v", got)
	}
	var archivedAt int64
	if err := reopened.QueryRow(`SELECT archived_at FROM saved_recipients WHERE customer_id = 'SP-A' AND id = ?`, archived.ID).Scan(&archivedAt); err != nil || archivedAt <= 0 {
		t.Fatalf("archived record not retained: time=%d, err=%v", archivedAt, err)
	}
	assertRecipientLedgerUntouched(t, reopened)
}

func assertRecipientLedgerUntouched(t *testing.T, db *sql.DB) {
	t.Helper()
	for query, want := range map[string]int64{
		`SELECT count(*) FROM activity`:                           0,
		`SELECT count(*) FROM account_activity`:                   0,
		`SELECT count(*) FROM transfer_quotes`:                    0,
		`SELECT balance_fils FROM accounts WHERE id = 'SP-A-CUR'`: 750000,
		`SELECT balance_fils FROM accounts WHERE id = 'SP-A-SAV'`: 200000,
		`SELECT balance_fils FROM accounts WHERE id = 'SP-B-CUR'`: 100000,
	} {
		var got int64
		if err := db.QueryRow(query).Scan(&got); err != nil || got != want {
			t.Fatalf("%s: got %d (%v), want %d", query, got, err, want)
		}
	}
}

func TestSavedRecipientValidation(t *testing.T) {
	db, server, _, primary, _ := fixtureServer(t)
	amina := signInTest(t, server, fixtureEmail, primary)
	const base = "/api/recipients"
	statusTest(t, callTest(t, server, "GET", base, nil, nil), 401)
	statusTest(t, callTest(t, server, "POST", base, []byte(`{"name":"Demo Supplier","reference":"DEMO-1"}`), nil), 401)
	for _, body := range []string{
		`{}`, `null`, `{"name":" ","reference":"DEMO-1"}`, `{"name":"A\u200FB","reference":"DEMO-1"}`,
		`{"name":"A\nB","reference":"DEMO-1"}`, `{"name":"A","reference":"IBAN123"}`,
		`{"name":"A","reference":"DEMO-"}`, `{"name":"A","reference":"DEMO-1","customerId":"SP-B"}`,
		`{"name":"A","reference":"DEMO-1"} {}`, `{"name":"` + strings.Repeat("A", 81) + `","reference":"DEMO-1"}`,
		`{"name":"A","reference":"` + strings.Repeat("A", 4096) + `"}`,
	} {
		statusTest(t, callTest(t, server, "POST", base, []byte(body), amina), 400)
	}
	entry := decodeTest[savedRecipient](t, callTest(t, server, "POST", base,
		[]byte(`{"name":"Synthetic Vendor","reference":"DEMO-Z9"}`), amina), 201)
	for _, body := range []string{`{"name":""}`, `{"name":"New Name","reference":"DEMO-2"}`} {
		statusTest(t, callTest(t, server, "PATCH", base+"/"+entry.ID, []byte(body), amina), 400)
	}
	if got := decodeTest[[]savedRecipient](t, callTest(t, server, "GET", base, nil, amina), 200); !slices.Equal(got, []savedRecipient{entry}) {
		t.Fatalf("invalid writes changed the directory: %+v", got)
	}
	assertRecipientLedgerUntouched(t, db)
}
