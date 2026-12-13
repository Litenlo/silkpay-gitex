//go:build !js

package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

//go:embed site/*.gohtml
var layouts embed.FS

type localized map[string]string
type story struct {
	Title, Summary localized
}
type ticket struct {
	Key, Brief string
	DependsOn  []string
	Work       []struct {
		Role, Result, Summary string
		Start, End            int64
	}
}
type resource struct {
	ID, File, Group, Label string
	Width, Height          int
}
type project struct {
	GlyphCount       float64 `json:"glyphs"`
	stageMs, agentMs int64
	Labels           map[string]localized
	Tasks            map[string]story
	Tickets          []ticket
	Agents           []struct{ ID, Title string }
	Verification     struct{ Checks []struct{ Check string } }
	Cues             map[string]struct{ Text string }
	Files            map[string][]resource
	layout           *template.Template
}
type page struct {
	*project
	Lang, Kind, Slug, Base, Origin, Title, Description, Image string
	Browser                                                   bool
	Task                                                      *ticket
	Prev, Next                                                string
	Artwork                                                   *resource
}

var languages = []string{"en", "ar", "fr"}
var loadProject = sync.OnceValue(func() *project {
	p := new(project)
	read := func(name string, v any) {
		data, err := reportFiles.ReadFile("report/" + name)
		if err != nil {
			panic(err)
		}
		if err = json.Unmarshal(data, v); err != nil {
			panic(err)
		}
	}
	read("translations.json", p)
	read("history.json", p)
	read("show.json", p)
	p.stageMs = p.elapsed("")
	for _, a := range p.Agents {
		p.agentMs += p.elapsed(a.ID)
	}
	var entries []resource
	read("library/catalog.json", &entries)
	p.Files = make(map[string][]resource)
	for _, f := range entries {
		key, _, _ := strings.Cut(f.ID, "/")
		p.Files[key] = append(p.Files[key], f)
	}
	p.layout = template.Must(template.ParseFS(layouts, "site/*.gohtml"))
	return p
})

func (p *page) T(key string) string {
	if s := p.Labels[key][p.Lang]; s != "" {
		return s
	}
	return key
}
func (p *page) TaskTitle(key string) string { return p.Tasks[key].Title[p.Lang] }
func (p *page) Role(id string) string {
	for _, a := range p.Agents {
		if a.ID == id {
			return p.T(a.Title)
		}
	}
	return id
}
func (p *page) Link(lang string) string { return p.Base + "/" + lang + "/" + p.Slug }
func (p *page) Home() string            { return p.Base + "/" + p.Lang + "/" }
func (p *page) TicketURL(key string) string {
	return p.Home() + "artifacts/" + strings.ToLower(key) + "/"
}
func (p *page) Canonical() string { return p.Origin + p.Link(p.Lang) }
func (p *page) Transcript() []string {
	var lines []string
	for _, s := range []string{"home", "accounts", "transfer", "receipt", "plans", "application", "agreement", "servicing", "workflow"} {
		lines = append(lines, p.Cues[p.Lang+"-"+s].Text)
	}
	return lines
}
func (p *page) Sections() []string { return []string{"requirements", "pix", "development", "qa"} }
func (p *page) FilesFor(group string) []resource {
	var matches []resource
	for _, item := range p.Files[p.Task.Key] {
		if item.Group == group {
			matches = append(matches, item)
		}
	}
	return matches
}
func (p *page) Group(group string) string {
	return p.T(map[string]string{"requirements": "Requirements", "pix": "Pix designs", "development": "Development", "qa": "Testing"}[group])
}
func (p *page) Status(result string) string {
	return p.T(map[string]string{"submitted": "Submitted", "rework": "Returned for rework", "released": "Released"}[result])
}
func (p *page) LabelsForLinks() []string { return languages }

