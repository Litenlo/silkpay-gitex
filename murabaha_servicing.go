package main

import (
	"crypto/rand"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"regexp"
)

var servicingKey = regexp.MustCompile(`^[A-Za-z0-9_-]{16,80}$`)

var servicingReplies = map[string]string{
	"statement": "Open Financing payments for this agreement to review the recorded and outstanding installments.",
	"schedule":  "The saved installment schedule shows the agreed amounts and UAE due dates. This request does not change them.",
	"agreement": "Open Printable agreement to review the exact offer version you accepted. This request does not amend it.",
}

const servicingAgreementVersion = `SELECT offer_version FROM murabaha_agreements WHERE customer_id = ? AND reference = ?`

func (a *customerAPI) registerServicing(mux *http.ServeMux) {
	const path = "/api/murabaha/agreements/{reference}/servicing-requests"
	mux.HandleFunc("GET "+path, a.withCustomer(a.getServicingRequests))
	mux.HandleFunc("POST "+path, a.withCustomer(a.createServicingRequest))
}

func (a *customerAPI) getServicingRequests(w http.ResponseWriter, r *http.Request, user customer) {
	ctx, ref := r.Context(), r.PathValue("reference")
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		storeError(w, "begin servicing history", err)
		return
	}
	defer tx.Rollback()
	var version int
	err = tx.QueryRowContext(ctx, servicingAgreementVersion, user.ID, ref).Scan(&version)
	if offerReadError(w, err, "read servicing agreement", "Agreement not found.") {
		return
	}
	items, err := listServicingRequests(ctx, tx, user.ID, ref)
	if err != nil {
		storeError(w, "read servicing requests", err)
		return
	}
	if err := tx.Commit(); err != nil {
		storeError(w, "finish servicing history", err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		OfferVersion int                `json:"offerVersion"`
		Requests     []servicingRequest `json:"requests"`
	}{version, items})
}

func (a *customerAPI) createServicingRequest(w http.ResponseWriter, r *http.Request, user customer) {
	var input struct {
		OfferVersion  int    `json:"offerVersion"`
		Topic         string `json:"topic"`
		SubmissionKey string `json:"submissionKey"`
	}
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		apiError(w, http.StatusUnsupportedMediaType, "Send a JSON servicing request.")
		return
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048))
	dec.DisallowUnknownFields()
	if dec.Decode(&input) != nil || dec.Decode(new(any)) != io.EOF || input.OfferVersion < 1 || !servicingKey.MatchString(input.SubmissionKey) || servicingReplies[input.Topic] == "" {
		apiError(w, http.StatusBadRequest, "Invalid servicing request.")
		return
	}
	ctx, ref := r.Context(), r.PathValue("reference")
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		storeError(w, "begin servicing request", err)
		return
	}
	defer tx.Rollback()
	var acceptedVersion int
	err = tx.QueryRowContext(ctx, servicingAgreementVersion, user.ID, ref).Scan(&acceptedVersion)
	if offerReadError(w, err, "resolve servicing agreement", "Agreement not found.") {
		return
	}
	if input.OfferVersion != acceptedVersion {
		offerConflict(w, "wrong_agreement_version", "This request must use the accepted agreement version.")
		return
	}

	// In the local demo the automated reply follows submission immediately.
	// Persist both transition timestamps with the receipt in the same transaction.
	now := a.now().Unix()
	result, err := tx.ExecContext(ctx, `INSERT INTO murabaha_servicing_requests
		(customer_id, agreement_reference, offer_version, submission_key, reference, topic, submitted_at, replied_at, reply)
		VALUES (?,?,?,?,?,?,?,?,?) ON CONFLICT(customer_id, agreement_reference, submission_key) DO NOTHING`,
		user.ID, ref, acceptedVersion, input.SubmissionKey, "SR-"+rand.Text(), input.Topic, now, now, servicingReplies[input.Topic])
	if err != nil {
		storeError(w, "persist servicing request", err)
		return
	}
	inserted, err := result.RowsAffected()
	if err != nil {
		storeError(w, "check servicing request insert", err)
		return
	}
	item, err := scanServicingRequest(tx.QueryRowContext(ctx, selectServicingRequests+` AND submission_key = ?`, user.ID, ref, input.SubmissionKey))
	if err != nil {
		storeError(w, "read servicing receipt", err)
		return
	}
	if item.Topic != input.Topic {
		offerConflict(w, "submission_key_conflict", "This submission key was already used for a different topic.")
		return
	}
	if err := tx.Commit(); err != nil {
		storeError(w, "commit servicing request", err)
		return
	}
	status := http.StatusOK
	if inserted == 1 {
		status = http.StatusCreated
	}
	writeJSON(w, status, item)
}
