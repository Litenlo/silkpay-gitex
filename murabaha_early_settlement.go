package main

type earlySettlementEstimate struct {
	CalculatedAt          string `json:"calculatedAt"`
	Currency              string `json:"currency"`
	OfferVersion          int    `json:"offerVersion"`
	PreviouslySettledFils int64  `json:"previouslySettledFils"`
	OutstandingFils       int64  `json:"outstandingFils"`
}

// The settlement summary reconciles recorded events against the accepted schedule.
// The demo estimate is the unpaid schedule total, with no fee or rebate adjustment.
func estimateEarlySettlement(agreement murabahaAgreement, summary settlementSummary, calculatedAt int64) earlySettlementEstimate {
	return earlySettlementEstimate{
		CalculatedAt:          dubaiTimestamp(calculatedAt),
		Currency:              summary.Currency,
		OfferVersion:          agreement.OfferVersion,
		PreviouslySettledFils: summary.SettledFils,
		OutstandingFils:       summary.RemainingFils,
	}
}
