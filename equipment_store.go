package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
)

func migrateEquipmentDrafts(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `CREATE TABLE murabaha_drafts (
		customer_id TEXT NOT NULL REFERENCES customers(id),
		reference TEXT NOT NULL,
		equipment_id TEXT NOT NULL,
		equipment_name TEXT NOT NULL,
		image_path TEXT NOT NULL,
		cost_fils INTEGER NOT NULL CHECK(cost_fils > 0),
		profit_fils INTEGER NOT NULL CHECK(profit_fils >= 0),
		installment_count INTEGER NOT NULL CHECK(installment_count BETWEEN 1 AND 120),
		created_at INTEGER NOT NULL,
		PRIMARY KEY (customer_id, reference)
	) STRICT;
	CREATE INDEX murabaha_drafts_recent ON murabaha_drafts(customer_id, created_at DESC, reference DESC);
	CREATE TABLE murabaha_draft_events (
		customer_id TEXT NOT NULL,
		reference TEXT NOT NULL,
		kind TEXT NOT NULL,
		occurred_at INTEGER NOT NULL,
		PRIMARY KEY (customer_id, reference, kind),
		FOREIGN KEY (customer_id, reference) REFERENCES murabaha_drafts(customer_id, reference) ON DELETE CASCADE
	) STRICT;
	PRAGMA user_version = 4;`)
	return err
}

const selectDraft = `SELECT reference, equipment_id, equipment_name, image_path, cost_fils, profit_fils,
	installment_count, created_at, plan_id, terms_revision, save_key FROM murabaha_drafts WHERE customer_id = ?`

func scanDraft(row rowScanner) (equipmentDraft, error) {
	var v equipmentDraft
	var created int64
	err := row.Scan(&v.Reference, &v.Item.ID, &v.Item.Name, &v.Item.ImagePath, &v.Item.CostFils,
		&v.Item.ProfitFils, &v.Item.InstallmentCount, &created, &v.PlanID, &v.TermsRevision, &v.SaveKey)
	v.CreatedAt = dubaiTimestamp(created)
	return v, err
}

func (a *customerAPI) listDrafts(w http.ResponseWriter, r *http.Request, user customer) {
	rows, err := a.db.QueryContext(r.Context(), selectDraft+` ORDER BY created_at DESC, reference DESC`, user.ID)
	if err != nil {
		storeError(w, "list equipment drafts", err)
		return
	}
	defer rows.Close()
	drafts := []equipmentDraft{}
	for rows.Next() {
		draft, err := scanDraft(rows)
		if err != nil {
			storeError(w, "read equipment draft", err)
			return
		}
		drafts = append(drafts, draft)
	}
	if err := rows.Err(); err != nil {
		storeError(w, "list equipment drafts", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string][]equipmentDraft{"drafts": drafts})
}

func (a *customerAPI) getDraft(w http.ResponseWriter, r *http.Request, user customer) {
	detail, err := readDraftDetail(r.Context(), a.db, user.ID, r.PathValue("reference"))
	if errors.Is(err, sql.ErrNoRows) {
		apiError(w, http.StatusNotFound, "Draft not found.")
		return
	}
	if err != nil {
		storeError(w, "read equipment draft", err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}
