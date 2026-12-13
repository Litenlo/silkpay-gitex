package main

import (
	"context"
	"crypto/pbkdf2"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"os"

	_ "modernc.org/sqlite"
)

const (
	passwordIterations = 600_000
	fixtureEmail       = "amina@example.test"
	secondFixtureEmail = "omar@example.test"
)

func openDemoDB(ctx context.Context, path, demoPassword string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open SQLite: %w", err)
	}
	// This local stand serializes writes on one connection.
	db.SetMaxOpenConns(1)
	if _, err := db.ExecContext(ctx, `PRAGMA foreign_keys = ON; PRAGMA busy_timeout = 5000;`); err != nil {
		db.Close()
		return nil, fmt.Errorf("configure SQLite: %w", err)
	}
	if err := initializeDemo(ctx, db, demoPassword); err != nil {
		db.Close()
		return nil, fmt.Errorf("initialize demo database: %w", err)
	}
	if err := migrateMurabahaSettlements(ctx, db); err != nil {
		db.Close()
		return nil, fmt.Errorf("initialize settlement schema: %w", err)
	}
	if err := migrateMurabahaServicing(ctx, db); err != nil {
		db.Close()
		return nil, fmt.Errorf("initialize servicing schema: %w", err)
	}
	return db, nil
}

func initializeDemo(ctx context.Context, db *sql.DB, demoPassword string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var version int
	if err := tx.QueryRowContext(ctx, `PRAGMA user_version`).Scan(&version); err != nil {
		return err
	}
	switch version {
	case 10:
		return nil // Never reset demo balances, credentials or activity on restart.
	case 0:
		if err := initializeBootstrap(ctx, tx, demoPassword); err != nil {
			return err
		}
		fallthrough
	case 1:
		if err := migrateDashboard(ctx, tx, os.Getenv("SILKPAY_SECOND_DEMO_PASSWORD")); err != nil {
			return err
		}
		fallthrough
	case 2:
		if err := migrateTransfers(ctx, tx); err != nil {
			return err
		}
		fallthrough
	case 3:
		if err := migrateEquipmentDrafts(ctx, tx); err != nil {
			return err
		}
		fallthrough
	case 4:
		if err := migrateRecipients(ctx, tx); err != nil {
			return err
		}
		fallthrough
	case 5:
		if err := migrateMurabahaOffers(ctx, tx); err != nil {
			return err
		}
		fallthrough
	case 6:
		if err := migrateNotifications(ctx, tx); err != nil {
			return err
		}
		fallthrough
	case 7:
		if err := migrateRecipientTransfers(ctx, tx); err != nil {
			return err
		}
		fallthrough
	case 8:
		if err := migrateAccountNicknames(ctx, tx); err != nil {
			return err
		}
		fallthrough
	case 9:
		if err := migrateEquipmentPlans(ctx, tx); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported SQLite schema version %d", version)
	}
	return tx.Commit()
}

