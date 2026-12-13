package main

import (
	"database/sql"
	"encoding/hex"
	"errors"
	"net/http"
)

const latestOffer = selectOffer + ` ORDER BY o.version DESC LIMIT 1`
const draftAgreement = selectAgreement + ` AND a.draft_reference = ?`

type offerReview struct {
	State              string         `json:"state"`
	Offer              *offerSnapshot `json:"offer,omitempty"`
	AgreementReference string         `json:"agreementReference,omitempty"`
}

func (a *customerAPI) registerOffers(mux *http.ServeMux) {
	const draft = "/api/murabaha/drafts/{reference}/offer"
	mux.HandleFunc("GET "+draft, a.withCustomer(a.getOffer))
	mux.HandleFunc("POST "+draft+"/issue", a.withCustomer(a.issueFirmOffer))
	mux.HandleFunc("POST "+draft+"/accept", a.withCustomer(a.acceptOffer))
	mux.HandleFunc("GET /api/murabaha/agreements", a.withCustomer(a.listAgreements))
	mux.HandleFunc("GET /api/murabaha/agreements/{reference}", a.withCustomer(a.getAgreement))
}

func offerConflict(w http.ResponseWriter, reason, message string) {
	writeJSON(w, http.StatusConflict, map[string]string{"reason": reason, "error": message})
}

func offerReadError(w http.ResponseWriter, err error, operation, missing string) bool {
	if errors.Is(err, sql.ErrNoRows) {
		apiError(w, http.StatusNotFound, missing)
	} else if err != nil {
		storeError(w, operation, err)
	}
	return err != nil
}

func (a *customerAPI) getOffer(w http.ResponseWriter, r *http.Request, user customer) {
	ctx, ref := r.Context(), r.PathValue("reference")
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		storeError(w, "read offer transaction", err)
		return
	}
	defer tx.Rollback()
	draft, err := readDraftDetail(ctx, tx, user.ID, ref)
	if offerReadError(w, err, "read offer draft", "Draft not found.") {
		return
	}
	if draft.Status != "possession_recorded" {
		writeJSON(w, http.StatusOK, offerReview{State: "awaiting_possession"})
		return
	}
	existing, err := scanAgreement(tx.QueryRowContext(ctx, draftAgreement, user.ID, ref))
	if err == nil {
		writeJSON(w, http.StatusOK, offerReview{State: "accepted", AgreementReference: existing.Reference})
		return
	}
	if !errors.Is(err, sql.ErrNoRows) {
		storeError(w, "read draft agreement", err)
		return
	}
	offer, reason, err := readOffer(tx.QueryRowContext(ctx, latestOffer, user.ID, ref), a.now())
	if errors.Is(err, sql.ErrNoRows) {
		writeJSON(w, http.StatusOK, offerReview{State: "not_issued"})
		return
	}
	if err != nil {
		storeError(w, "read current offer", err)
		return
	}
	if reason != "" {
		writeJSON(w, http.StatusOK, offerReview{State: reason})
		return
	}
	writeJSON(w, http.StatusOK, offerReview{State: "available", Offer: &offer})
}

func (a *customerAPI) issueFirmOffer(w http.ResponseWriter, r *http.Request, user customer) {
	if r.Body != http.NoBody && r.ContentLength != 0 {
		apiError(w, http.StatusBadRequest, "Offer issue does not accept terms or a request body.")
		return
	}
	ctx, ref := r.Context(), r.PathValue("reference")
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		storeError(w, "begin offer issue", err)
		return
	}
	defer tx.Rollback()
	draft, err := readDraftDetail(ctx, tx, user.ID, ref)
	if offerReadError(w, err, "read issue draft", "Draft not found.") {
		return
	}
	if draft.Status != "possession_recorded" {
		offerConflict(w, "awaiting_possession", "A firm offer requires recorded possession.")
		return
	}
	var agreed int
	err = tx.QueryRowContext(ctx, `SELECT 1 FROM murabaha_agreements WHERE customer_id = ? AND draft_reference = ?`, user.ID, ref).Scan(&agreed)
	if err == nil {
		offerConflict(w, "already_accepted", "An agreement is already active for this draft.")
		return
	}
	if !errors.Is(err, sql.ErrNoRows) {
		storeError(w, "check existing agreement", err)
		return
	}
	now := a.now()
	current, reason, err := readOffer(tx.QueryRowContext(ctx, latestOffer, user.ID, ref), now)
	if err == nil && reason == "" {
		writeJSON(w, http.StatusOK, offerReview{State: "available", Offer: &current})
		return
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		storeError(w, "read offer to replace", err)
		return
	}
	if reason == "not_yet_valid" {
		offerConflict(w, reason, "This offer is not yet available. Check again later.")
		return
	}
	if reason == "expired" {
		if _, err := tx.ExecContext(ctx, `INSERT INTO murabaha_offer_retirements VALUES (?,?,?,'superseded')`, user.ID, ref, current.Version); err != nil {
			storeError(w, "supersede expired offer", err)
			return
		}
	}
	next, err := issueOffer(ctx, tx, user.ID, draft, current.Version+1, now)
	if err != nil {
		storeError(w, "issue firm offer", err)
		return
	}
	if err := tx.Commit(); err != nil {
		storeError(w, "commit firm offer", err)
		return
	}
	writeJSON(w, http.StatusCreated, offerReview{State: "available", Offer: &next})
}

