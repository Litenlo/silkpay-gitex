package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"embed"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

//go:embed report/guest.js report/player.js report/gryphon.svg report/pointer.css
//go:embed index.html style.css brass_limestone.css silkpay_components.css silkpay_icons.js translations.js localization.js ui.js views.js account_nickname_views.js transfer_views.js equipment_views.js equipment_plan_views.js recipient_views.js insight_views.js monthly_insight_views.js agreement_print.js agreement_views.js servicing_views.js financing_payments.js early_settlement_views.js notification_views.js assets/work-laptop-kit.png
//go:embed assets/welcome-mobile-480.jpg assets/welcome-mobile-768.jpg assets/welcome-desktop-720.jpg assets/welcome-desktop-1440.jpg assets/catalogue-mobile-480.jpg assets/catalogue-mobile-768.jpg assets/catalogue-desktop-720.jpg assets/catalogue-desktop-1440.jpg
var webFiles embed.FS

const centerFrameOrigin = "http://127.0.0.1:4203"

type config struct {
	port, dbPath, sha string
}

func loadConfig() (config, error) {
	cfg := config{port: os.Getenv("PORT"), dbPath: os.Getenv("SILKPAY_DB"), sha: os.Getenv("SILKPAY_SHA")}
	if cfg.port == "" {
		cfg.port = "8080"
	}
	port, err := strconv.Atoi(cfg.port)
	if err != nil || port < 1 || port > 65535 {
		return config{}, fmt.Errorf("PORT must be an integer from 1 to 65535")
	}
	if cfg.dbPath == "" {
		cfg.dbPath = "silkpay.sqlite"
	}
	if cfg.sha == "" {
		cfg.sha = "development"
	}
	return cfg, nil
}

func main() {
	if len(os.Args) == 1 {
		if err := runShowcase(); err != nil {
			log.Fatal(err)
		}
		return
	}
	if os.Args[1] != "stand" {
		if err := runSettlementCommand(os.Args[1:], os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp4", net.JoinHostPort("127.0.0.1", cfg.port))
	if err != nil {
		return fmt.Errorf("start loopback listener: %w", err)
	}
	defer listener.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	db, err := openDemoDB(ctx, cfg.dbPath, os.Getenv("SILKPAY_DEMO_PASSWORD"))
	cancel()
	if err != nil {
		return err
	}
	defer db.Close()
	server := &http.Server{
		Handler: newHandler(db, cfg.sha), ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second,
	}
	log.Printf("SilkPay Personal synthetic demo listening at http://%s", listener.Addr())
	return server.Serve(listener)
}

func randBytes(size int) []byte {
	b := make([]byte, size)
	rand.Read(b)
	return b
}

func frameAncestors(value string) string {
	// Never interpolate an arbitrary environment value into a CSP directive.
	if value == centerFrameOrigin {
		return centerFrameOrigin
	}
	return "'none'"
}

func newHandler(db *sql.DB, sha string) http.Handler {
	mux := http.NewServeMux()
	files := http.FileServerFS(webFiles)
	for _, route := range []string{"/{$}", "/report/guest.js", "/report/player.js", "/report/gryphon.svg", "/report/pointer.css", "/style.css", "/brass_limestone.css", "/silkpay_components.css", "/silkpay_icons.js", "/translations.js", "/localization.js", "/ui.js", "/views.js", "/account_nickname_views.js", "/transfer_views.js", "/equipment_views.js", "/equipment_plan_views.js", "/recipient_views.js", "/insight_views.js", "/monthly_insight_views.js", "/agreement_print.js", "/agreement_views.js", "/servicing_views.js", "/financing_payments.js", "/early_settlement_views.js", "/notification_views.js", "/assets/work-laptop-kit.png",
		"/assets/welcome-mobile-480.jpg",
		"/assets/welcome-mobile-768.jpg",
		"/assets/welcome-desktop-720.jpg",
		"/assets/welcome-desktop-1440.jpg",
		"/assets/catalogue-mobile-480.jpg",
		"/assets/catalogue-mobile-768.jpg",
		"/assets/catalogue-desktop-720.jpg",
		"/assets/catalogue-desktop-1440.jpg",
	} {
		mux.Handle("GET "+route, files)
	}
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := db.PingContext(ctx); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable", "sha": sha})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "sha": sha})
	})
	registerBankAPI(mux, db)
	ancestors := frameAncestors(os.Getenv("SILKPAY_FRAME_ANCESTOR"))
	csp := "default-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors " + ancestors + "; form-action 'self'"
	protected := http.NewCrossOriginProtection().Handler(mux)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", csp)
		// Reject DNS rebinding against the loopback stand.
		host := r.Host
		if name, _, err := net.SplitHostPort(host); err == nil {
			host = name
		}
		if host != "127.0.0.1" && !strings.EqualFold(host, "localhost") {
			http.Error(w, "Loopback host required", http.StatusForbidden)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Cache-Control", "no-store")
		}
		protected.ServeHTTP(w, r)
	})
}

func registerBankAPI(mux *http.ServeMux, db *sql.DB) {
	api := newCustomerAPI(db)
	api.register(mux)
	api.registerMonthlyInsights(mux)
	api.registerTransfers(mux)
	api.registerEquipment(mux)
	api.registerOffers(mux)
	api.registerServicing(mux)
	api.registerRecipients(mux)
	api.registerNotifications(mux)
}
