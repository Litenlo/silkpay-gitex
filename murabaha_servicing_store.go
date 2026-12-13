package main

import (
	"context"
	"database/sql"
)

func migrateMurabahaServicing(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `CREATE UNIQUE INDEX IF NOT EXISTS murabaha_agreement_accepted_version
		ON murabaha_agreements(customer_id, reference, offer_version);
	CREATE TABLE IF NOT EXISTS murabaha_servicing_requests (
		customer_id TEXT NOT NULL,
		agreement_reference TEXT NOT NULL,
		offer_version INTEGER NOT NULL,
		submission_key TEXT NOT NULL,
		reference TEXT NOT NULL UNIQUE,
		topic TEXT NOT NULL CHECK(topic IN ('statement','schedule','agreement')),
		submitted_at INTEGER NOT NULL,
		replied_at INTEGER NOT NULL CHECK(replied_at >= submitted_at),
		reply TEXT NOT NULL,
		PRIMARY KEY(customer_id, agreement_reference, submission_key),
		FOREIGN KEY(customer_id, agreement_reference, offer_version)
			REFERENCES murabaha_agreements(customer_id, reference, offer_version)
	) STRICT;
	CREATE INDEX IF NOT EXISTS murabaha_servicing_history
		ON murabaha_servicing_requests(customer_id, agreement_reference, submitted_at DESC, reference DESC);`)
	if err != nil {
		return err
	}
	return tx.Commit()
}

type servicingEvent struct {
	Status string `json:"status"`
	At     string `json:"at"`
}

type servicingRequest struct {
	Reference    string           `json:"reference"`
	OfferVersion int              `json:"offerVersion"`
	Topic        string           `json:"topic"`
	Status       string           `json:"status"`
	Reply        string           `json:"reply"`
	Events       []servicingEvent `json:"events"`
}

const selectServicingRequests = `SELECT reference, offer_version, topic, submitted_at, replied_at, reply
	FROM murabaha_servicing_requests WHERE customer_id = ? AND agreement_reference = ?`

func scanServicingRequest(row rowScanner) (servicingRequest, error) {
	var item servicingRequest
	var submitted, replied int64
	err := row.Scan(&item.Reference, &item.OfferVersion, &item.Topic, &submitted, &replied, &item.Reply)
	if err == nil {
		item.Status = "replied"
		item.Events = []servicingEvent{{"submitted", dubaiTimestamp(submitted)}, {"replied", dubaiTimestamp(replied)}}
	}
	return item, err
}

func listServicingRequests(ctx context.Context, tx *sql.Tx, owner, reference string) ([]servicingRequest, error) {
	rows, err := tx.QueryContext(ctx, selectServicingRequests+` ORDER BY submitted_at DESC, reference DESC`, owner, reference)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []servicingRequest{}
	for rows.Next() {
		item, err := scanServicingRequest(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
