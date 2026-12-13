//go:build !js

package main

import (
	"encoding/xml"
	"html"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalizedReport(t *testing.T) {
	const origin = "https://example.org"
	pages := loadProject().pages(origin, "/silkpay-gitex")
	var index struct {
		URLs []struct {
			Location  string `xml:"loc"`
			Alternate []struct {
				Href string `xml:"href,attr"`
			} `xml:"link"`
		} `xml:"url"`
	}
	if err := xml.Unmarshal(sitemap(pages), &index); err != nil {
		t.Fatal(err)
	}
	if len(pages) != 135 || len(index.URLs) != len(pages) {
		t.Fatal("Expected 41 tasks and 4 sections in each of 3 languages")
	}
	unique := map[string]bool{}
	for i, p := range pages {
		entry := index.URLs[i]
		url := p.Canonical()
		if unique[url] || url != entry.Location || len(entry.Alternate) != 4 {
			t.Fatalf("Sitemap error for %s", url)
		}
		unique[url] = true
		body, err := p.render()
		if err != nil {
			t.Fatal(err)
		}
		s := string(body)
		if p.Description == "" || p.Title == "" || strings.Count(s, "<h1>") != 1 || !strings.Contains(s, `<link rel="canonical" href="`+url+`">`) || strings.Contains(s, "#ZgotmplZ") {
			t.Errorf("Check HTML head or H1 for %s", url)
		}
		for _, link := range entry.Alternate {
			if !strings.Contains(s, `href="`+link.Href+`"`) {
				t.Errorf("Missing alternate on %s", url)
			}
		}
		switch p.Kind {
		case "home":
			if p.Lang == "en" && (p.StageTime() != "17h 39m" || p.AgentTime() != "29h 02m" || p.Cost() != "≈ $289.17") {
				t.Errorf("Check display totals for %s", url)
			}
		case "artifacts":
			if !strings.Contains(s, `id="files"`) || strings.Count(s, `class="story-card"`) != 41 {
				t.Errorf("Missing file index or task links on %s", url)
			}
		case "task":
			if p.TaskTitle(p.Task.Key) == "" || !strings.Contains(html.UnescapeString(s), p.TaskTitle(p.Task.Key)) || !strings.Contains(s, "#file/"+p.Task.Key+"/") {
				t.Errorf("Missing task information on %s", url)
			}
		case "demo":
			for _, cue := range p.Transcript() {
				if cue == "" {
					t.Errorf("Empty caption on %s", url)
				}
			}
		}
	}
	for _, entry := range index.URLs {
		for _, a := range entry.Alternate {
			if !unique[a.Href] {
				t.Errorf("Unknown language alternate %s", a.Href)
			}
		}
	}
}

func TestReportRoutes(t *testing.T) {
	mux := http.NewServeMux()
	registerReport(mux, "example.org")
	for path, want := range map[string]int{"/?lang=ar": 302, "/fr/": 200, "/ar/artifacts/sp-31/": 200, "/en/artifacts/sp-42/": 404, "/sitemap.xml": 200, "/robots.txt": 200} {
		res := httptest.NewRecorder()
		mux.ServeHTTP(res, httptest.NewRequest("GET", path, nil))
		if res.Code != want {
			t.Errorf("GET %s returned %d", path, res.Code)
		}
		if want == 302 && res.Header().Get("Location") != "/ar/" {
			t.Error("Arabic redirect lost")
		}
		if want == 200 && !strings.Contains(res.Body.String(), "https://example.org/") {
			t.Errorf("Missing public origin on %s", path)
		}
	}
}

func TestStaticExportAtDomainRoot(t *testing.T) {
	const origin = "https://gitex.codegryphon.ai"
	root := t.TempDir()
	if err := exportReport(origin, root); err != nil {
		t.Fatal(err)
	}
	check := func(file string, want ...string) {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(root, file))
		if err != nil {
			t.Fatal(err)
		}
		for _, marker := range want {
			if !strings.Contains(string(b), marker) {
				t.Errorf("%s missing %s", file, marker)
			}
		}
		if strings.Contains(string(b), "/silkpay-gitex/") {
			t.Errorf("project prefix leaked into %s", file)
		}
	}
	check("index.html", `data-runtime="browser"`, `href="`+origin+`/en/"`)
	check("fr/demo/index.html", `data-runtime="browser"`, `src="/report/site.js"`, `href="/bank/?lang=fr"`)
	check("ar/artifacts/sp-31/index.html", `dir="rtl"`, origin+"/fr/artifacts/sp-31/")
	check("sitemap.xml", origin+"/ar/artifacts/sp-31/", origin+"/fr/demo/")
	check("robots.txt", "Sitemap: "+origin+"/sitemap.xml")
	mux := http.NewServeMux()
	registerReport(mux, "gitex.codegryphon.ai")
	res := httptest.NewRecorder()
	mux.ServeHTTP(res, httptest.NewRequest("GET", "/en/demo/", nil))
	if strings.Contains(res.Body.String(), `data-runtime="browser"`) {
		t.Error("HTTP server must use native handlers")
	}
}
