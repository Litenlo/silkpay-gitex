package main

import (
	"database/sql"
	"errors"
	"net/http"
	"net/url"
	"time"
)

const monthLayout = "2006-01"

type monthlyAccountInsights struct {
	AccountID    string `json:"accountId"`
	AccountName  string `json:"accountName"`
	Currency     string `json:"currency"`
	Month        string `json:"month"`
	IncomingFils int64  `json:"incomingFils"`
	OutgoingFils int64  `json:"outgoingFils"`
	NetFils      int64  `json:"netFils"`
}

func parseInsightsMonth(query string, now time.Time) (time.Time, error) {
	params, err := url.ParseQuery(query)
	invalid := validationError("Use one month in YYYY-MM format.")
	if err != nil || len(params["month"]) > 1 {
		return time.Time{}, invalid
	}
	if !params.Has("month") {
		local := now.In(dubaiTime)
		return time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, dubaiTime), nil
	}
	value := params.Get("month")
	start, err := time.ParseInLocation(monthLayout, value, dubaiTime)
	if err != nil || start.Year() == 0 || start.Format(monthLayout) != value {
		return time.Time{}, invalid
	}
	return start, nil
}

func (a *customerAPI) getMonthlyInsights(w http.ResponseWriter, r *http.Request, user customer) {
	ctx, id := r.Context(), r.PathValue("id")
	var totals monthlyAccountInsights
	err := a.db.QueryRowContext(ctx, `SELECT id, display_name, currency FROM accounts
		WHERE customer_id = ? AND id = ?`, user.ID, id).Scan(&totals.AccountID, &totals.AccountName, &totals.Currency)
	if errors.Is(err, sql.ErrNoRows) {
		apiError(w, http.StatusNotFound, "Account not found.")
		return
	}
	if err != nil {
		storeError(w, "read insights account", err)
		return
	}
	start, err := parseInsightsMonth(r.URL.RawQuery, a.now())
	if err != nil {
		apiError(w, http.StatusBadRequest, err.Error())
		return
	}
	// Use the same posted transfer legs as the statement. An own-account transfer
	// contributes once on each respective account, never both on one account.
	err = a.db.QueryRowContext(ctx, `SELECT
		COALESCE(SUM(CASE WHEN leg.direction = 'credit' THEN e.amount_fils END), 0),
		COALESCE(SUM(CASE WHEN leg.direction = 'debit' THEN e.amount_fils END), 0)
		FROM activity e JOIN account_activity leg ON e.customer_id = leg.customer_id AND e.reference = leg.reference
		WHERE e.customer_id = ? AND leg.account_id = ? AND e.kind = 'transfer'
		AND e.occurred_at >= ? AND e.occurred_at < ?`, user.ID, id, start.Unix(), start.AddDate(0, 1, 0).Unix()).
		Scan(&totals.IncomingFils, &totals.OutgoingFils)
	if err != nil {
		storeError(w, "sum monthly posted account movements", err)
		return
	}
	totals.Month = start.Format(monthLayout)
	totals.NetFils = totals.IncomingFils - totals.OutgoingFils
	writeJSON(w, http.StatusOK, totals)
}
