package main

import (
	"errors"
	"net/http"
	"net/url"
	"time"
)

type monthlyInsights struct {
	Month                 string `json:"month"`
	Currency              string `json:"currency"`
	TimeZone              string `json:"timeZone"`
	FromDate              string `json:"fromDate"`
	ThroughDate           string `json:"throughDate"`
	IncomeFils            int64  `json:"incomeFils"`
	OutgoingsFils         int64  `json:"outgoingsFils"`
	NetFils               int64  `json:"netFils"`
	IncludedMovementCount int64  `json:"includedMovementCount"`
}

func (a *customerAPI) registerMonthlyInsights(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/insights/months", a.withCustomer(func(w http.ResponseWriter, _ *http.Request, _ customer) {
		writeJSON(w, http.StatusOK, map[string]string{"currentMonth": a.now().In(dubaiTime).Format(monthLayout)})
	}))
	mux.HandleFunc("GET /api/insights/monthly", a.withCustomer(a.getCustomerMonthlyInsights))
}

func (a *customerAPI) getCustomerMonthlyInsights(w http.ResponseWriter, r *http.Request, user customer) {
	now := a.now()
	params, queryErr := url.ParseQuery(r.URL.RawQuery)
	start, err := parseInsightsMonth(r.URL.RawQuery, now)
	if queryErr != nil || err != nil || len(params["month"]) != 1 || start.Format(monthLayout) > now.In(dubaiTime).Format(monthLayout) {
		apiError(w, http.StatusBadRequest, "Use one current or past month in YYYY-MM format.")
		return
	}
	end := start.AddDate(0, 1, 0)
	out := monthlyInsights{
		Month: start.Format(monthLayout), Currency: "AED", TimeZone: dubaiTime.String(),
		FromDate: start.Format(time.DateOnly), ThroughDate: end.AddDate(0, 0, -1).Format(time.DateOnly),
	}

	// Transfer quotes in this stand have two owned endpoints by schema. For
	// other posted transfers, matching credit and debit legs of the same
	// owner and reference represent an internal transfer. A counterparty's
	// leg belongs to a different owner, even when it shares the reference.
	// The single aggregate statement reads one committed SQLite snapshot.
	var invalidLegGroups int64
	err = a.db.QueryRowContext(r.Context(), `WITH posted AS (
		SELECT e.amount_fils, COUNT(*) AS legs, MIN(leg.direction) AS first_direction,
			MAX(leg.direction) AS last_direction
		FROM activity e JOIN account_activity leg ON leg.customer_id = e.customer_id AND leg.reference = e.reference
		WHERE e.customer_id = ? AND e.kind = 'transfer' AND e.occurred_at >= ? AND e.occurred_at < ?
		AND NOT EXISTS (SELECT 1 FROM transfer_quotes q
			WHERE q.customer_id = e.customer_id AND q.destination_customer_id = e.customer_id AND q.reference = e.reference AND q.posted_at IS NOT NULL)
		GROUP BY e.reference, e.amount_fils
	)
	SELECT COALESCE(SUM(CASE WHEN legs = 1 AND first_direction = 'credit' THEN amount_fils END), 0),
		COALESCE(SUM(CASE WHEN legs = 1 AND first_direction = 'debit' THEN amount_fils END), 0),
		COUNT(CASE WHEN legs = 1 THEN 1 END),
		COUNT(CASE WHEN legs > 2 OR (legs = 2 AND first_direction = last_direction) THEN 1 END)
	FROM posted`, user.ID, start.Unix(), end.Unix()).Scan(&out.IncomeFils, &out.OutgoingsFils, &out.IncludedMovementCount, &invalidLegGroups)
	if err == nil && (invalidLegGroups != 0 || out.IncomeFils > maxTransferFils || out.OutgoingsFils > maxTransferFils || out.IncludedMovementCount > maxTransferFils) {
		err = errors.New("invalid posting group or monthly total exceeds safe integer range")
	}
	if err != nil {
		storeError(w, "sum customer monthly posted movements", err)
		return
	}
	out.NetFils = out.IncomeFils - out.OutgoingsFils
	writeJSON(w, http.StatusOK, out)
}
