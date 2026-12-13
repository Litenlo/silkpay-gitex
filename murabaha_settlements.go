package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"regexp"
	"time"
)

var (
	errInvalidSettlement   = errors.New("invalid synthetic event reference or installment sequence")
	errSettlementTarget    = errors.New("accepted agreement or installment not found")
	errSettlementConflict  = errors.New("event reference or installment already used by a different settlement")
	errSettlementData      = errors.New("invalid persisted settlement or accepted schedule")
	settlementEventRef     = regexp.MustCompile(`^DEMO-[A-Za-z0-9][A-Za-z0-9_-]{0,58}$`)
	settlementAgreementRef = regexp.MustCompile(`^MA-[a-f0-9]{32}$`)
)

type installmentSettlement struct {
	Reference  string `json:"reference"`
	AmountFils int64  `json:"amountFils"`
	RecordedAt string `json:"recordedAt"`
}

type settlementInstallment struct {
	Sequence   int                    `json:"sequence"`
	State      string                 `json:"state"`
	Settlement *installmentSettlement `json:"settlement"`
}

type settlementSummary struct {
	Currency      string                  `json:"currency"`
	ScheduledFils int64                   `json:"scheduledFils"`
	SettledFils   int64                   `json:"settledFils"`
	RemainingFils int64                   `json:"remainingFils"`
	Installments  []settlementInstallment `json:"installments"`
}

// The settlement schema is additive and can be initialized independently of
// the base demo migration sequence, including on an existing accepted agreement.
func migrateMurabahaSettlements(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `CREATE INDEX IF NOT EXISTS murabaha_agreement_reference ON murabaha_agreements(reference);
	CREATE TABLE IF NOT EXISTS murabaha_settlements (
		customer_id TEXT NOT NULL,
		agreement_reference TEXT NOT NULL,
		sequence INTEGER NOT NULL CHECK(sequence BETWEEN 1 AND 120),
		event_reference TEXT NOT NULL UNIQUE CHECK(length(event_reference) BETWEEN 6 AND 64 AND substr(event_reference,1,5) = 'DEMO-'),
		amount_fils INTEGER NOT NULL CHECK(amount_fils BETWEEN 1 AND 9007199254740991),
		recorded_at INTEGER NOT NULL,
		PRIMARY KEY (customer_id, agreement_reference, sequence),
		FOREIGN KEY (customer_id, agreement_reference) REFERENCES murabaha_agreements(customer_id, reference)
	) STRICT;`)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func readSettlementSummary(ctx context.Context, tx *sql.Tx, owner string, agreement murabahaAgreement, now time.Time) (settlementSummary, error) {
	var result settlementSummary
	rows, err := tx.QueryContext(ctx, `SELECT sequence, event_reference, amount_fils, recorded_at FROM murabaha_settlements
		WHERE customer_id = ? AND agreement_reference = ?`, owner, agreement.Reference)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	recorded := make(map[int]installmentSettlement)
	for rows.Next() {
		var sequence int
		var when int64
		var settlement installmentSettlement
		if err := rows.Scan(&sequence, &settlement.Reference, &settlement.AmountFils, &when); err != nil {
			return result, err
		}
		settlement.RecordedAt = dubaiTimestamp(when)
		recorded[sequence] = settlement
	}
	if err := rows.Err(); err != nil {
		return result, err
	}
	return projectSettlements(agreement.Offer, recorded, now)
}

func projectSettlements(offer offerSnapshot, recorded map[int]installmentSettlement, now time.Time) (settlementSummary, error) {
	result := settlementSummary{Currency: offer.Currency, Installments: make([]settlementInstallment, 0, len(offer.Installments))}
	if offer.Currency != "AED" || len(offer.Installments) == 0 || len(offer.Installments) > 120 {
		return settlementSummary{}, errSettlementData
	}
	today := now.In(dubaiTime).Format(time.DateOnly)
	matched := 0
	for index, item := range offer.Installments {
		if item.Sequence != index+1 || item.AmountFils <= 0 || item.AmountFils > maxEstimateFils-result.ScheduledFils {
			return settlementSummary{}, errSettlementData
		}
		result.ScheduledFils += item.AmountFils
		row := settlementInstallment{Sequence: item.Sequence, State: "upcoming"}
		if item.DueDate <= today {
			row.State = "unsettled"
		}
		if settlement, exists := recorded[item.Sequence]; exists {
			if settlement.AmountFils != item.AmountFils {
				return settlementSummary{}, errSettlementData
			}
			row.State, row.Settlement = "settled", &settlement
			result.SettledFils += item.AmountFils
			matched++
		} else {
			result.RemainingFils += item.AmountFils
		}
		result.Installments = append(result.Installments, row)
	}
	if matched != len(recorded) || result.ScheduledFils != offer.TotalFils {
		return settlementSummary{}, errSettlementData
	}
	return result, nil
}

