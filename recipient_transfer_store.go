package main

import (
	"context"
	"database/sql"
	"net/http"
)

func migrateRecipientTransfers(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `CREATE TABLE transfer_destinations (
		customer_id TEXT NOT NULL REFERENCES customers(id),
		id TEXT NOT NULL,
		target_customer_id TEXT NOT NULL,
		target_account_id TEXT NOT NULL,
		CHECK(customer_id <> target_customer_id),
		PRIMARY KEY (customer_id, id),
		FOREIGN KEY (target_customer_id, target_account_id) REFERENCES accounts(customer_id, id)
	) STRICT;
	INSERT INTO transfer_destinations
		SELECT 'SP-A', 'DEMO-OMAR', customer_id, id FROM accounts
		WHERE customer_id = 'SP-B' AND id = 'SP-B-CUR'
		AND EXISTS (SELECT 1 FROM customers WHERE id = 'SP-A');
	CREATE TABLE transfer_quotes_v8 (
		customer_id TEXT NOT NULL,
		reference TEXT NOT NULL UNIQUE,
		source_id TEXT NOT NULL,
		source_name TEXT NOT NULL,
		destination_customer_id TEXT NOT NULL,
		destination_id TEXT NOT NULL,
		destination_name TEXT NOT NULL,
		amount_fils INTEGER NOT NULL CHECK(amount_fils BETWEEN 1 AND 9007199254740991),
		expires_at INTEGER NOT NULL,
		posted_at INTEGER,
		CHECK(customer_id <> destination_customer_id OR source_id <> destination_id),
		PRIMARY KEY (customer_id, reference),
		FOREIGN KEY (customer_id, source_id) REFERENCES accounts(customer_id, id),
		FOREIGN KEY (destination_customer_id, destination_id) REFERENCES accounts(customer_id, id)
	) STRICT;
	INSERT INTO transfer_quotes_v8 SELECT customer_id, reference, source_id, source_name,
		customer_id, destination_id, destination_name, amount_fils, expires_at, posted_at FROM transfer_quotes;
	DROP TABLE transfer_quotes;
	ALTER TABLE transfer_quotes_v8 RENAME TO transfer_quotes;
	CREATE INDEX transfer_quotes_expiry ON transfer_quotes(expires_at) WHERE posted_at IS NULL;
	PRAGMA user_version = 8;`)
	return err
}

func (a *customerAPI) transferDestinations(w http.ResponseWriter, r *http.Request, user customer) {
	rows, err := a.db.QueryContext(r.Context(), `SELECT d.id, c.display_name FROM transfer_destinations d
		JOIN customers c ON c.id = d.target_customer_id WHERE d.customer_id = ? ORDER BY c.display_name, d.id`, user.ID)
	if err != nil {
		storeError(w, "list transfer destinations", err)
		return
	}
	defer rows.Close()
	type destination struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	out := []destination{}
	for rows.Next() {
		var entry destination
		if err := rows.Scan(&entry.ID, &entry.Name); err != nil {
			storeError(w, "read transfer destination", err)
			return
		}
		out = append(out, entry)
	}
	if err := rows.Err(); err != nil {
		storeError(w, "read transfer destinations", err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// Re-check the approved destination at confirmation before touching either balance.
func approvedTransferTarget(ctx context.Context, tx *sql.Tx, owner, targetOwner, targetID string) error {
	if owner == targetOwner {
		return nil
	}
	var approved int
	return tx.QueryRowContext(ctx, `SELECT 1 FROM transfer_destinations
		WHERE customer_id = ? AND target_customer_id = ? AND target_account_id = ? LIMIT 1`, owner, targetOwner, targetID).Scan(&approved)
}
