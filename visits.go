package main

import (
	"context"
	"database/sql"
	"encoding/base64"
	"net/http"
	"sync"
	"time"
)

const (
	guestTTL          = 30 * time.Minute
	maxGuests         = 96
	guestCookie       = "silkpay_visit"
	demoSessionCookie = "silkpay_demo_session"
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

// retireLocked removes the visit immediately but lets outstanding requests finish.
func (v *visits) retireLocked(key string, g *guest) {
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
			v.retireLocked(key, g)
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

func (v *visits) acquire(key string) *guest {
	v.mu.Lock()
	defer v.mu.Unlock()
	g := v.guests[key]
	if g == nil {
		return nil
	}
	now := time.Now()
	if g.active == 0 && now.Sub(g.last) >= guestTTL {
		v.retireLocked(key, g)
		return nil
	}
	g.last = now
	g.active++
	return g
}

func (v *visits) reset(w http.ResponseWriter, s scope, key string) {
	v.mu.Lock()
	if g := v.guests[key]; g != nil {
		v.retireLocked(key, g)
	}
	v.mu.Unlock()
	http.SetCookie(w, s.cookie(guestCookie, "", -1))
	http.SetCookie(w, s.cookie(demoSessionCookie, "", -1))
	w.WriteHeader(http.StatusNoContent)
}

// Reserve a slot while SQLite starts, without holding the registry lock during
// password verification. A rejected sign-in never publishes a guest.
func (v *visits) startGuest(w http.ResponseWriter, r *http.Request, s scope) {
	input := readSignIn(w, r)
	if input == nil {
		return
	}

	v.mu.Lock()
	if len(v.guests)+v.creating >= maxGuests {
		v.mu.Unlock()
		apiError(w, http.StatusServiceUnavailable, "The demo is full. Try again later.")
		return
	}
	v.creating++
	v.mu.Unlock()

	db, err := openDemoDB(r.Context(), ":memory:", "demo-only")
	if err != nil {
		v.finishCreation("", nil)
		storeError(w, "start demo", err)
		return
	}
	api := newCustomerAPI(db)
	user := api.startSession(w, r, input)
	if user == nil {
		db.Close()
		v.finishCreation("", nil)
		return
	}

	mux := http.NewServeMux()
	api.registerBankAPI(mux)
	id := base64.RawURLEncoding.EncodeToString(randBytes(32))
	v.finishCreation(s.path+id, &guest{db: db, api: mux, last: time.Now()})
	http.SetCookie(w, s.cookie(guestCookie, id, int(guestTTL.Seconds())))
	writeJSON(w, http.StatusOK, user)
}

func (v *visits) finishCreation(key string, g *guest) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.creating--
	if g != nil {
		v.guests[key] = g
	}
}

// Manual and narrated visits use separate ledgers even in the same browser.
func (v *visits) handler(s scope) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		var id string
		if cookie, err := r.Cookie(guestCookie); err == nil {
			id = cookie.Value
		}
		key := s.path + id
		if r.Method == http.MethodPost && r.URL.Path == "/api/reset" {
			v.reset(w, s, key)
			return
		}
		login := r.Method == http.MethodPost && r.URL.Path == "/api/sign-in"
		if login {
			select {
			case v.signIns <- struct{}{}:
				defer func() { <-v.signIns }()
			default:
				apiError(w, http.StatusTooManyRequests, "Sign-in is busy. Please retry.")
				return
			}
		}
		r = r.WithContext(context.WithValue(r.Context(), scopeKey{}, s))
		g := v.acquire(key)
		if g == nil {
			if login {
				v.startGuest(w, r, s)
			} else {
				apiError(w, http.StatusUnauthorized, "Sign in to continue.")
			}
			return
		}
		defer v.release(g)
		http.SetCookie(w, s.cookie(guestCookie, id, int(guestTTL.Seconds())))
		g.api.ServeHTTP(w, r)
	}
}
