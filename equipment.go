package main

import (
	"database/sql"
	"encoding/hex"
	"errors"
	"net/http"
)

const maxEstimateFils = 1<<53 - 1

const equipmentFields = `id, display_name, image_path, cost_fils, profit_fils, installment_count`

type equipmentItem struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	ImagePath        string `json:"imagePath"`
	CostFils         int64  `json:"costFils"`
	ProfitFils       int64  `json:"profitFils"`
	InstallmentCount int    `json:"installmentCount"`
}

type equipmentDraft struct {
	Reference     string        `json:"reference"`
	Item          equipmentItem `json:"item"`
	CreatedAt     string        `json:"createdAt"`
	PlanID        string        `json:"planId,omitempty"`
	TermsRevision string        `json:"termsRevision,omitempty"`
	SaveKey       string        `json:"saveKey,omitempty"`
}

type draftEvent struct {
	Kind       string `json:"kind"`
	OccurredAt string `json:"occurredAt"`
}

type draftDetail struct {
	equipmentDraft
	Currency     string       `json:"currency"`
	Status       string       `json:"status"`
	TotalFils    int64        `json:"totalFils"`
	FeeFils      int64        `json:"feeFils"`
	UpfrontFils  int64        `json:"upfrontFils"`
	Installments []int64      `json:"installmentsFils"`
	Events       []draftEvent `json:"events"`
}

func scanEquipment(row rowScanner) (equipmentItem, error) {
	var v equipmentItem
	err := row.Scan(&v.ID, &v.Name, &v.ImagePath, &v.CostFils, &v.ProfitFils, &v.InstallmentCount)
	return v, err
}

func draftEstimate(d equipmentDraft) (draftDetail, bool) {
	v := d.Item
	if v.CostFils <= 0 || v.ProfitFils < 0 || v.CostFils > maxEstimateFils-v.ProfitFils || v.InstallmentCount < 1 || v.InstallmentCount > 120 {
		return draftDetail{}, false
	}
	total, count := v.CostFils+v.ProfitFils, int64(v.InstallmentCount)
	if total < count {
		return draftDetail{}, false
	}
	amounts := make([]int64, count)
	for i := range amounts {
		amounts[i] = total / count
		// Distribute indivisible fils without rounding away any of the sale price.
		if int64(i) < total%count {
			amounts[i]++
		}
	}
	return draftDetail{equipmentDraft: d, Currency: "AED", Status: "draft", TotalFils: total, Installments: amounts, Events: []draftEvent{}}, true
}

func (a *customerAPI) registerEquipment(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/equipment", a.withCustomer(a.listEquipment))
	mux.HandleFunc("GET /api/equipment/{itemId}/plans", a.withCustomer(a.listEquipmentPlans))
	mux.HandleFunc("GET /api/murabaha/drafts", a.withCustomer(a.listDrafts))
	mux.HandleFunc("POST /api/murabaha/drafts", a.withCustomer(a.createDraft))
	mux.HandleFunc("GET /api/murabaha/drafts/{reference}", a.withCustomer(a.getDraft))
	mux.HandleFunc("POST /api/murabaha/drafts/{reference}/actions", a.withCustomer(a.advanceMurabaha))
}

