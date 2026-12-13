package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
)

// The existing unique event key prevents duplicates. Deriving state from the
// history keeps saved SP-09 drafts compatible without a second source of truth.
var murabahaStages = [...]string{"created", "submitted", "verified", "supplier_purchased", "possession_recorded"}

var errInvalidDraftHistory = errors.New("invalid murabaha history")

type draftReader interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func readDraftDetail(ctx context.Context, db draftReader, owner, ref string) (draftDetail, error) {
	draft, err := scanDraft(db.QueryRowContext(ctx, selectDraft+` AND reference = ?`, owner, ref))
	if err != nil {
		return draftDetail{}, err
	}
	detail, valid := draftEstimate(draft)
	if !valid {
		return draftDetail{}, errors.New("invalid saved estimate")
	}
	// Use insertion order, not timestamps: consecutive demo actions can share a second.
	rows, err := db.QueryContext(ctx, `SELECT kind, occurred_at FROM murabaha_draft_events
		WHERE customer_id = ? AND reference = ? ORDER BY rowid`, owner, ref)
	if err != nil {
		return draftDetail{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var event draftEvent
		var occurred int64
		if err := rows.Scan(&event.Kind, &occurred); err != nil {
			return draftDetail{}, err
		}
		i := len(detail.Events)
		if i >= len(murabahaStages) || event.Kind != murabahaStages[i] {
			return draftDetail{}, errInvalidDraftHistory
		}
		event.OccurredAt = dubaiTimestamp(occurred)
		detail.Events = append(detail.Events, event)
		if i != 0 {
			detail.Status = event.Kind
		}
	}
	if err := rows.Err(); err != nil {
		return draftDetail{}, err
	}
	if len(detail.Events) == 0 {
		return draftDetail{}, errInvalidDraftHistory
	}
	return detail, nil
}

func (a *customerAPI) advanceMurabaha(w http.ResponseWriter, r *http.Request, user customer) {
	var input struct {
		Action string `json:"action"`
	}
	if !readDemoJSON(w, r, &input) {
		return
	}
	switch input.Action {
	case "submitted", "verified", "supplier_purchased", "possession_recorded":
	default:
		apiFieldError(w, http.StatusBadRequest, "Choose a valid application action.", "invalid_application_action")
		return
	}

	ctx, ref := r.Context(), r.PathValue("reference")
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		storeError(w, "begin murabaha transition", err)
		return
	}
	defer tx.Rollback()
	detail, err := readDraftDetail(ctx, tx, user.ID, ref)
	if errors.Is(err, sql.ErrNoRows) {
		apiFieldError(w, http.StatusNotFound, "Draft not found.", "draft_missing")
		return
	}
	if err != nil {
		storeError(w, "read murabaha workflow", err)
		return
	}

	// This stand serializes writes on one SQLite connection. Read and append in
	// the same transaction so a concurrent request must see the committed result.
	next := len(detail.Events)
	if next >= len(murabahaStages) || input.Action != murabahaStages[next] {
		apiFieldError(w, http.StatusConflict, "This action is already recorded or is not the next step.", "application_action_conflict")
		return
	}
	clock := a.now()
	now := clock.Unix()
	if _, err := tx.ExecContext(ctx, `INSERT INTO murabaha_draft_events
		(customer_id, reference, kind, occurred_at) VALUES (?, ?, ?, ?)`, user.ID, ref, input.Action, now); err != nil {
		storeError(w, "record murabaha action", err)
		return
	}
	detail.Events = append(detail.Events, draftEvent{Kind: input.Action, OccurredAt: dubaiTimestamp(now)})
	detail.Status = input.Action
	if input.Action == "possession_recorded" {
		if _, err := issueOffer(ctx, tx, user.ID, detail, 1, clock); err != nil {
			storeError(w, "issue initial firm offer", err)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		storeError(w, "commit murabaha action", err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}
