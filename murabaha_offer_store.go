package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"
)

func migrateMurabahaOffers(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `CREATE TABLE murabaha_offers (
		customer_id TEXT NOT NULL,
		draft_reference TEXT NOT NULL,
		version INTEGER NOT NULL CHECK(version > 0),
		asset_id TEXT NOT NULL,
		asset_name TEXT NOT NULL,
		possession_kind TEXT NOT NULL DEFAULT 'possession_recorded' CHECK(possession_kind = 'possession_recorded'),
		possession_at INTEGER NOT NULL,
		currency TEXT NOT NULL CHECK(currency = 'AED'),
		cost_fils INTEGER NOT NULL CHECK(cost_fils > 0),
		expense_fils INTEGER NOT NULL CHECK(expense_fils >= 0),
		markup_fils INTEGER NOT NULL CHECK(markup_fils >= 0),
		total_fils INTEGER NOT NULL CHECK(total_fils BETWEEN 1 AND 9007199254740991 AND total_fils = cost_fils + expense_fils + markup_fils),
		upfront_fils INTEGER NOT NULL CHECK(upfront_fils = 0),
		start_date TEXT NOT NULL,
		schedule TEXT NOT NULL CHECK(json_valid(schedule)),
		issued_at INTEGER NOT NULL,
		expires_at INTEGER NOT NULL CHECK(expires_at > issued_at),
		PRIMARY KEY (customer_id, draft_reference, version),
		FOREIGN KEY (customer_id, draft_reference, possession_kind) REFERENCES murabaha_draft_events(customer_id, reference, kind)
	) STRICT;
	CREATE TRIGGER murabaha_offer_immutable BEFORE UPDATE ON murabaha_offers
	BEGIN SELECT RAISE(ABORT, 'firm offer snapshots are immutable'); END;
	CREATE TABLE murabaha_offer_retirements (
		customer_id TEXT NOT NULL,
		draft_reference TEXT NOT NULL,
		version INTEGER NOT NULL,
		reason TEXT NOT NULL CHECK(reason IN ('withdrawn','superseded')),
		PRIMARY KEY (customer_id, draft_reference, version),
		FOREIGN KEY (customer_id, draft_reference, version) REFERENCES murabaha_offers(customer_id, draft_reference, version)
	) STRICT;
	CREATE TABLE murabaha_agreements (
		customer_id TEXT NOT NULL,
		reference TEXT NOT NULL,
		draft_reference TEXT NOT NULL,
		offer_version INTEGER NOT NULL,
		accepted_at INTEGER NOT NULL,
		PRIMARY KEY (customer_id, reference),
		UNIQUE (customer_id, draft_reference),
		FOREIGN KEY (customer_id, draft_reference, offer_version) REFERENCES murabaha_offers(customer_id, draft_reference, version),
		FOREIGN KEY (customer_id, reference) REFERENCES activity(customer_id, reference)
	) STRICT;
	PRAGMA user_version = 6;`)
	return err
}

const offerColumns = `o.version, o.asset_id, o.asset_name, o.possession_at, o.currency, o.cost_fils,
	o.expense_fils, o.markup_fils, o.total_fils, o.upfront_fils, o.start_date, o.schedule, o.issued_at, o.expires_at`

const selectOffer = `SELECT ` + offerColumns + `, COALESCE(r.reason, CASE WHEN EXISTS (SELECT 1 FROM murabaha_offers newer
	WHERE newer.customer_id = o.customer_id AND newer.draft_reference = o.draft_reference AND newer.version > o.version)
	THEN 'superseded' ELSE '' END) FROM murabaha_offers o
	LEFT JOIN murabaha_offer_retirements r USING(customer_id, draft_reference, version)
	WHERE o.customer_id = ? AND o.draft_reference = ?`

const selectAgreement = `SELECT a.reference, a.draft_reference, a.accepted_at, ` + offerColumns + `
	FROM murabaha_agreements a JOIN murabaha_offers o ON o.customer_id = a.customer_id
	AND o.draft_reference = a.draft_reference AND o.version = a.offer_version WHERE a.customer_id = ?`

