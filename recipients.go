package main

import (
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

type savedRecipient struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Reference string `json:"reference"`
}

var demoRecipientReference = regexp.MustCompile(`^DEMO-[A-Z0-9]{1,24}$`)

func migrateRecipients(ctx context.Context, tx *sql.Tx) error {
	// Recipient records are directory metadata, not payment destinations or ledger events.
	_, err := tx.ExecContext(ctx, `CREATE TABLE saved_recipients (
		customer_id TEXT NOT NULL REFERENCES customers(id) ON DELETE CASCADE,
		id TEXT NOT NULL CHECK(length(id) = 32),
		name TEXT NOT NULL CHECK(length(name) BETWEEN 1 AND 80),
		reference TEXT NOT NULL CHECK(length(reference) BETWEEN 6 AND 29),
		archived_at INTEGER,
		PRIMARY KEY (customer_id, id)
	) STRICT;
	CREATE INDEX saved_recipients_active ON saved_recipients(customer_id, name COLLATE NOCASE, id)
		WHERE archived_at IS NULL;
	PRAGMA user_version = 5;`)
	return err
}

func (a *customerAPI) registerRecipients(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/recipients", a.withCustomer(a.listRecipients))
	mux.HandleFunc("POST /api/recipients", a.withCustomer(a.addRecipient))
	mux.HandleFunc("PATCH /api/recipients/{id}", a.withCustomer(a.renameRecipient))
	mux.HandleFunc("DELETE /api/recipients/{id}", a.withCustomer(a.archiveRecipient))
}

func (a *customerAPI) listRecipients(w http.ResponseWriter, r *http.Request, user customer) {
	rows, err := a.db.QueryContext(r.Context(), `SELECT id, name, reference FROM saved_recipients
		WHERE customer_id = ? AND archived_at IS NULL ORDER BY name COLLATE NOCASE, id`, user.ID)
	if err != nil {
		storeError(w, "list recipients", err)
		return
	}
	defer rows.Close()
	entries := []savedRecipient{}
	for rows.Next() {
		var entry savedRecipient
		if err := rows.Scan(&entry.ID, &entry.Name, &entry.Reference); err != nil {
			storeError(w, "read recipient", err)
			return
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		storeError(w, "read recipients", err)
		return
	}
	writeJSON(w, http.StatusOK, entries)
}

func recipientName(w http.ResponseWriter, input string) (string, bool) {
	name := strings.TrimSpace(input)
	if name == "" || utf8.RuneCountInString(name) > 80 || strings.ContainsFunc(name, func(r rune) bool {
		return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || (unicode.IsSpace(r) && r != ' ') || r == unicode.ReplacementChar
	}) {
		apiFieldError(w, http.StatusBadRequest, "Enter a name of 1–80 characters without line breaks or hidden formatting.", "invalid_recipient_name")
		return "", false
	}
	return name, true
}

func (a *customerAPI) addRecipient(w http.ResponseWriter, r *http.Request, user customer) {
	var input struct {
		Name      string `json:"name"`
		Reference string `json:"reference"`
	}
	if !readDemoJSON(w, r, &input) {
		return
	}
	name, ok := recipientName(w, input.Name)
	if !ok {
		return
	}
	ref := strings.ToUpper(strings.TrimSpace(input.Reference))
	if !demoRecipientReference.MatchString(ref) {
		apiFieldError(w, http.StatusBadRequest, "Use DEMO- followed by 1–24 letters or digits, for example DEMO-1042.", "invalid_recipient_reference")
		return
	}
	entry := savedRecipient{ID: hex.EncodeToString(randBytes(16)), Name: name, Reference: ref}
	_, err := a.db.ExecContext(r.Context(), `INSERT INTO saved_recipients (customer_id, id, name, reference)
		VALUES (?, ?, ?, ?)`, user.ID, entry.ID, entry.Name, entry.Reference)
	if err != nil {
		storeError(w, "add recipient", err)
		return
	}
	writeJSON(w, http.StatusCreated, entry)
}

func (a *customerAPI) renameRecipient(w http.ResponseWriter, r *http.Request, user customer) {
	var input struct {
		Name string `json:"name"`
	}
	if !readDemoJSON(w, r, &input) {
		return
	}
	name, ok := recipientName(w, input.Name)
	if !ok {
		return
	}
	var entry savedRecipient
	err := a.db.QueryRowContext(r.Context(), `UPDATE saved_recipients SET name = ?
		WHERE customer_id = ? AND id = ? AND archived_at IS NULL RETURNING id, name, reference`,
		name, user.ID, r.PathValue("id")).Scan(&entry.ID, &entry.Name, &entry.Reference)
	if writeRecipientError(w, "rename recipient", err) {
		return
	}
	writeJSON(w, http.StatusOK, entry)
}

func (a *customerAPI) archiveRecipient(w http.ResponseWriter, r *http.Request, user customer) {
	result, err := a.db.ExecContext(r.Context(), `UPDATE saved_recipients SET archived_at = ?
		WHERE customer_id = ? AND id = ? AND archived_at IS NULL`, a.now().Unix(), user.ID, r.PathValue("id"))
	if writeRecipientError(w, "archive recipient", requireOne(result, err, sql.ErrNoRows)) {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeRecipientError(w http.ResponseWriter, operation string, err error) bool {
	if errors.Is(err, sql.ErrNoRows) {
		apiError(w, http.StatusNotFound, "Saved recipient not found.")
	} else if err != nil {
		storeError(w, operation, err)
	}
	return err != nil
}
