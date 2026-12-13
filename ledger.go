package main

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type accountDetail struct {
	account
	Activity []activityItem `json:"activity"`
}

func (a *customerAPI) getAccount(w http.ResponseWriter, r *http.Request, user customer) {
	ctx, id := r.Context(), r.PathValue("id")
	v, err := scanAccount(a.db.QueryRowContext(ctx, `SELECT id, display_name, currency, balance_fils, nickname
		FROM accounts WHERE customer_id = ? AND id = ?`, user.ID, id))
	if errors.Is(err, sql.ErrNoRows) {
		apiError(w, http.StatusNotFound, "Account not found.")
		return
	}
	if err != nil {
		storeError(w, "read account", err)
		return
	}
	filter, err := parseStatementFilter(r.URL.RawQuery)
	if err != nil {
		apiError(w, http.StatusBadRequest, err.Error())
		return
	}

	// An account's statement is its posted transfer legs. Opening balances
	// and murabaha sale prices are not deposit movements.
	query := `SELECT e.reference, e.kind, e.amount_fils, e.occurred_at, leg.direction, ''
		FROM account_activity leg JOIN activity e ON e.customer_id = leg.customer_id AND e.reference = leg.reference
		WHERE leg.customer_id = ? AND leg.account_id = ? AND e.kind = 'transfer'`
	args := []any{user.ID, id}
	if !filter.from.IsZero() {
		query += ` AND e.occurred_at >= ?`
		args = append(args, filter.from.Unix())
	}
	if !filter.through.IsZero() {
		// The end date is inclusive in Dubai, so exclude the next midnight.
		query += ` AND e.occurred_at < ?`
		args = append(args, filter.through.AddDate(0, 0, 1).Unix())
	}
	if filter.direction != "" {
		query += ` AND leg.direction = ?`
		args = append(args, filter.direction)
	}
	items, err := a.readActivity(ctx, query+` ORDER BY e.occurred_at DESC, e.reference DESC`, args...)
	if err != nil {
		storeError(w, "read account statement", err)
		return
	}
	writeJSON(w, http.StatusOK, accountDetail{account: v, Activity: items})
}

type statementFilter struct {
	from, through time.Time
	direction     string
}

func parseStatementFilter(rawQuery string) (statementFilter, error) {
	var f statementFilter
	values, err := url.ParseQuery(rawQuery)
	if err != nil {
		return f, validationError("Invalid statement filters.")
	}
	for _, key := range []string{"from", "to", "direction"} {
		if len(values[key]) > 1 {
			return f, validationError(fmt.Sprintf("Use only one %s filter.", key))
		}
	}
	for _, date := range []struct {
		key string
		out *time.Time
	}{{"from", &f.from}, {"to", &f.through}} {
		if value := values.Get(date.key); value != "" {
			parsed, err := time.ParseInLocation(time.DateOnly, value, dubaiTime)
			if err != nil || parsed.Year() == 0 || parsed.Format(time.DateOnly) != value {
				return f, validationError(fmt.Sprintf("Use YYYY-MM-DD for the %s date.", date.key))
			}
			*date.out = parsed
		}
	}
	if !f.from.IsZero() && !f.through.IsZero() && f.from.After(f.through) {
		return f, validationError("The start date must be on or before the end date.")
	}
	f.direction = values.Get("direction")
	if f.direction != "" && f.direction != "debit" && f.direction != "credit" {
		return f, validationError("Direction must be debit or credit.")
	}
	return f, nil
}
