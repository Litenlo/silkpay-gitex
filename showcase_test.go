package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestShowcaseIsolation(t *testing.T) {
	visitors := newVisits()
	defer visitors.expire(time.Now().Add(time.Hour))
	server := httptest.NewServer(showcase(visitors, ""))
	defer server.Close()
	client := func() *http.Client {
		jar, _ := cookiejar.New(nil)
		return &http.Client{Jar: jar, Timeout: 10 * time.Second}
	}
	a, b := client(), client()
	send := func(c *http.Client, method, path, body string, want int) string {
		t.Helper()
		req, err := http.NewRequestWithContext(t.Context(), method, server.URL+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		r, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		buf, err := io.ReadAll(r.Body)
		if err != nil || r.StatusCode != want {
			t.Fatalf("%s %s => %d (%s): %v", method, path, r.StatusCode, buf, err)
		}
		for _, cookie := range r.Cookies() {
			if !cookie.HttpOnly || cookie.Path == "/" || !strings.HasPrefix(path, cookie.Path) || cookie.SameSite != http.SameSiteStrictMode {
				t.Fatal("unscoped demo cookie")
			}
		}
		return string(buf)
	}
	for _, route := range []string{"/", "/bank/", "/tour/", "/report/site.js", "/report/history.json", "/report/show.json", "/report/audio/ar-home.wav"} {
		send(a, "GET", route, "", 200)
	}
	for _, route := range []string{"/api/accounts", "/main.go", "/report/audio/", "/assets/", "/go.mod", "/dist/", "/report/"} {
		send(a, "GET", route, "", 404)
	}
	send(a, "GET", "/bank/api/session", "", 401)
	if len(visitors.guests) != 0 {
		t.Fatal("assets allocated a database")
	}
	login := string(loginJSON(fixtureEmail, "demo-only"))
	send(a, "POST", "/bank/api/sign-in", login, 200)
	send(a, "PATCH", "/bank/api/accounts/SP-A-CUR/nickname", "{\"nickname\":\"Travel\"}", 200)
	send(a, "GET", "/tour/api/session", "", 401)
	send(a, "POST", "/tour/api/sign-in", login, 200)
	send(b, "POST", "/bank/api/sign-in", login, 200)
	check := func(c *http.Client, prefix string, custom bool) {
		t.Helper()
		got := send(c, "GET", prefix+"/api/accounts", "", 200)
		if strings.Contains(got, "Travel") != custom {
			t.Fatal("unexpected nickname across guest scopes")
		}
	}
	check(a, "/bank", true)
	check(a, "/tour", false)
	check(b, "/bank", false)
	send(a, "POST", "/tour/api/reset", "", 204)
	send(a, "GET", "/tour/api/session", "", 401)
	check(a, "/bank", true)
	send(a, "POST", "/bank/api/reset", "", 204)
	send(a, "POST", "/bank/api/sign-in", login, 200)
	check(a, "/bank", false)
	check(b, "/bank", false)
	visitors.expire(time.Now().Add(guestTTL + time.Minute))
	send(b, "GET", "/bank/api/session", "", 401)
	if len(visitors.guests) != 0 {
		t.Fatal("expired guests retained")
	}
}

func TestExhibitionRecords(t *testing.T) {
	var data struct {
		ElapsedMs, WorkedMs, FinishedAt int64
		Glyphs                          float64
		Agents                          []struct {
			ID       string
			WorkedMs int64
		}
		Tickets []struct {
			Key               string
			Created, Finished int64
			Work              []struct {
				Role, Result, Summary string
				Start, End            int64
			}
		}
	}
	buf, err := reportFiles.ReadFile("report/history.json")
	if err != nil || json.Unmarshal(buf, &data) != nil {
		t.Fatal("report missing or invalid")
	}
	if len(data.Agents) != 6 || len(data.Tickets) != 41 || data.Glyphs != 18536.580049 {
		t.Fatal("unexpected release totals")
	}
	roles := map[string]bool{}
	var work int64
	for _, a := range data.Agents {
		roles[a.ID] = true
		work += a.WorkedMs
	}
	first := data.FinishedAt
	count, rework := 0, 0
	for i, ticket := range data.Tickets {
		if ticket.Key != fmt.Sprintf("SP-%02d", i+1) || len(ticket.Work) == 0 || ticket.Finished > data.FinishedAt {
			t.Fatal(ticket.Key)
		}
		for _, w := range ticket.Work {
			if !roles[w.Role] || w.End < w.Start || w.Start < ticket.Created || w.End > ticket.Finished {
				t.Fatal(ticket.Key, w.Role)
			}
			first = min(first, w.Start)
			if w.Result == "rework" {
				rework++
			}
			if w.Summary != "" {
				count++
			}
		}
	}
	if work != data.WorkedMs || data.ElapsedMs != data.FinishedAt-first || count != 114 || rework != 9 {
		t.Fatal("assignment totals disagree")
	}
	var plan struct {
		Cues map[string]struct {
			Text string
			Ms   int
		}
	}
	buf, err = reportFiles.ReadFile("report/show.json")
	if err != nil || json.Unmarshal(buf, &plan) != nil || len(plan.Cues) != 27 {
		t.Fatal("expected 27 cues")
	}
	for key, cue := range plan.Cues {
		audio, err := reportFiles.ReadFile("report/audio/" + key + ".wav")
		if err != nil || len(audio) < 44 || string(audio[:4]) != "RIFF" || cue.Ms < 1 || cue.Text == "" {
			t.Fatal(key)
		}
	}
}
