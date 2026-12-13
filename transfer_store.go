package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
)

func migrateTransfers(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `CREATE TABLE transfer_quotes (
		customer_id TEXT NOT NULL,
		reference TEXT NOT NULL,
		source_id TEXT NOT NULL,
		source_name TEXT NOT NULL,
		destination_id TEXT NOT NULL,
		destination_name TEXT NOT NULL,
		amount_fils INTEGER NOT NULL CHECK(amount_fils BETWEEN 1 AND 9007199254740991),
		expires_at INTEGER NOT NULL,
		posted_at INTEGER,
		CHECK(source_id <> destination_id),
		PRIMARY KEY (customer_id, reference),
		FOREIGN KEY (customer_id, source_id) REFERENCES accounts(customer_id, id),
		FOREIGN KEY (customer_id, destination_id) REFERENCES accounts(customer_id, id)
	) STRICT;
	CREATE INDEX transfer_quotes_expiry ON transfer_quotes(expires_at) WHERE posted_at IS NULL;
	PRAGMA user_version = 3;`)
	return err
}

const selectTransfer = `SELECT customer_id, destination_customer_id, reference, source_id, source_name, destination_id, destination_name,
	amount_fils, expires_at, posted_at FROM transfer_quotes`

type storedTransfer struct {
	transferRecord
	owner       string
	targetOwner string
	expires     int64
	posted      sql.NullInt64
}

func scanTransfer(row rowScanner) (storedTransfer, error) {
	var v storedTransfer
	if err := row.Scan(&v.owner, &v.targetOwner, &v.Reference, &v.SourceID, &v.SourceName, &v.TargetID, &v.TargetName, &v.AmountFils, &v.expires, &v.posted); err != nil {
		return v, err
	}
	v.Currency, v.DebitFils = "AED", v.AmountFils
	v.ExpiresAt = dubaiTimestamp(v.expires)
	if v.posted.Valid {
		v.PostedAt = dubaiTimestamp(v.posted.Int64)
		v.Direction = "internal"
		if v.owner != v.targetOwner {
			v.Direction = "debit"
		}
	}
	return v, nil
}

func (a *customerAPI) postTransfer(ctx context.Context, owner, ref string) (transferRecord, error) {
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return transferRecord{}, err
	}
	defer tx.Rollback()
	v, err := scanTransfer(tx.QueryRowContext(ctx, selectTransfer+` WHERE customer_id = ? AND reference = ?`, owner, ref))
	if err != nil {
		return transferRecord{}, err
	}
	// Replay the original receipt even after expiry; the stand serializes transactions on one connection.
	if v.posted.Valid {
		return v.payerReceipt(), nil
	}
	now := a.now().Unix()
	if now >= v.expires {
		return transferRecord{}, errTransferExpired
	}
	if err := approvedTransferTarget(ctx, tx, owner, v.targetOwner, v.TargetID); err != nil {
		return transferRecord{}, err
	}
	debit, err := tx.ExecContext(ctx, `UPDATE accounts SET balance_fils = balance_fils - ?
		WHERE customer_id = ? AND id = ? AND balance_fils >= ?`, v.AmountFils, owner, v.SourceID, v.AmountFils)
	if err = requireOne(debit, err, errTransferFunds); err != nil {
		return transferRecord{}, err
	}
	credit, err := tx.ExecContext(ctx, `UPDATE accounts SET balance_fils = balance_fils + ?
		WHERE customer_id = ? AND id = ? AND balance_fils <= ?`, v.AmountFils, v.targetOwner, v.TargetID, maxTransferFils-v.AmountFils)
	if err = requireOne(credit, err, errTransferLimit); err != nil {
		return transferRecord{}, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO activity (customer_id, reference, kind, amount_fils, occurred_at)
		VALUES (?, ?, 'transfer', ?, ?)`, owner, ref, v.AmountFils, now); err != nil {
		return transferRecord{}, err
	}
	if owner != v.targetOwner {
		if _, err = tx.ExecContext(ctx, `INSERT INTO activity (customer_id, reference, kind, amount_fils, occurred_at)
			VALUES (?, ?, 'transfer', ?, ?)`, v.targetOwner, ref, v.AmountFils, now); err != nil {
			return transferRecord{}, err
		}
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO account_activity (customer_id, account_id, reference, direction)
		VALUES (?, ?, ?, 'debit'), (?, ?, ?, 'credit')`, owner, v.SourceID, ref, v.targetOwner, v.TargetID, ref); err != nil {
		return transferRecord{}, err
	}
	posted, err := tx.ExecContext(ctx, `UPDATE transfer_quotes SET posted_at = ?
		WHERE customer_id = ? AND reference = ? AND posted_at IS NULL`, now, owner, ref)
	if err = requireOne(posted, err, sql.ErrNoRows); err != nil {
		return transferRecord{}, err
	}
	if err = tx.Commit(); err != nil {
		return transferRecord{}, err
	}
	v.PostedAt = dubaiTimestamp(now)
	v.Direction = "internal"
	if v.owner != v.targetOwner {
		v.Direction = "debit"
	}
	return v.payerReceipt(), nil
}

func (v storedTransfer) payerReceipt() transferRecord {
	if v.owner != v.targetOwner {
		v.TargetID = ""
	}
	return v.transferRecord
}

func requireOne(result sql.Result, err error, otherwise error) error {
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return otherwise
	}
	return nil
}

func readDemoJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		apiError(w, http.StatusUnsupportedMediaType, "Send JSON request details.")
		return false
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	dec.DisallowUnknownFields()
	if dec.Decode(target) != nil || !errors.Is(dec.Decode(new(any)), io.EOF) {
		apiError(w, http.StatusBadRequest, "Invalid request body.")
		return false
	}
	return true
}
