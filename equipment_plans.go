package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

func migrateEquipmentPlans(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `CREATE TABLE equipment_plans (
		equipment_id TEXT NOT NULL REFERENCES equipment(id),
		id TEXT NOT NULL,
		profit_fils INTEGER NOT NULL CHECK(profit_fils >= 0),
		installment_count INTEGER NOT NULL CHECK(installment_count BETWEEN 1 AND 120),
		enabled INTEGER NOT NULL DEFAULT 1 CHECK(enabled IN (0, 1)),
		PRIMARY KEY (equipment_id, id)
	) STRICT;
	INSERT INTO equipment_plans (equipment_id, id, profit_fils, installment_count)
		SELECT id, 'standard', profit_fils, installment_count FROM equipment WHERE installment_count <= 120;
	INSERT INTO equipment_plans (equipment_id, id, profit_fils, installment_count)
		SELECT id, 'extended', profit_fils, 6 FROM equipment WHERE id = 'SP-E-LAPTOP';
	ALTER TABLE murabaha_drafts ADD COLUMN plan_id TEXT NOT NULL DEFAULT '';
	ALTER TABLE murabaha_drafts ADD COLUMN terms_revision TEXT NOT NULL DEFAULT '';
	ALTER TABLE murabaha_drafts ADD COLUMN save_key TEXT NOT NULL DEFAULT '';
	CREATE UNIQUE INDEX murabaha_plan_save_once ON murabaha_drafts(customer_id, save_key) WHERE save_key <> '';
	PRAGMA user_version = 10;`)
	return err
}

type equipmentPlan struct {
	PlanID           string  `json:"planId"`
	TermsRevision    string  `json:"termsRevision"`
	CostFils         int64   `json:"costFils"`
	FeeFils          int64   `json:"feeFils"`
	ProfitFils       int64   `json:"profitFils"`
	UpfrontFils      int64   `json:"upfrontFils"`
	TotalFils        int64   `json:"totalFils"`
	InstallmentCount int     `json:"installmentCount"`
	Installments     []int64 `json:"installmentsFils"`
}

type equipmentPlans struct {
	ItemID   string          `json:"itemId"`
	ItemName string          `json:"itemName"`
	Currency string          `json:"currency"`
	Plans    []equipmentPlan `json:"plans"`
}

func estimatePlan(item equipmentItem, planID string) (equipmentPlan, bool) {
	estimate, ok := draftEstimate(equipmentDraft{Item: item})
	if !ok {
		return equipmentPlan{}, false
	}
	// Bind the review to the item, plan, currency and all calculated terms.
	terms, _ := json.Marshal(estimate.Installments)
	revision := sha256.Sum256(fmt.Appendf(nil, "v1:%q:%q:AED:%d:%d:%d:%d:%d:%s", item.ID, planID,
		item.CostFils, item.ProfitFils, estimate.FeeFils, estimate.UpfrontFils, estimate.TotalFils, terms))
	return equipmentPlan{planID, hex.EncodeToString(revision[:]), item.CostFils, estimate.FeeFils, item.ProfitFils,
		estimate.UpfrontFils, estimate.TotalFils, item.InstallmentCount, estimate.Installments}, true
}

func (a *customerAPI) listEquipmentPlans(w http.ResponseWriter, r *http.Request, _ customer) {
	result := equipmentPlans{ItemID: r.PathValue("itemId"), Currency: "AED", Plans: []equipmentPlan{}}
	rows, err := a.db.QueryContext(r.Context(), `SELECT e.display_name, e.cost_fils, p.id, p.profit_fils, p.installment_count
		FROM equipment e LEFT JOIN equipment_plans p ON p.equipment_id = e.id AND p.enabled = 1
		WHERE e.id = ? AND e.bank_owned = 1 ORDER BY p.installment_count, p.id`, result.ItemID)
	if err != nil {
		storeError(w, "list equipment plans", err)
		return
	}
	defer rows.Close()
	found := false
	for rows.Next() {
		found = true
		var item equipmentItem
		item.ID = result.ItemID
		var plan sql.NullString
		var profit, count sql.NullInt64
		if err := rows.Scan(&result.ItemName, &item.CostFils, &plan, &profit, &count); err != nil {
			storeError(w, "read equipment plan", err)
			return
		}
		if plan.Valid {
			item.ProfitFils, item.InstallmentCount = profit.Int64, int(count.Int64)
			if estimate, valid := estimatePlan(item, plan.String); valid {
				result.Plans = append(result.Plans, estimate)
			}
		}
	}
	if err := rows.Err(); err != nil {
		storeError(w, "read equipment plans", err)
		return
	}
	if !found {
		apiFieldError(w, http.StatusNotFound, "Equipment is unavailable.", "equipment_unavailable")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

const planConflict = "equipment_plan_changed"

func writePlanConflict(w http.ResponseWriter) {
	apiFieldError(w, http.StatusConflict, "Terms have changed. Review the refreshed plans before saving.", planConflict)
}

// Read the owner-scoped idempotency key in the same transaction as the write.
// A lost response can be reconciled via the draft list, or repeated with the same key.
func existingPlanSave(ctx context.Context, tx *sql.Tx, owner, key string) (equipmentDraft, error) {
	return scanDraft(tx.QueryRowContext(ctx, selectDraft+` AND save_key = ?`, owner, key))
}

func resolveSavedPlan(ctx context.Context, tx *sql.Tx, item *equipmentItem, planID, revision string) (bool, error) {
	err := tx.QueryRowContext(ctx, `SELECT profit_fils, installment_count FROM equipment_plans
		WHERE equipment_id = ? AND id = ? AND enabled = 1`, item.ID, planID).Scan(&item.ProfitFils, &item.InstallmentCount)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	plan, valid := estimatePlan(*item, planID)
	return valid && plan.TermsRevision == revision, nil
}