func (a *customerAPI) listEquipment(w http.ResponseWriter, r *http.Request, _ customer) {
	rows, err := a.db.QueryContext(r.Context(), `SELECT `+equipmentFields+` FROM equipment WHERE bank_owned = 1 ORDER BY id`)
	if err != nil {
		storeError(w, "list equipment", err)
		return
	}
	defer rows.Close()
	items := []equipmentItem{}
	for rows.Next() {
		item, err := scanEquipment(rows)
		if err != nil {
			storeError(w, "read equipment", err)
			return
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		storeError(w, "list equipment", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string][]equipmentItem{"items": items})
}

func (a *customerAPI) createDraft(w http.ResponseWriter, r *http.Request, user customer) {
	var input struct {
		ItemID        string `json:"itemId"`
		PlanID        string `json:"planId"`
		TermsRevision string `json:"termsRevision"`
		SaveKey       string `json:"saveKey"`
	}
	if !readDemoJSON(w, r, &input) {
		return
	}
	if input.ItemID == "" {
		apiFieldError(w, http.StatusBadRequest, "Choose an equipment item.", "equipment_required")
		return
	}
	planned := input.PlanID != "" || input.TermsRevision != "" || input.SaveKey != ""
	if planned {
		_, revisionErr := hex.DecodeString(input.TermsRevision)
		_, keyErr := hex.DecodeString(input.SaveKey)
		if input.PlanID == "" || len(input.PlanID) > 80 || len(input.TermsRevision) != 64 || revisionErr != nil || (input.SaveKey != "" && (len(input.SaveKey) != 32 || keyErr != nil)) {
			apiFieldError(w, http.StatusBadRequest, "Choose a financing plan and review its terms.", "equipment_plan_invalid")
			return
		}
	}
	ctx := r.Context()
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		storeError(w, "begin equipment draft", err)
		return
	}
	defer tx.Rollback()
	if input.SaveKey != "" {
		saved, err := existingPlanSave(ctx, tx, user.ID, input.SaveKey)
		if err == nil {
			if saved.Item.ID != input.ItemID || saved.PlanID != input.PlanID || saved.TermsRevision != input.TermsRevision {
				writePlanConflict(w)
				return
			}
			detail, err := readDraftDetail(ctx, tx, user.ID, saved.Reference)
			if err != nil {
				storeError(w, "recover saved plan", err)
				return
			}
			writeJSON(w, http.StatusOK, detail)
			return
		}
		if !errors.Is(err, sql.ErrNoRows) {
			storeError(w, "check saved plan", err)
			return
		}
	}
	item, err := scanEquipment(tx.QueryRowContext(ctx, `SELECT `+equipmentFields+` FROM equipment WHERE id = ? AND bank_owned = 1`, input.ItemID))
	if errors.Is(err, sql.ErrNoRows) {
		apiFieldError(w, http.StatusNotFound, "Equipment is unavailable.", "equipment_unavailable")
		return
	}
	if err != nil {
		storeError(w, "read draft equipment", err)
		return
	}
	if planned {
		valid, err := resolveSavedPlan(ctx, tx, &item, input.PlanID, input.TermsRevision)
		if err != nil {
			storeError(w, "read selected plan", err)
			return
		}
		if !valid {
			writePlanConflict(w)
			return
		}
	}
	now := a.now().Unix()
	ref := "MD-" + hex.EncodeToString(randBytes(16))
	detail, valid := draftEstimate(equipmentDraft{Reference: ref, Item: item, CreatedAt: dubaiTimestamp(now), PlanID: input.PlanID, TermsRevision: input.TermsRevision, SaveKey: input.SaveKey})
	if !valid {
		apiFieldError(w, http.StatusConflict, "An estimate is unavailable for this item.", "estimate_unavailable")
		return
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO murabaha_drafts
		(customer_id, reference, equipment_id, equipment_name, image_path, cost_fils, profit_fils, installment_count, created_at, plan_id, terms_revision, save_key)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, user.ID, ref, item.ID, item.Name, item.ImagePath, item.CostFils, item.ProfitFils, item.InstallmentCount, now, input.PlanID, input.TermsRevision, input.SaveKey)
	if err == nil {
		_, err = tx.ExecContext(ctx, `INSERT INTO murabaha_draft_events (customer_id, reference, kind, occurred_at)
			VALUES (?, ?, 'created', ?)`, user.ID, ref, now)
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		storeError(w, "save draft and event", err)
		return
	}
	detail.Events = append(detail.Events, draftEvent{Kind: "created", OccurredAt: detail.CreatedAt})
	writeJSON(w, http.StatusCreated, detail)
}
