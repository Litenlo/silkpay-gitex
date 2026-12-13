package main

import (
	"embed"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

//go:embed report
var reportFiles embed.FS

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
	registerWebAssets(router, false)
	for _, prefix := range []string{"/bank", "/tour"} {
		router.HandleFunc("GET "+prefix+"/{$}", func(w http.ResponseWriter, r *http.Request) {
			http.ServeFileFS(w, r, webFiles, "index.html")
		})
		router.Handle(prefix+"/api/", http.StripPrefix(prefix, v.handler(scope{path: prefix + "/", secure: publicHost != ""})))
	}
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
			http.Error(w, "Unexpected host", http.StatusForbidden)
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