func (pr *project) pages(origin, base string) []*page {
	list := make([]*page, 0, len(languages)*(4+len(pr.Tickets)))
	for _, lang := range languages {
		add := func(kind, slug, title, summary string) *page {
			p := &page{project: pr, Lang: lang, Kind: kind, Slug: slug, Origin: origin, Base: base, Image: base + "/report/silkpay.png"}
			p.Title = p.T(title)
			if kind != "home" {
				p.Title += " · SilkPay"
			}
			p.Description = p.T(summary)
			list = append(list, p)
			return p
		}
		add("home", "", "SilkPay · An Islamic banking app built at GITEX GLOBAL 2026", "Six CodeGryphon agents delivered 41 tasks for a UAE banking prototype. Explore the results, play the build and try SilkPay in three languages.")
		add("demo", "demo/", "Watch SilkPay in action", "See how Amina transfers AED, compares equipment financing and reads her murabaha agreement. Follow the narrated tour or explore the demo bank.")
		add("build", "build/", "How SilkPay came together", "Replay the work of six CodeGryphon agents on 41 tasks, from requirements and Pix designs through Go development and browser tests.")
		add("artifacts", "artifacts/", "Project artifacts", "Browse 1,279 files from 41 tasks, including requirements, Pix screens, implementation notes, QA reports and evidence of retests.")
		for i, t := range pr.Tickets {
			copy := pr.Tasks[t.Key]
			p := add("task", "artifacts/"+strings.ToLower(t.Key)+"/", t.Key+" · "+copy.Title[lang], copy.Summary[lang])
			p.Task = &pr.Tickets[i]
			if i > 0 {
				p.Prev = pr.Tickets[i-1].Key
			}
			if i+1 < len(pr.Tickets) {
				p.Next = pr.Tickets[i+1].Key
			}
			for _, f := range pr.Files[t.Key] {
				if strings.HasSuffix(f.File, ".png") && f.Width >= 900 && f.Height <= f.Width &&
					!strings.Contains(f.ID, "rework") && !strings.Contains(f.ID, "error") && !strings.Contains(f.ID, "retry") {
					p.Artwork = &f
					p.Image = base + "/report/library/" + f.File
					if f.ID == "SP-41/home-1440.png" || f.ID == "SP-31/qa-b/qa-arabic-offer-1440.png" || strings.Contains(f.ID, "/qa-b/qa-") {
						break
					}
				}
			}
		}
	}
	return list
}

func (p *page) render() ([]byte, error) {
	var b bytes.Buffer
	err := p.layout.ExecuteTemplate(&b, "index.gohtml", p)
	return b.Bytes(), err
}

func sitemap(pages []*page) []byte {
	var b bytes.Buffer
	b.WriteString(xml.Header + `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">`)
	for _, p := range pages {
		fmt.Fprintf(&b, "\n<url><loc>%s</loc>", template.HTMLEscapeString(p.Canonical()))
		for _, lang := range []string{"en", "ar", "fr", "x-default"} {
			target := lang
			if target == "x-default" {
				target = "en"
			}
			fmt.Fprintf(&b, `<xhtml:link rel="alternate" hreflang="%s" href="%s"/>`, lang, template.HTMLEscapeString(p.Origin+p.Link(target)))
		}
		b.WriteString("</url>")
	}
	b.WriteString("\n</urlset>\n")
	return b.Bytes()
}
func robots(origin string) string {
	return "User-agent: *\nAllow: /\nSitemap: " + origin + "/sitemap.xml\n"
}

// Public hosts are fixed by the configured host check. On loopback use the
// caller's local port so linked versions work under tests and go run.
func registerReport(mux *http.ServeMux, publicHost string) {
	project := loadProject()
	origin := func(r *http.Request) string {
		if publicHost != "" {
			return "https://" + publicHost
		}
		return "http://" + r.Host
	}
	render := func(w http.ResponseWriter, r *http.Request, p page) {
		p.Origin = origin(r)
		body, err := p.render()
		if err != nil {
			http.Error(w, "Report unavailable", 500)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(body)
	}
	for _, p := range project.pages("", "") {
		mux.HandleFunc("GET "+p.Link(p.Lang)+"{$}", func(w http.ResponseWriter, r *http.Request) { render(w, r, *p) })
	}
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		lang := r.URL.Query().Get("lang")
		if lang != "ar" && lang != "fr" {
			lang = "en"
		}
		http.Redirect(w, r, "/"+lang+"/", http.StatusFound)
	})
	mux.HandleFunc("GET /sitemap.xml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		w.Write(sitemap(project.pages(origin(r), "")))
	})
	mux.HandleFunc("GET /robots.txt", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprint(w, robots(origin(r)))
	})
}

