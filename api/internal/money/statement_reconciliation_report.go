package money

// Keep unmeasured discrepancies explicit. A zero would imply a comparison was
// performed over a verified window.
type statementComparisonReport struct {
	Status               string `json:"status"`
	MissingFromStatement *int64 `json:"missing_from_statement"`
	ExtraOnStatement     *int64 `json:"extra_on_statement"`
	Duplicates           *int64 `json:"duplicates"`
	Mismatches           *int64 `json:"mismatches"`
}

type statementReconciliationReport struct {
	Coverage            string                    `json:"coverage"`
	ObservationsPresent bool                      `json:"observations_present"`
	CoverageBlockers    []string                  `json:"coverage_blockers"`
	Collections         statementComparisonReport `json:"collections"`
	Outgoing            statementComparisonReport `json:"outgoing"`
}

func newStatementReconciliationReport(observationsPresent bool) statementReconciliationReport {
	// Migration 023 persists cursor position and local observation time, not
	// the pages, posting times, provenance or boundaries of a covered interval.
	// In particular, refresh resets its cursor on EOF, which cannot establish
	// completeness, freshness, or the provider's history retention.
	// Internal obligations also lack a persisted binding to the statement
	// account. Do not equate references across merchants, or immutable evidence
	// revisions with duplicate transactions. No reverse join is justified.
	unassessed := statementComparisonReport{Status: "not_assessed"}
	return statementReconciliationReport{
		Coverage:            "not_established",
		ObservationsPresent: observationsPresent,
		CoverageBlockers: []string{
			"authoritative_complete_posting_window_not_persisted",
			"merchant_account_binding_not_persisted",
			"posting_time_and_transaction_direction_not_persisted",
			"comparable_currency_and_amount_basis_not_established",
		},
		Collections: unassessed,
		Outgoing:    unassessed,
	}
}