type offerRow struct {
	offerSnapshot
	possession, issued, expires int64
	schedule                    string
}

func (o *offerRow) targets() []any {
	return []any{&o.Version, &o.AssetID, &o.AssetName, &o.possession, &o.Currency, &o.CostFils, &o.ExpenseFils,
		&o.MarkupFils, &o.TotalFils, &o.UpfrontFils, &o.StartDate, &o.schedule, &o.issued, &o.expires}
}

func (o *offerRow) snapshot() (offerSnapshot, error) {
	o.PossessionAt, o.IssuedAt, o.ExpiresAt = dubaiTimestamp(o.possession), dubaiTimestamp(o.issued), dubaiTimestamp(o.expires)
	err := json.Unmarshal([]byte(o.schedule), &o.Installments)
	return o.offerSnapshot, err
}

func readOffer(row rowScanner, now time.Time) (offerSnapshot, string, error) {
	var o offerRow
	var reason string
	if err := row.Scan(append(o.targets(), &reason)...); err != nil {
		return offerSnapshot{}, "", err
	}
	if reason == "" && now.Unix() < o.issued {
		reason = "not_yet_valid"
	}
	if reason == "" && now.Unix() >= o.expires {
		reason = "expired"
	}
	snapshot, err := o.snapshot()
	return snapshot, reason, err
}

func scanAgreement(row rowScanner) (murabahaAgreement, error) {
	var a murabahaAgreement
	var o offerRow
	var accepted int64
	if err := row.Scan(append([]any{&a.Reference, &a.DraftReference, &accepted}, o.targets()...)...); err != nil {
		return a, err
	}
	a.AcceptedAt, a.Status = dubaiTimestamp(accepted), "active"
	a.OfferVersion = o.Version
	var err error
	a.Offer, err = o.snapshot()
	return a, err
}

func issueOffer(ctx context.Context, tx *sql.Tx, owner string, draft draftDetail, version int, now time.Time) (offerSnapshot, error) {
	if draft.Status != "possession_recorded" {
		return offerSnapshot{}, errors.New("offer requires recorded possession")
	}
	start := now.In(dubaiTime)
	// No nonzero expense policy is enabled in this local simulator.
	total, schedule, err := offerTerms(start, draft.Item.CostFils, 0, draft.Item.ProfitFils, draft.Item.InstallmentCount)
	if err != nil {
		return offerSnapshot{}, err
	}
	encoded, err := json.Marshal(schedule)
	if err != nil {
		return offerSnapshot{}, err
	}
	possession := draft.Events[len(draft.Events)-1].OccurredAt
	possessionTime, err := time.Parse(time.RFC3339, possession)
	if err != nil {
		return offerSnapshot{}, err
	}
	o := offerSnapshot{Version: version, AssetID: draft.Item.ID, AssetName: draft.Item.Name, Currency: "AED", CostFils: draft.Item.CostFils,
		MarkupFils: draft.Item.ProfitFils, TotalFils: total, StartDate: start.Format(time.DateOnly), Installments: schedule,
		PossessionAt: possession, IssuedAt: dubaiTimestamp(now.Unix()), ExpiresAt: dubaiTimestamp(now.Add(24 * time.Hour).Unix())}
	_, err = tx.ExecContext(ctx, `INSERT INTO murabaha_offers (customer_id,draft_reference,version,asset_id,asset_name,possession_at,
		currency,cost_fils,expense_fils,markup_fils,total_fils,upfront_fils,start_date,schedule,issued_at,expires_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, owner, draft.Reference, o.Version, o.AssetID, o.AssetName, possessionTime.Unix(), o.Currency,
		o.CostFils, o.ExpenseFils, o.MarkupFils, o.TotalFils, o.UpfrontFils, o.StartDate, string(encoded), now.Unix(), now.Add(24*time.Hour).Unix())
	return o, err
}
