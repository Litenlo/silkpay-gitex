package main

import (
	"context"
	"database/sql"
	"embed"
	"encoding/base64"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

//go:embed report
var reportFiles embed.FS

const (
	guestTTL    = 30 * time.Minute
	maxGuests   = 96
	guestCookie = "silkpay_visit"
)

type scopeKey struct{}
type scope struct {
	path   string
	secure bool
}

func (s scope) cookie(name, value string, maxAge int) *http.Cookie {
	return &http.Cookie{Name: name, Value: value, Path: s.path, HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: s.secure, MaxAge: maxAge}
}

type guest struct {
	db      *sql.DB
	api     http.Handler
	last    time.Time
	active  int
	retired bool
}
type visits struct {
	mu       sync.Mutex
	guests   map[string]*guest
	signIns  chan struct{}
	creating int
}

func newVisits() *visits {
	return &visits{guests: make(map[string]*guest), signIns: make(chan struct{}, 4)}
}
func (v *visits) retire(key string, g *guest) {
	delete(v.guests, key)
	g.retired = true
	if g.active == 0 {
		g.db.Close()
	}
}
func (v *visits) expire(now time.Time) {
	v.mu.Lock()
	defer v.mu.Unlock()
	for key, g := range v.guests {
		if g.active == 0 && now.Sub(g.last) >= guestTTL {
			v.retire(key, g)
		}
	}
}
func (v *visits) release(g *guest) {
	v.mu.Lock()
	defer v.mu.Unlock()
	g.active--
	if g.retired && g.active == 0 {
		g.db.Close()
	}
}

// A visitor's manual demo and narrated tour have separate, disposable ledgers.
// Only a sign-in may allocate a database. Static files never allocate one.
func (v *visits) handler(s scope) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		login := r.Method == "POST" && r.URL.Path == "/api/sign-in"
		if login {
			select {
			case v.signIns <- struct{}{}:
				defer func() { <-v.signIns }()
			default:
				apiError(w, 429, "Sign-in is busy. Please retry.")
				return
			}
		}
		var id string
		if c, err := r.Cookie(guestCookie); err == nil {
			id = c.Value
		}
		now := time.Now()
		v.mu.Lock()
		key := s.path + id
		g := v.guests[key]
		if g != nil && g.active == 0 && now.Sub(g.last) >= guestTTL {
			v.retire(key, g)
			g = nil
		}
		if r.Method == "POST" && r.URL.Path == "/api/reset" {
			if g != nil {
				v.retire(key, g)
			}
			v.mu.Unlock()
			http.SetCookie(w, s.cookie(guestCookie, "", -1))
			http.SetCookie(w, s.cookie("silkpay_demo_session", "", -1))
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if g == nil {
			if !login {
				v.mu.Unlock()
				apiError(w, 401, "Sign in to continue.")
				return
			}
			if len(v.guests)+v.creating >= maxGuests {
				v.mu.Unlock()
				apiError(w, 503, "The demo is full. Try again later.")
				return
			}
			v.creating++
			v.mu.Unlock()
			db, err := openDemoDB(r.Context(), ":memory:", "demo-only")
			v.mu.Lock()
			v.creating--
			if err != nil {
				v.mu.Unlock()
				storeError(w, "start demo", err)
				return
			}
			id = base64.RawURLEncoding.EncodeToString(randBytes(32))
			key = s.path + id
			api := http.NewServeMux()
			registerBankAPI(api, db)
			g = &guest{db: db, api: api}
			v.guests[key] = g
		}
		g.last = now
		g.active++
		v.mu.Unlock()
		defer v.release(g)
		http.SetCookie(w, s.cookie(guestCookie, id, int(guestTTL.Seconds())))
		g.api.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), scopeKey{}, s)))
	}
}

func showcase(v *visits, publicHost string) http.Handler {
	router := http.NewServeMux()
	pages := http.FileServerFS(reportFiles)
	router.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, reportFiles, "report/index.html")
	})
	router.HandleFunc("GET /report/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/report/library/SP-31/pix-proof-") && strings.HasSuffix(r.URL.Path, ".html") {
			w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; img-src data:; frame-ancestors 'self'; base-uri 'none'; form-action 'none'; sandbox")
		}
		pages.ServeHTTP(w, r)
	})
	router.HandleFunc("GET /documents.zip", downloadDocuments)
	bank := http.FileServerFS(webFiles)
	for _, prefix := range []string{"/bank", "/tour"} {
		router.HandleFunc("GET "+prefix+"/{$}", func(w http.ResponseWriter, r *http.Request) {
			http.ServeFileFS(w, r, webFiles, "index.html")
		})
		router.Handle(prefix+"/api/", http.StripPrefix(prefix, v.handler(scope{path: prefix + "/", secure: publicHost != ""})))
	}
	// The bank's absolute asset paths stay compatible with the original web client.
	fs.WalkDir(webFiles, ".", func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && path != "index.html" && !strings.HasPrefix(path, "report/") {
			router.Handle("GET /"+path, bank)
		}
		return err
	})
	info, err := os.Stat("dist/silkpay.zip")
	sourceOK := err == nil && info.Mode().IsRegular()
	router.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"status": "ok", "mode": "showcase", "source": sourceOK})
	})
	if sourceOK {
		router.HandleFunc("GET /silkpay.zip", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Disposition", "attachment; filename=silkpay.zip")
			http.ServeFile(w, r, "dist/silkpay.zip")
		})
	}
	protected := http.NewCrossOriginProtection().Handler(router)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if name, _, err := net.SplitHostPort(host); err == nil {
			host = name
		}
		local := host == "127.0.0.1" || strings.EqualFold(host, "localhost")
		if (publicHost == "" && !local) || (publicHost != "" && !strings.EqualFold(host, publicHost)) {
			http.Error(w, "Unexpected host", 403)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'self'; form-action 'self'")
		protected.ServeHTTP(w, r)
	})
}

func runShowcase() error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	addr := os.Getenv("SILKPAY_BIND")
	if addr == "" {
		addr = "127.0.0.1"
	}
	v := newVisits()
	done := make(chan struct{})
	defer close(done)
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for {
			select {
			case now := <-ticker.C:
				v.expire(now)
			case <-done:
				return
			}
		}
	}()
	server := &http.Server{Addr: net.JoinHostPort(addr, cfg.port), Handler: showcase(v, os.Getenv("SILKPAY_PUBLIC_HOST")),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 60 * time.Second}
	log.Printf("SilkPay report listening on %s", server.Addr)
	return server.ListenAndServe()
}