func seedCustomer(ctx context.Context, tx *sql.Tx, id, email, name, password string) error {
	if password == "" {
		// An unset credential is not an invitation to use a shared default.
		password = hex.EncodeToString(randBytes(32))
	}
	salt := randBytes(16)
	hash, err := pbkdf2.Key(sha256.New, password, salt, passwordIterations, 32)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO customers
		(id, email, display_name, password_salt, password_hash, password_iterations)
		VALUES (?, ?, ?, ?, ?, ?)`, id, email, name, salt, hash, passwordIterations)
	return err
}

func initializeBootstrap(ctx context.Context, tx *sql.Tx, password string) error {
	const schema = `
	CREATE TABLE customers (
		id TEXT PRIMARY KEY NOT NULL,
		email TEXT NOT NULL COLLATE NOCASE UNIQUE,
		display_name TEXT NOT NULL,
		password_salt BLOB NOT NULL CHECK(length(password_salt) = 16),
		password_hash BLOB NOT NULL CHECK(length(password_hash) = 32),
		password_iterations INTEGER NOT NULL CHECK(password_iterations > 0)
	) STRICT;
	CREATE TABLE accounts (
		id TEXT PRIMARY KEY NOT NULL,
		customer_id TEXT NOT NULL REFERENCES customers(id),
		display_name TEXT NOT NULL,
		currency TEXT NOT NULL CHECK(currency = 'AED'),
		balance_fils INTEGER NOT NULL CHECK(balance_fils >= 0)
	) STRICT;
	CREATE INDEX accounts_customer_id ON accounts(customer_id);
	CREATE TABLE equipment (
		id TEXT PRIMARY KEY NOT NULL,
		display_name TEXT NOT NULL,
		image_path TEXT NOT NULL,
		bank_owned INTEGER NOT NULL CHECK(bank_owned IN (0, 1)),
		cost_fils INTEGER NOT NULL CHECK(cost_fils > 0),
		profit_fils INTEGER NOT NULL CHECK(profit_fils >= 0),
		installment_count INTEGER NOT NULL CHECK(installment_count > 0)
	) STRICT;`
	if _, err := tx.ExecContext(ctx, schema); err != nil {
		return err
	}
	if err := seedCustomer(ctx, tx, "SP-A", fixtureEmail, "Amina Noor", password); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO accounts (id, customer_id, display_name, currency, balance_fils) VALUES
		('SP-A-CUR', 'SP-A', 'Everyday Current', 'AED', 750000),
		('SP-A-SAV', 'SP-A', 'Savings', 'AED', 200000);
		INSERT INTO equipment (id, display_name, image_path, bank_owned, cost_fils, profit_fils, installment_count)
		VALUES ('SP-E-LAPTOP', 'Work Laptop Kit', '/assets/work-laptop-kit.png', 1, 400000, 40000, 4);
		PRAGMA user_version = 1;`)
	return err
}

func migrateDashboard(ctx context.Context, tx *sql.Tx, password string) error {
	// Store one activity per customer and reference. Account legs may point to
	// that event only when both rows belong to the same customer.
	const schema = `
	CREATE TABLE sessions (
		token_hash BLOB PRIMARY KEY NOT NULL CHECK(length(token_hash) = 32),
		customer_id TEXT NOT NULL REFERENCES customers(id) ON DELETE CASCADE,
		expires_at INTEGER NOT NULL
	) STRICT;
	CREATE INDEX sessions_expiry ON sessions(expires_at);
	CREATE UNIQUE INDEX accounts_owner_account ON accounts(customer_id, id);
	CREATE TABLE activity (
		customer_id TEXT NOT NULL REFERENCES customers(id),
		reference TEXT NOT NULL,
		kind TEXT NOT NULL CHECK(kind IN ('transfer', 'murabaha')),
		amount_fils INTEGER NOT NULL CHECK(amount_fils > 0),
		occurred_at INTEGER NOT NULL,
		PRIMARY KEY (customer_id, reference)
	) STRICT;
	CREATE INDEX activity_recent ON activity(customer_id, occurred_at DESC, reference DESC);
	CREATE TABLE account_activity (
		customer_id TEXT NOT NULL,
		account_id TEXT NOT NULL,
		reference TEXT NOT NULL,
		direction TEXT NOT NULL CHECK(direction IN ('debit', 'credit')),
		PRIMARY KEY (customer_id, account_id, reference),
		FOREIGN KEY (customer_id, account_id) REFERENCES accounts(customer_id, id),
		FOREIGN KEY (customer_id, reference) REFERENCES activity(customer_id, reference) ON DELETE CASCADE
	) STRICT;`
	if _, err := tx.ExecContext(ctx, schema); err != nil {
		return err
	}
	if err := seedCustomer(ctx, tx, "SP-B", secondFixtureEmail, "Omar Saleh", password); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO accounts (id, customer_id, display_name, currency, balance_fils)
		VALUES ('SP-B-CUR', 'SP-B', 'Everyday Current', 'AED', 100000);
		PRAGMA user_version = 2;`)
	return err
}
