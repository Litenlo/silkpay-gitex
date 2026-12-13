package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"unicode"
	"unicode/utf8"
)

func migrateAccountNicknames(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `ALTER TABLE accounts ADD COLUMN nickname TEXT;
		PRAGMA user_version = 9;`)
	return err
}

const nicknameLimit = 32

func normalizeNickname(value string) (string, error) {
	for _, c := range value {
		if unicode.IsControl(c) || unicode.Is(unicode.Bidi_Control, c) || c == '\u2028' || c == '\u2029' {
			return "", validationError("Use a single line without control characters.")
		}
	}
	value = strings.TrimSpace(value)
	if value == "" {
		return "", validationError("Enter a nickname before saving.")
	}
	if utf8.RuneCountInString(value) > nicknameLimit {
		return "", validationError("Use 32 characters or fewer.")
	}
	return value, nil
}

type accountNickname struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Nickname *string `json:"nickname"`
}

func (a *customerAPI) setAccountNickname(w http.ResponseWriter, r *http.Request, user customer) {
	var body json.RawMessage
	if !readDemoJSON(w, r, &body) {
		return
	}
	// Require exactly one occurrence of the exact key; map decoding silently accepts duplicates.
	dec := json.NewDecoder(strings.NewReader(string(body)))
	start, _ := dec.Token()
	key, _ := dec.Token()
	var nickname *string
	if start != json.Delim('{') || key != "nickname" || dec.Decode(&nickname) != nil || dec.More() {
		apiError(w, http.StatusBadRequest, "Send exactly one nickname field.")
		return
	}
	if nickname != nil {
		value, err := normalizeNickname(*nickname)
		if err != nil {
			apiError(w, http.StatusBadRequest, err.Error())
			return
		}
		nickname = &value
	}
	var out accountNickname
	// One statement scopes the mutation and response to the authenticated owner.
	err := a.db.QueryRowContext(r.Context(), `UPDATE accounts SET nickname = ?
		WHERE customer_id = ? AND id = ? RETURNING id, display_name, nickname`, nickname, user.ID,
		r.PathValue("id")).Scan(&out.ID, &out.Name, &out.Nickname)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		apiError(w, http.StatusNotFound, "Account not found.")
	case err != nil:
		storeError(w, "save account nickname", err)
	default:
		writeJSON(w, http.StatusOK, out)
	}
}
