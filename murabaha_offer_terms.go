package main

import (
	"errors"
	"time"
)

type offerInstallment struct {
	Sequence   int    `json:"sequence"`
	DueDate    string `json:"dueDate"`
	AmountFils int64  `json:"amountFils"`
}

type offerSnapshot struct {
	Version      int                `json:"offerVersion"`
	AssetID      string             `json:"assetId"`
	AssetName    string             `json:"assetName"`
	PossessionAt string             `json:"possessionAt"`
	Currency     string             `json:"currency"`
	CostFils     int64              `json:"costFils"`
	ExpenseFils  int64              `json:"permittedExpenseFils"`
	MarkupFils   int64              `json:"markupFils"`
	TotalFils    int64              `json:"totalFils"`
	UpfrontFils  int64              `json:"upfrontFils"`
	StartDate    string             `json:"startDate"`
	Installments []offerInstallment `json:"installments"`
	IssuedAt     string             `json:"issuedAt"`
	ExpiresAt    string             `json:"expiresAt"`
}

type murabahaAgreement struct {
	Reference      string        `json:"reference"`
	DraftReference string        `json:"draftReference"`
	Status         string        `json:"status"`
	AcceptedAt     string        `json:"acceptedAt"`
	OfferVersion   int           `json:"offerVersion"`
	Offer          offerSnapshot `json:"offer"`
}

type agreementDetail struct {
	murabahaAgreement
	SettlementSummary       settlementSummary       `json:"settlementSummary"`
	EarlySettlementEstimate earlySettlementEstimate `json:"earlySettlementEstimate"`
}

func offerTerms(start time.Time, cost, expense, markup int64, count int) (int64, []offerInstallment, error) {
	invalid := errors.New("invalid firm offer terms")
	if cost <= 0 || expense < 0 || markup < 0 || cost > maxEstimateFils || expense > maxEstimateFils-cost || markup > maxEstimateFils-cost-expense || count < 1 || count > 120 {
		return 0, nil, invalid
	}
	total := cost + expense + markup
	if total < int64(count) {
		return 0, nil, invalid
	}
	start = start.In(dubaiTime)
	first := time.Date(start.Year(), start.Month(), 1, 0, 0, 0, 0, dubaiTime)
	schedule := make([]offerInstallment, count)
	for i := range schedule {
		target := first.AddDate(0, i+1, 0)
		lastDay := target.AddDate(0, 1, -1).Day()
		due := target.AddDate(0, 0, min(start.Day(), lastDay)-1)
		amount := total / int64(count)
		if int64(i) < total%int64(count) {
			amount++
		}
		schedule[i] = offerInstallment{i + 1, due.Format(time.DateOnly), amount}
	}
	return total, schedule, nil
}
