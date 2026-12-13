package main

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"net/http"
	"time"
)

type account struct {
	Nickname    *string `json:"nickname"`
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Currency    string  `json:"currency"`
	BalanceFils int64   `json:"balanceFils"`
}

type accountList struct {
	Currency  string    `json:"currency"`
	TotalFils int64     `json:"totalFils"`
	Accounts  []account `json:"accounts"`
}

type activityItem struct {
	Reference          string    `json:"reference"`
	Kind               string    `json:"kind"`
	AmountFils         int64     `json:"amountFils"`
	OccurredAt         time.Time `json:"occurredAt"`
	Direction          string    `json:"direction,omitempty"`
	AgreementReference string    `json:"agreementReference,omitempty"`
}

type rowScanner interface{ Scan(...any) error }

func scanAccount(row rowScanner) (account, error) {
	var v account
	err := row.Scan(&v.ID, &v.Name, &v.Currency, &v.BalanceFils, &v.Nickname)
	return v, err
}

func (a *customerAPI) listAccounts(w http.ResponseWriter, r *http.Request, user customer) {
	rows, err := a.db.QueryContext(r.Context(), `SELECT id, display_name, currency, balance_fils, nickname
		FROM accounts WHERE customer_id = ? ORDER BY id`, user.ID)
	if err != nil {
		storeError(w, "list accounts", err)
		return
	}
	defer rows.Close()
	out := accountList{Currency: "AED", Accounts: []account{}}
	for rows.Next() {
		v, err := scanAccount(rows)
		if err != nil {
			storeError(w, "read account", err)
			return
		}
		if v.BalanceFils > math.MaxInt64-out.TotalFils {
			storeError(w, "sum balances", errors.New("integer total exceeds range"))
			return
		}
		out.TotalFils += v.BalanceFils
		out.Accounts = append(out.Accounts, v)
	}
	if err := rows.Err(); err != nil {
		storeError(w, "list accounts", err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// A customer event appears once even when it has two own-account legs.
const selectCustomerActivity = `SELECT e.reference, e.kind, e.amount_fils, e.occurred_at,
	COALESCE((SELECT CASE WHEN count(*) > 1 THEN 'internal' ELSE min(leg.direction) END
		FROM account_activity leg WHERE leg.customer_id = e.customer_id AND leg.reference = e.reference), ''),
	COALESCE((SELECT m.reference FROM murabaha_agreements m
		WHERE e.kind = 'murabaha' AND m.customer_id = e.customer_id AND m.reference = e.reference), '')
	FROM activity e WHERE e.customer_id = ?`

func (a *customerAPI) listActivity(w http.ResponseWriter, r *http.Request, user customer) {
	items, err := a.readActivity(r.Context(), selectCustomerActivity+` ORDER BY e.occurred_at DESC, e.reference DESC`, user.ID)
	if err != nil {
		storeError(w, "list activity", err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (a *customerAPI) getActivity(w http.ResponseWriter, r *http.Request, user customer) {
	v, err := scanActivity(a.db.QueryRowContext(r.Context(), selectCustomerActivity+` AND e.reference = ?`, user.ID, r.PathValue("reference")))
	if errors.Is(err, sql.ErrNoRows) {
		apiError(w, http.StatusNotFound, "Activity not found.")
		return
	}
	if err != nil {
		storeError(w, "read activity", err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (a *customerAPI) readActivity(ctx context.Context, query string, args ...any) ([]activityItem, error) {
	rows, err := a.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []activityItem{}
	for rows.Next() {
		v, err := scanActivity(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, v)
	}
	return items, rows.Err()
}

// Dubai observes UTC+04:00 year-round for the contemporary demo records.
var dubaiTime = time.FixedZone("Asia/Dubai", 4*60*60)

func scanActivity(row rowScanner) (activityItem, error) {
	var v activityItem
	var occurred int64
	err := row.Scan(&v.Reference, &v.Kind, &v.AmountFils, &occurred, &v.Direction, &v.AgreementReference)
	v.OccurredAt = time.Unix(occurred, 0).In(dubaiTime)
	return v, err
}
