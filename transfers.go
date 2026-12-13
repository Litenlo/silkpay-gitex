package main

import (
	"database/sql"
	"encoding/hex"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const transferQuoteTTL = 10 * time.Minute

var aedAmount = regexp.MustCompile(`^[0-9]{1,17}(\.[0-9]{1,2})?$`)

type transferRecord struct {
	Reference  string `json:"reference"`
	SourceID   string `json:"sourceId,omitempty"`
	SourceName string `json:"sourceName"`
	TargetID   string `json:"destinationId,omitempty"`
	TargetName string `json:"destinationName"`
	Currency   string `json:"currency"`
	AmountFils int64  `json:"amountFils"`
	FeeFils    int64  `json:"feeFils"`
	DebitFils  int64  `json:"totalDebitFils"`
	ExpiresAt  string `json:"expiresAt"`
	PostedAt   string `json:"postedAt,omitempty"`
	Direction  string `json:"direction,omitempty"`
}

func parseTransferAmount(value string) (int64, bool) {
	if !aedAmount.MatchString(value) {
		return 0, false
	}
	whole, fraction, _ := strings.Cut(value, ".")
	fils, err := strconv.ParseInt(whole+fraction+strings.Repeat("0", 2-len(fraction)), 10, 64)
	// These JSON amounts must also be exact in the same-origin browser.
	return fils, err == nil && fils > 0 && fils <= maxTransferFils
}

const maxTransferFils = 1<<53 - 1

const errTransferFunds validationError = "Insufficient funds in the source account."
const errTransferLimit validationError = "The destination balance would exceed the demo limit."
const errTransferExpired validationError = "This quote expired. Review a new transfer before confirming."

func (a *customerAPI) registerTransfers(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/transfers/quote", a.withCustomer(a.quoteTransfer))
	mux.HandleFunc("POST /api/transfers/{reference}/confirm", a.withCustomer(a.confirmTransfer))
	mux.HandleFunc("GET /api/transfers/destinations", a.withCustomer(a.transferDestinations))
	mux.HandleFunc("GET /api/transfers/{reference}", a.withCustomer(a.transferReceipt))
}

func (a *customerAPI) quoteTransfer(w http.ResponseWriter, r *http.Request, user customer) {
	var input struct {
		SourceID      string `json:"sourceId"`
		DestinationID string `json:"destinationId"`
		Amount        string `json:"amount"`
	}
	if !readDemoJSON(w, r, &input) {
		return
	}
	amount, valid := parseTransferAmount(input.Amount)
	if !valid {
		apiFieldError(w, http.StatusBadRequest, "Enter a positive AED amount with at most two decimal places within the demo limit.", "invalid_amount")
		return
	}
	if input.SourceID == "" || input.DestinationID == "" || input.SourceID == input.DestinationID {
		apiFieldError(w, http.StatusBadRequest, "Choose two different accounts.", "invalid_accounts")
		return
	}
	ctx := r.Context()
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		storeError(w, "begin transfer quote", err)
		return
	}
	defer tx.Rollback()
	var sourceName, targetName, targetOwner, targetID string
	var available, targetBalance int64
	err = tx.QueryRowContext(ctx, `WITH selected(customer_id, account_id, label) AS (
		SELECT customer_id, id, display_name FROM accounts WHERE customer_id = ? AND id = ?
		UNION ALL
		SELECT d.target_customer_id, d.target_account_id, c.display_name FROM transfer_destinations d
		JOIN customers c ON c.id = d.target_customer_id WHERE d.customer_id = ? AND d.id = ?
	)
	SELECT CASE WHEN src.customer_id = dst.customer_id THEN src.display_name ELSE payer.display_name END,
		src.balance_fils, selected.label, dst.balance_fils, dst.customer_id, dst.id
	FROM accounts src JOIN customers payer ON payer.id = src.customer_id
	JOIN selected JOIN accounts dst ON dst.customer_id = selected.customer_id AND dst.id = selected.account_id
	WHERE src.customer_id = ? AND src.id = ?`, user.ID, input.DestinationID, user.ID, input.DestinationID, user.ID, input.SourceID).
		Scan(&sourceName, &available, &targetName, &targetBalance, &targetOwner, &targetID)
	if err == nil {
		switch {
		case available < amount:
			err = errTransferFunds
		case targetBalance > maxTransferFils-amount:
			err = errTransferLimit
		}
	}
	if err != nil {
		transferError(w, "check transfer accounts", err)
		return
	}
	ref := "TR-" + hex.EncodeToString(randBytes(16))
	expires := a.now().Add(transferQuoteTTL).Unix()
	_, err = tx.ExecContext(ctx, `INSERT INTO transfer_quotes
		(customer_id, reference, source_id, source_name, destination_customer_id, destination_id, destination_name, amount_fils, expires_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, user.ID, ref, input.SourceID, sourceName, targetOwner, targetID, targetName, amount, expires)
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		storeError(w, "save transfer quote", err)
		return
	}
	writeJSON(w, http.StatusCreated, transferRecord{Reference: ref, SourceID: input.SourceID, SourceName: sourceName,
		TargetID: input.DestinationID, TargetName: targetName, Currency: "AED", AmountFils: amount, DebitFils: amount, ExpiresAt: dubaiTimestamp(expires)})
}

func (a *customerAPI) confirmTransfer(w http.ResponseWriter, r *http.Request, user customer) {
	if r.ContentLength != 0 {
		apiError(w, http.StatusBadRequest, "Confirm the saved quote without a request body.")
		return
	}
	record, err := a.postTransfer(r.Context(), user.ID, r.PathValue("reference"))
	if err != nil {
		transferError(w, "confirm transfer", err)
		return
	}
	writeJSON(w, http.StatusOK, record)
}

func (a *customerAPI) transferReceipt(w http.ResponseWriter, r *http.Request, user customer) {
	record, err := scanTransfer(a.db.QueryRowContext(r.Context(), selectTransfer+` WHERE reference = ? AND posted_at IS NOT NULL AND (customer_id = ? OR destination_customer_id = ?)`, r.PathValue("reference"), user.ID, user.ID))
	if err != nil {
		transferError(w, "read transfer receipt", err)
		return
	}
	if record.owner != user.ID {
		writeJSON(w, http.StatusOK, struct {
			Reference  string `json:"reference"`
			SourceName string `json:"sourceName"`
			TargetName string `json:"destinationName"`
			Currency   string `json:"currency"`
			AmountFils int64  `json:"amountFils"`
			PostedAt   string `json:"postedAt"`
			Direction  string `json:"direction"`
		}{record.Reference, record.SourceName, record.TargetName, record.Currency, record.AmountFils, record.PostedAt, "credit"})
		return
	}
	if record.owner != record.targetOwner {
		record.TargetID = ""
	}
	writeJSON(w, http.StatusOK, record.transferRecord)
}

func transferError(w http.ResponseWriter, operation string, err error) {
	switch {
	case errors.Is(err, sql.ErrNoRows):
		apiFieldError(w, http.StatusNotFound, "Transfer or account not found.", "transfer_unavailable")
	case errors.Is(err, errTransferFunds):
		apiFieldError(w, http.StatusConflict, errTransferFunds.Error(), "insufficient_funds")
	case errors.Is(err, errTransferLimit):
		apiFieldError(w, http.StatusConflict, errTransferLimit.Error(), "destination_limit")
	case errors.Is(err, errTransferExpired):
		apiFieldError(w, http.StatusConflict, errTransferExpired.Error(), "quote_expired")
	default:
		storeError(w, operation, err)
	}
}

func dubaiTimestamp(seconds int64) string {
	return time.Unix(seconds, 0).In(dubaiTime).Format(time.RFC3339)
}
