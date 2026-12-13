package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestAccountNickname(t *testing.T) {
	const path = "/api/accounts/SP-A-CUR"
	const suffix = "/nickname"
	const password = "synthetic-nickname-test"
	file := filepath.Join(t.TempDir(), "stand.sqlite")
	t.Setenv("SILKPAY_SECOND_DEMO_PASSWORD", password)
	db, err := openDemoDB(t.Context(), file, password)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := httptest.NewServer(newHandler(db, "nickname-test"))
	defer s.Close()
	owner := signInTest(t, s, fixtureEmail, password)
	other := signInTest(t, s, secondFixtureEmail, password)
	save := func(value any) []byte {
		body, err := json.Marshal(map[string]any{"nickname": value})
		if err != nil {
			t.Fatal(err)
		}
		return body
	}
	patch := func(body []byte, cookie *http.Cookie) *http.Response {
		return callTest(t, s, http.MethodPatch, path+suffix, body, cookie)
	}
	rejected := func(r *http.Response, code int) {
		t.Helper()
		decodeTest[map[string]string](t, r, code)
	}
	assertRead := func(want *string) {
		t.Helper()
		detail := decodeTest[accountDetail](t, callTest(t, s, http.MethodGet, path, nil, owner), http.StatusOK)
		list := decodeTest[accountList](t, callTest(t, s, http.MethodGet, "/api/accounts", nil, owner), http.StatusOK)
		for _, v := range []account{detail.account, list.Accounts[0]} {
			if v.ID != "SP-A-CUR" || v.Name != "Everyday Current" || v.BalanceFils != 750000 || (v.Nickname == nil) != (want == nil) || want != nil && *v.Nickname != *want {
				t.Fatalf("unexpected account: %+v", v)
			}
		}
		if len(detail.Activity) != 0 || list.Accounts[1].Nickname != nil || list.TotalFils != 950000 {
			t.Fatal("unrelated account data changed")
		}
	}
	assertRead(nil)
	rejected(patch(save("Private"), nil), http.StatusUnauthorized)
	foreign := decodeTest[map[string]string](t, patch(save("Private"), other), http.StatusNotFound)
	missing := decodeTest[map[string]string](t, callTest(t, s, http.MethodPatch, "/api/accounts/missing/nickname", save(nil), owner), http.StatusNotFound)
	if foreign["error"] != missing["error"] {
		t.Fatal("foreign account disclosed")
	}
	cross := requestTest(t, s, http.MethodPatch, path+suffix, save("Private"), owner)
	cross.Header.Set("Origin", "https://different.example.test")
	cross.Header.Set("Sec-Fetch-Site", "cross-site")
	if r := sendTest(t, s, cross); r.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-origin status: %d", r.StatusCode)
	}
	for _, body := range []string{`{}`, `null`, `[]`, `{"nickname":1}`, `{"nickname":"ok","nickname":null}`, `{"Nickname":null}`, `{"nickname":null,"owner":"SP-A"}`, `{"nickname":null} {}`, `{"nickname":`} {
		rejected(patch([]byte(body), owner), http.StatusBadRequest)
	}
	for _, value := range []string{"", " \u00a0 ", "a\tb", "a\n", "a\u2029b", "a\u202eb", strings.Repeat("🌿", 33)} {
		rejected(patch(save(value), owner), http.StatusBadRequest)
	}
	for _, want := range []string{"é", strings.Repeat("🌿", 32), "Épargne  يومية"} {
		out := decodeTest[accountNickname](t, patch(save("\u00a0"+want+"\u2003"), owner), http.StatusOK)
		if out.Name != "Everyday Current" || out.ID != "SP-A-CUR" || out.Nickname == nil || *out.Nickname != want {
			t.Fatalf("unexpected save: %+v", out)
		}
		assertRead(&want)
	}
	s.Close()
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := openDemoDB(t.Context(), file, "not-the-existing-password")
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	s = httptest.NewServer(newHandler(reopened, "reopened"))
	defer s.Close()
	owner = signInTest(t, s, fixtureEmail, password)
	want := "Épargne  يومية"
	assertRead(&want)
	for range 2 {
		if out := decodeTest[accountNickname](t, patch(save(nil), owner), http.StatusOK); out.Nickname != nil {
			t.Fatalf("reset not applied: %+v", out)
		}
	}
	assertRead(nil)
}