func (a *customerAPI) acceptOffer(w http.ResponseWriter, r *http.Request, user customer) {
	var input struct {
		Version int `json:"offerVersion"`
	}
	if !readDemoJSON(w, r, &input) {
		return
	}
	if input.Version < 1 {
		apiError(w, http.StatusBadRequest, "Choose the reviewed offer version.")
		return
	}
	ctx, ref := r.Context(), r.PathValue("reference")
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		storeError(w, "begin acceptance", err)
		return
	}
	defer tx.Rollback()
	draft, err := readDraftDetail(ctx, tx, user.ID, ref)
	if offerReadError(w, err, "read acceptance draft", "Draft not found.") {
		return
	}
	if draft.Status != "possession_recorded" {
		offerConflict(w, "awaiting_possession", "A firm offer requires recorded possession.")
		return
	}
	now := a.now()
	offer, reason, err := readOffer(tx.QueryRowContext(ctx, selectOffer+` AND o.version = ?`, user.ID, ref, input.Version), now)
	if offerReadError(w, err, "read reviewed offer", "Offer version not found.") {
		return
	}
	existing, err := scanAgreement(tx.QueryRowContext(ctx, draftAgreement, user.ID, ref))
	if err == nil {
		if existing.OfferVersion == input.Version {
			writeJSON(w, http.StatusOK, existing)
		} else {
			offerConflict(w, "already_accepted", "Another version has already been accepted.")
		}
		return
	}
	if !errors.Is(err, sql.ErrNoRows) {
		storeError(w, "check replay agreement", err)
		return
	}
	if reason != "" {
		offerConflict(w, reason, "This version is no longer available. Review the current offer before accepting.")
		return
	}
	agreement := murabahaAgreement{Reference: "MA-" + hex.EncodeToString(randBytes(16)), DraftReference: ref, Status: "active",
		AcceptedAt: dubaiTimestamp(now.Unix()), OfferVersion: input.Version, Offer: offer}
	// Agreement and customer Activity commit together; no deposit account is written.
	if _, err := tx.ExecContext(ctx, `INSERT INTO activity VALUES (?,?,'murabaha',?,?)`, user.ID, agreement.Reference, offer.TotalFils, now.Unix()); err != nil {
		storeError(w, "record agreement activity", err)
		return
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO murabaha_agreements VALUES (?,?,?,?,?)`, user.ID, agreement.Reference, ref, input.Version, now.Unix()); err != nil {
		storeError(w, "record agreement acceptance", err)
		return
	}
	if err := tx.Commit(); err != nil {
		storeError(w, "commit agreement acceptance", err)
		return
	}
	writeJSON(w, http.StatusCreated, agreement)
}

func (a *customerAPI) getAgreement(w http.ResponseWriter, r *http.Request, user customer) {
	ctx := r.Context()
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		storeError(w, "begin agreement detail read", err)
		return
	}
	defer tx.Rollback()
	agreement, err := scanAgreement(tx.QueryRowContext(ctx, selectAgreement+` AND a.reference = ?`, user.ID, r.PathValue("reference")))
	if offerReadError(w, err, "read accepted agreement", "Agreement not found.") {
		return
	}
	calculatedAt := a.now()
	summary, err := readSettlementSummary(ctx, tx, user.ID, agreement, calculatedAt)
	if err != nil {
		storeError(w, "read installment settlements", err)
		return
	}
	if err := tx.Commit(); err != nil {
		storeError(w, "finish agreement detail read", err)
		return
	}
	writeJSON(w, http.StatusOK, agreementDetail{
		murabahaAgreement:       agreement,
		SettlementSummary:       summary,
		EarlySettlementEstimate: estimateEarlySettlement(agreement, summary, calculatedAt.Unix()),
	})
}

func (a *customerAPI) listAgreements(w http.ResponseWriter, r *http.Request, user customer) {
	rows, err := a.db.QueryContext(r.Context(), selectAgreement+` ORDER BY a.accepted_at DESC, a.reference`, user.ID)
	if err != nil {
		storeError(w, "list agreements", err)
		return
	}
	defer rows.Close()
	agreements := []murabahaAgreement{}
	for rows.Next() {
		agreement, err := scanAgreement(rows)
		if err != nil {
			storeError(w, "read agreement list", err)
			return
		}
		agreements = append(agreements, agreement)
	}
	if err := rows.Err(); err != nil {
		storeError(w, "read agreement list", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string][]murabahaAgreement{"agreements": agreements})
}