// recordSyntheticSettlement is used only by the local program, never an HTTP handler.
func recordSyntheticSettlement(ctx context.Context, db *sql.DB, event, reference string, sequence int, now func() time.Time) (installmentSettlement, bool, error) {
	empty := installmentSettlement{}
	if !settlementEventRef.MatchString(event) || sequence < 1 || sequence > 120 {
		return empty, false, errInvalidSettlement
	}
	if !settlementAgreementRef.MatchString(reference) {
		return empty, false, errSettlementTarget
	}
	conn, err := db.Conn(ctx)
	if err != nil {
		return empty, false, err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, `PRAGMA foreign_keys = ON; PRAGMA busy_timeout = 5000;`); err != nil {
		return empty, false, err
	}
	// Acquire the SQLite write lock before reading. Separate CLI processes must
	// see the latest committed row rather than racing to upgrade read snapshots.
	if _, err := conn.ExecContext(ctx, `BEGIN IMMEDIATE`); err != nil {
		return empty, false, err
	}
	committed := false
	defer func() {
		if !committed {
			if _, err := conn.ExecContext(context.Background(), `ROLLBACK`); err != nil {
				_ = conn.Raw(func(any) error { return driver.ErrBadConn })
			}
		}
	}()
	var owner string
	var owners int
	if err := conn.QueryRowContext(ctx, `SELECT COALESCE(min(customer_id), ''), count(*) FROM murabaha_agreements
		WHERE reference = ?`, reference).Scan(&owner, &owners); err != nil {
		return empty, false, err
	}
	if owners != 1 {
		return empty, false, errSettlementTarget
	}
	agreement, err := scanAgreement(conn.QueryRowContext(ctx, selectAgreement+` AND a.reference = ?`, owner, reference))
	if err != nil {
		return empty, false, err
	}
	if _, err := projectSettlements(agreement.Offer, nil, now()); err != nil {
		return empty, false, err
	}
	if sequence > len(agreement.Offer.Installments) {
		return empty, false, errSettlementTarget
	}
	amount := agreement.Offer.Installments[sequence-1].AmountFils
	var saved installmentSettlement
	var savedOwner, savedAgreement string
	var savedSequence int
	var recordedAt int64
	err = conn.QueryRowContext(ctx, `SELECT customer_id, agreement_reference, sequence, amount_fils, recorded_at
		FROM murabaha_settlements WHERE event_reference = ?`, event).Scan(&savedOwner, &savedAgreement, &savedSequence, &saved.AmountFils, &recordedAt)
	if err == nil {
		if savedOwner != owner || savedAgreement != reference || savedSequence != sequence {
			return empty, false, errSettlementConflict
		}
		if saved.AmountFils != amount {
			return empty, false, errSettlementData
		}
		saved.Reference, saved.RecordedAt = event, dubaiTimestamp(recordedAt)
		return saved, false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return empty, false, err
	}
	recordedAt = now().Unix()
	result, err := conn.ExecContext(ctx, `INSERT INTO murabaha_settlements
		(customer_id, agreement_reference, sequence, event_reference, amount_fils, recorded_at) VALUES (?,?,?,?,?,?)
		ON CONFLICT(customer_id, agreement_reference, sequence) DO NOTHING`, owner, reference, sequence, event, amount, recordedAt)
	if err != nil {
		return empty, false, err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return empty, false, err
	}
	if count != 1 {
		return empty, false, errSettlementConflict
	}
	if _, err := conn.ExecContext(ctx, `COMMIT`); err != nil {
		return empty, false, err
	}
	committed = true
	return installmentSettlement{Reference: event, AmountFils: amount, RecordedAt: dubaiTimestamp(recordedAt)}, true, nil
}
