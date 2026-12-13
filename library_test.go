package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPublishedLibrary(t *testing.T) {
	var rows []struct{ ID, File, Capture, Export, Group string }
	body, err := reportFiles.ReadFile("report/library/catalog.json")
	if err != nil || json.Unmarshal(body, &rows) != nil {
		t.Fatal("missing catalog")
	}
	ids, keys := map[string]bool{}, map[string]bool{}
	for _, row := range rows {
		if len(row.ID) < 7 || !strings.HasPrefix(row.ID, "SP-") || !fs.ValidPath(row.ID) || ids[row.ID] || !fs.ValidPath(row.File) {
			t.Fatal(row.ID)
		}
		ids[row.ID] = true
		keys[row.ID[:5]] = true
	}
	totals := map[string]int{}
	pages := showcase(newVisits(), "")
	for _, row := range rows {
		for _, related := range []string{row.Capture, row.Export} {
			if related != "" && !ids[related] {
				t.Fatal(related)
			}
		}
		path := "report/library/" + row.File
		info, err := fs.Stat(reportFiles, path)
		if err != nil || info.Size() == 0 {
			t.Fatal(path)
		}
		ext := row.ID[strings.LastIndex(row.ID, "."):]
		totals[ext]++
		switch ext {
		case ".md":
			var doc struct{ Body string }
			raw, err := reportFiles.ReadFile(path + ".json")
			if err != nil || json.Unmarshal(raw, &doc) != nil || doc.Body == "" || strings.Contains(doc.Body, "<script") {
				t.Fatal(path)
			}
			for _, part := range strings.Split(doc.Body, "href=\"#file/")[1:] {
				target, _, _ := strings.Cut(part, "\"")
				if !ids[target] {
					t.Fatalf("%s links to unknown artifact %s", path, target)
				}
			}
		case ".html":
			w := httptest.NewRecorder()
			pages.ServeHTTP(w, httptest.NewRequest("GET", "http://localhost/"+path, nil))
			if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Security-Policy"), "sandbox") || strings.Contains(w.Body.String(), "<script") || row.Capture == "" {
				t.Fatal(row.ID)
			}
		case ".js", ".mjs":
			if !strings.HasSuffix(row.File, ".txt") {
				t.Fatal(row.ID)
			}
		}
	}
	if len(ids) != 1279 || len(keys) != 41 || totals[".md"] != 159 || totals[".png"] != 648 || totals[".html"] != 6 {
		t.Fatalf("incomplete project library %v", totals)
	}
}

// A QA return can be stored in both the first reviewer's working folder
// and the numbered handoff. The index must never merge different findings.
func TestReviewReports(t *testing.T) {
	var history struct {
		Tickets []struct {
			Key  string
			Work []struct{ Role, Result string }
		}
	}
	var rows []struct {
		ID               string
		OriginalEvidence []string
	}
	read := func(name string) []byte {
		t.Helper()
		data, err := reportFiles.ReadFile("report/" + name)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	if json.Unmarshal(read("history.json"), &history) != nil || json.Unmarshal(read("library/catalog.json"), &rows) != nil {
		t.Fatal("missing exhibition data")
	}
	ids := map[string]bool{}
	for _, row := range rows {
		ids[row.ID] = true
	}
	canonical := map[string]bool{}
	returns := map[string]string{}
	submitted, redo, duplicates, checks := 0, 0, 0, 0
	for _, ticket := range history.Tickets {
		attempt := 0
		for _, w := range ticket.Work {
			if !strings.HasPrefix(w.Role, "qa") || w.Result == "released" {
				continue
			}
			attempt++
			stem := ticket.Key + "/"
			if w.Result == "rework" {
				stem += fmt.Sprintf("rework-%d-", attempt)
				redo++
			} else {
				submitted++
				if w.Role == "qa-b" {
					stem += "qa-b/"
				}
			}
			id := stem + "qa-report.json"
			if ids[id] {
				var report struct {
					OK            bool
					SHA           string
					BrowserChecks []json.RawMessage
				}
				if json.Unmarshal(read("library/"+id), &report) != nil || report.OK != (w.Result == "submitted") || len(report.SHA) != 40 {
					t.Fatal(id)
				}
				checks += len(report.BrowserChecks)
			} else {
				id = stem + "qa-report.md"
				if !ids[id] || w.Result != "submitted" {
					t.Fatal(id)
				}
			}
			if canonical[id] {
				t.Fatal("duplicate review", id)
			}
			canonical[id] = true
			if w.Result == "rework" {
				returns[ticket.Key] = id
			}
		}
	}
	for _, row := range rows {
		for _, name := range row.OriginalEvidence {
			if !ids[row.ID[:6]+name] {
				t.Fatal(row.ID, name)
			}
		}
		if canonical[row.ID] || !(strings.HasSuffix(row.ID, "qa-report.md") || strings.HasSuffix(row.ID, "qa-report.json")) {
			continue
		}
		primary := returns[row.ID[:5]]
		if primary == "" || !bytes.Equal(read("library/"+primary), read("library/"+row.ID)) {
			t.Fatalf("unmatched QA report %s", row.ID)
		}
		duplicates++
	}
	if submitted != 36 || redo != 9 || duplicates != 5 || checks != 196 {
		t.Fatalf("report totals changed: %d submissions, %d returns, %d copies, %d browser records", submitted, redo, duplicates, checks)
	}
}
