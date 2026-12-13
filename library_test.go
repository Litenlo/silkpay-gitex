package main

import (
	"encoding/json"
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
