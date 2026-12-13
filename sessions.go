package main

import (
	"crypto/pbkdf2"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"strings"
	"time"
)

const (
	sessionCookie = "silkpay_session"
	sessionTTL    = 8 * time.Hour
	tokenSize     = 32
)

type customerAPI struct {
	db             *sql.DB
	now            func() time.Time
	passwordChecks chan struct{}
	dummySalt      []byte
}

type customer struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func newCustomerAPI(db *sql.DB) *customerAPI {
	return &customerAPI{db: db, now: time.Now, passwordChecks: make(chan struct{}, 2), dummySalt: randBytes(16)}
}

func (a *customerAPI) register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/sign-in", a.signIn)
	mux.HandleFunc("POST /api/sign-out", a.signOut)
	mux.HandleFunc("GET /api/session", a.withCustomer(func(w http.ResponseWriter, _ *http.Request, user customer) {
		writeJSON(w, http.StatusOK, user)
	}))
	mux.HandleFunc("GET /api/accounts", a.withCustomer(a.listAccounts))
	mux.HandleFunc("GET /api/accounts/{id}", a.withCustomer(a.getAccount))
	mux.HandleFunc("PATCH /api/accounts/{id}/nickname", a.withCustomer(a.setAccountNickname))
	mux.HandleFunc("GET /api/accounts/{id}/insights", a.withCustomer(a.getMonthlyInsights))
	mux.HandleFunc("GET /api/activity", a.withCustomer(a.listActivity))
	mux.HandleFunc("GET /api/activity/{reference}", a.withCustomer(a.getActivity))
}

func writeJSON(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(body)
}

func apiError(w http.ResponseWriter, code int, message string) {
	writeJSON(w, code, map[string]string{"error": message})
}

// apiFieldError keeps legacy clients compatible and lets the UI select recovery by code.
func apiFieldError(w http.ResponseWriter, status int, message, code string) {
	writeJSON(w, status, map[string]string{"error": message, "code": code})
}

func storeError(w http.ResponseWriter, operation string, err error) {
	log.Printf("%s: %v", operation, err)
	apiError(w, http.StatusInternalServerError, "The local service could not complete the request.")
}

func (a *customerAPI) signIn(w http.ResponseWriter, r *http.Request) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		apiError(w, http.StatusUnsupportedMediaType, "Send JSON credentials.")
		return
	}
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	dec.DisallowUnknownFields()
	if dec.Decode(&input) != nil || !errors.Is(dec.Decode(new(any)), io.EOF) {
		apiError(w, http.StatusBadRequest, "Invalid sign-in request.")
		return
	}
	email := strings.TrimSpace(input.Email)
	if email == "" || len(email) > 254 || input.Password == "" || len(input.Password) > 1024 {
		apiError(w, http.StatusUnauthorized, "Email or password is incorrect.")
		return
	}
	// Bound concurrent password derivations so an overloaded sign-in path
	// cannot build an unbounded work queue or starve account reads.
	select {
	case a.passwordChecks <- struct{}{}:
		defer func() { <-a.passwordChecks }()
	default:
		w.Header().Set("Retry-After", "1")
		apiError(w, http.StatusTooManyRequests, "Sign-in is busy. Try again shortly.")
		return
	}

	ctx := r.Context()
	var user customer
	var expected, salt []byte
	var iterations int
	err = a.db.QueryRowContext(ctx, `SELECT id, display_name, email, password_hash, password_salt, password_iterations
		FROM customers WHERE email = ?`, email).Scan(&user.ID, &user.Name, &user.Email, &expected, &salt, &iterations)
	missing := errors.Is(err, sql.ErrNoRows)
	if missing {
		// Give unknown addresses the same derivation work and error as a bad password.
		expected, salt, iterations = make([]byte, 32), a.dummySalt, passwordIterations
	} else if err != nil {
		storeError(w, "read customer", err)
		return
	}
	actual, err := pbkdf2.Key(sha256.New, input.Password, salt, iterations, 32)
	if err != nil {
		storeError(w, "derive password hash", err)
		return
	}
	if subtle.ConstantTimeCompare(actual, expected) != 1 || missing {
		apiError(w, http.StatusUnauthorized, "Email or password is incorrect.")
		return
	}

	token := randBytes(tokenSize)
	hash := sha256.Sum256(token)
	now := a.now()
	expires := now.Add(sessionTTL)
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		storeError(w, "begin session", err)
		return
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at <= ? OR token_hash = ?`, now.Unix(), sessionHash(r)); err != nil {
		storeError(w, "clean up sessions", err)
		return
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO sessions (token_hash, customer_id, expires_at) VALUES (?, ?, ?)`, hash[:], user.ID, expires.Unix()); err != nil {
		storeError(w, "create session", err)
		return
	}
	if err = tx.Commit(); err != nil {
		storeError(w, "commit session", err)
		return
	}
	setSessionCookie(w, r, base64.RawURLEncoding.EncodeToString(token), expires, int(sessionTTL/time.Second))
	writeJSON(w, http.StatusOK, user)
}

func sessionHash(r *http.Request) []byte {
	name := sessionCookie
	if _, ok := r.Context().Value(scopeKey{}).(scope); ok {
		name = "silkpay_demo_session"
	}
	cookie, err := r.Cookie(name)
	if err != nil || len(cookie.Value) != base64.RawURLEncoding.EncodedLen(tokenSize) {
		return nil
	}
	token, err := base64.RawURLEncoding.Strict().DecodeString(cookie.Value)
	if err != nil || len(token) != tokenSize {
		return nil
	}
	hash := sha256.Sum256(token)
	return hash[:]
}

func setSessionCookie(w http.ResponseWriter, r *http.Request, value string, expires time.Time, maxAge int) {
	if sc, ok := r.Context().Value(scopeKey{}).(scope); ok {
		http.SetCookie(w, sc.cookie("silkpay_demo_session", value, maxAge))
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: value, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode,
		Secure: r.TLS != nil, Expires: expires.UTC(), MaxAge: maxAge,
	})
}

func (a *customerAPI) signOut(w http.ResponseWriter, r *http.Request) {
	if hash := sessionHash(r); hash != nil {
		if _, err := a.db.ExecContext(r.Context(), `DELETE FROM sessions WHERE token_hash = ?`, hash); err != nil {
			storeError(w, "revoke session", err)
			return
		}
	}
	setSessionCookie(w, r, "", time.Unix(1, 0), -1)
	w.WriteHeader(http.StatusNoContent)
}

func (a *customerAPI) withCustomer(next func(http.ResponseWriter, *http.Request, customer)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		hash := sessionHash(r)
		if hash == nil {
			apiError(w, http.StatusUnauthorized, "Sign in to continue.")
			return
		}
		var user customer
		err := a.db.QueryRowContext(r.Context(), `SELECT c.id, c.display_name, c.email FROM sessions s
			JOIN customers c ON c.id = s.customer_id WHERE s.token_hash = ? AND s.expires_at > ?`, hash, a.now().Unix()).Scan(&user.ID, &user.Name, &user.Email)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			apiError(w, http.StatusUnauthorized, "Sign in to continue.")
		case err != nil:
			storeError(w, "read session", err)
		default:
			next(w, r, user)
		}
	}
}