// exportReport writes the same pages as the HTTP service. Only the public
// origin, path prefix and the demo runtime differ in the static edition.
func exportReport(address, directory string) error {
	u, err := url.Parse(address)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return fmt.Errorf("invalid public URL")
	}
	prefix := strings.TrimSuffix(u.Path, "/")
	pages := loadProject().pages(u.Scheme+"://"+u.Host, prefix)
	write := func(name string, data []byte) error {
		if !fs.ValidPath(name) {
			return fmt.Errorf("invalid page path %q", name)
		}
		file := filepath.Join(directory, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
			return err
		}
		return os.WriteFile(file, data, 0644)
	}
	for _, p := range pages {
		p.Browser = true
		body, err := p.render()
		if err != nil {
			return err
		}
		if err = write(p.Lang+"/"+p.Slug+"index.html", body); err != nil {
			return err
		}
		if p.Kind == "home" && p.Lang == "en" {
			if err = write("index.html", body); err != nil {
				return err
			}
		}
	}
	if err = write("robots.txt", []byte(robots(strings.TrimSuffix(address, "/")))); err != nil {
		return err
	}
	return write("sitemap.xml", sitemap(pages))
}

func (p *page) FileURL(id string) string { return p.Home() + "artifacts/#file/" + id }

// Use the union of submitted and returned stages, just as the interactive
// replay does. Parallel work counts once and closed hours do not add time.
func (pr *project) elapsed(role string) int64 {
	type interval struct{ start, end int64 }
	var ranges []interval
	for _, t := range pr.Tickets {
		for _, work := range t.Work {
			if (role == "" || work.Role == role) && (work.Result == "submitted" || work.Result == "rework") {
				ranges = append(ranges, interval{work.Start, work.End})
			}
		}
	}
	sort.Slice(ranges, func(i, j int) bool { return ranges[i].start < ranges[j].start })
	var sum, end int64
	for _, r := range ranges {
		if r.end > end {
			sum += r.end - max(r.start, end)
			end = r.end
		}
	}
	return sum
}

func (p *page) duration(ms int64) string {
	format := localized{"en": "%dh %02dm", "fr": "%d h %02d min", "ar": "%d س %02d د"}[p.Lang]
	return fmt.Sprintf(format, ms/3600000, ms/60000%60)
}

func (p *page) StageTime() string { return p.duration(p.stageMs) }
func (p *page) AgentTime() string { return p.duration(p.agentMs) }
func (p *page) decimal(v float64, digits int) string {
	sep, point := ",", "."
	if p.Lang == "fr" {
		sep, point = " ", ","
	}
	whole, frac, ok := strings.Cut(fmt.Sprintf("%.*f", digits, v), ".")
	for pos := len(whole) - 3; pos > 0; pos -= 3 {
		whole = whole[:pos] + sep + whole[pos:]
	}
	if ok {
		return whole + point + frac
	}
	return whole
}
func (p *page) Glyphs() string { return p.decimal(p.GlyphCount, 0) }
func (p *page) Usage() string {
	return strings.ReplaceAll(p.T("{count} glyphs"), "{count}", p.decimal(p.GlyphCount, 2))
}

const proUSD, proGlyphs = 39, 2500

func (p *page) Cost() string        { return p.estimatedCost(2) }
func (p *page) RoundedCost() string { return p.estimatedCost(0) }

func (p *page) estimatedCost(digits int) string {
	price := p.decimal(p.GlyphCount*proUSD/proGlyphs, digits)
	if p.Lang == "fr" {
		return "≈ " + price + " $US"
	}
	return "≈ $" + price
}
func (p *page) Basis() string {
	return strings.NewReplacer("{price}", p.decimal(proUSD, 0), "{count}", p.decimal(proGlyphs, 0)).Replace(p.T("Estimated value of usage across the six chats at the Pro rate of USD {price} per {count} glyphs on December 13, 2026. Actual charges depend on the packages purchased."))
}
func (p *page) AgentText(id string) string {
	return p.T(map[string]string{
		"analyst":     "Mapped customer journeys, pricing rules and acceptance criteria for AED accounts and financing.",
		"designer":    "Built a shared Pix file with editable screens, imagery, print layouts and right-to-left variations.",
		"developer-a": "Built customer journeys in the browser, including statements, transfers and the final visual redesign.",
		"developer-b": "Worked on the Go APIs, SQLite transactions, French localization and plan comparison.",
		"qa":          "Checked builds against the acceptance criteria and prepared interactive walkthroughs.",
		"qa-b":        "Tested journeys on desktop and mobile, verified the redesign and rehearsed the multilingual release.",
	}[id])
}
