package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
)

func migrateNotifications(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `CREATE TABLE notification_reads (
		customer_id TEXT NOT NULL,
		reference TEXT NOT NULL,
		read_at INTEGER NOT NULL,
		PRIMARY KEY (customer_id, reference),
		FOREIGN KEY (customer_id, reference) REFERENCES activity(customer_id, reference) ON DELETE CASCADE
	) STRICT;
	PRAGMA user_version = 7;`)
	return err
}

// Only customer-level transfer events backed by the existing authorized posted
// receipt are eligible. Account legs are not joined, so they cannot fan out alerts.
const notificationSource = ` FROM activity e JOIN transfer_quotes q
	ON (q.customer_id = e.customer_id OR q.destination_customer_id = e.customer_id) AND q.reference = e.reference
	AND q.posted_at IS NOT NULL AND e.kind = 'transfer'`

type notificationItem struct {
	Reference       string  `json:"reference"`
	Direction       string  `json:"direction"`
	Currency        string  `json:"currency"`
	AmountFils      int64   `json:"amountFils"`
	PostedAt        string  `json:"postedAt"`
	ReadAt          *string `json:"readAt"`
	SourceID        string  `json:"sourceId,omitempty"`
	SourceName      string  `json:"sourceName"`
	DestinationID   string  `json:"destinationId,omitempty"`
	DestinationName string  `json:"destinationName"`
}

type notificationInbox struct {
	Items       []notificationItem `json:"items"`
	UnreadCount int                `json:"unreadCount"`
}

type notificationMarker struct {
	Reference string `json:"reference"`
	ReadAt    string `json:"readAt"`
}

func (a *customerAPI) registerNotifications(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/notifications", a.withCustomer(a.listNotifications))
	mux.HandleFunc("PUT /api/notifications/{reference}/read", a.withCustomer(a.markNotificationRead))
}

func (a *customerAPI) listNotifications(w http.ResponseWriter, r *http.Request, user customer) {
	rows, err := a.db.QueryContext(r.Context(), `SELECT e.reference, q.amount_fils,
		q.posted_at, m.read_at, q.source_name, q.destination_name,
		CASE WHEN q.customer_id = q.destination_customer_id THEN q.source_id ELSE '' END,
		CASE WHEN q.customer_id = q.destination_customer_id THEN q.destination_id ELSE '' END,
		CASE WHEN q.customer_id = q.destination_customer_id THEN 'internal' WHEN e.customer_id = q.customer_id THEN 'debit' ELSE 'credit' END`+notificationSource+`
		LEFT JOIN notification_reads m ON m.customer_id = e.customer_id AND m.reference = e.reference
		WHERE e.customer_id = ? ORDER BY q.posted_at DESC, e.reference DESC`, user.ID)
	if err != nil {
		storeError(w, "list notifications", err)
		return
	}
	defer rows.Close()
	out := notificationInbox{Items: []notificationItem{}}
	for rows.Next() {
		item := notificationItem{Currency: "AED"}
		var posted int64
		var read sql.NullInt64
		if err := rows.Scan(&item.Reference, &item.AmountFils, &posted, &read, &item.SourceName, &item.DestinationName, &item.SourceID, &item.DestinationID, &item.Direction); err != nil {
			storeError(w, "scan notification", err)
			return
		}
		item.PostedAt = dubaiTimestamp(posted)
		if read.Valid {
			stamp := dubaiTimestamp(read.Int64)
			item.ReadAt = &stamp
		} else {
			out.UnreadCount++
		}
		out.Items = append(out.Items, item)
	}
	if err := rows.Err(); err != nil {
		storeError(w, "read notifications", err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *customerAPI) markNotificationRead(w http.ResponseWriter, r *http.Request, user customer) {
	if r.ContentLength != 0 {
		apiError(w, http.StatusBadRequest, "Mark the notification read without a request body.")
		return
	}
	ref := r.PathValue("reference")
	stamp, err := a.saveNotificationRead(r.Context(), user.ID, ref)
	if errors.Is(err, sql.ErrNoRows) {
		apiError(w, http.StatusNotFound, "Notification not found.")
		return
	}
	if err != nil {
		storeError(w, "mark notification read", err)
		return
	}
	writeJSON(w, http.StatusOK, notificationMarker{Reference: ref, ReadAt: dubaiTimestamp(stamp)})
}

func (a *customerAPI) saveNotificationRead(ctx context.Context, owner, ref string) (int64, error) {
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	// Only eligible references can be marked; a replay never replaces the first timestamp.
	_, err = tx.ExecContext(ctx, `INSERT INTO notification_reads (customer_id, reference, read_at)
		SELECT e.customer_id, e.reference, ?`+notificationSource+`
		WHERE e.customer_id = ? AND e.reference = ?
		ON CONFLICT (customer_id, reference) DO NOTHING`, a.now().Unix(), owner, ref)
	if err != nil {
		return 0, err
	}
	var stamp int64
	err = tx.QueryRowContext(ctx, `SELECT m.read_at`+notificationSource+`
		JOIN notification_reads m ON m.customer_id = e.customer_id AND m.reference = e.reference
		WHERE e.customer_id = ? AND e.reference = ?`, owner, ref).Scan(&stamp)
	if err != nil {
		return 0, err
	}
	return stamp, tx.Commit()
}
