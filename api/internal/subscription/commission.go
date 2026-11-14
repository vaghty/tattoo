package subscription

// CommissionRefundAdjustment is cumulative arithmetic evidence, not permission
// to debit an agent, reverse a payout, or act before refund/recovery approval.
type CommissionRefundAdjustment struct {
	RemainingCommissionRial Rial `json:"remaining_commission_rial"`
	CumulativeReversalRial  Rial `json:"cumulative_reversal_rial"`
	AdditionalReversalRial  Rial `json:"additional_reversal_rial"`
}

// AdjustCommissionForRefund recalculates entitlement from the remaining eligible
// collected base. Rounding each refund independently would accumulate errors.
// The caller supplies authoritative cumulative eligible refunds (tax excluded),
// persists monotonic refund totals and records each incremental effect once.
func AdjustCommissionForRefund(originalEligibleBase, cumulativeEligibleRefund, alreadyReversed Rial) (CommissionRefundAdjustment, error) {
	if originalEligibleBase < 0 || cumulativeEligibleRefund < 0 || cumulativeEligibleRefund > originalEligibleBase || alreadyReversed < 0 || alreadyReversed%10 != 0 {
		return CommissionRefundAdjustment{}, ErrAmount
	}
	original, err := FirstSubscriptionCommission(originalEligibleBase)
	if err != nil {
		return CommissionRefundAdjustment{}, err
	}
	remaining, err := FirstSubscriptionCommission(originalEligibleBase - cumulativeEligibleRefund)
	if err != nil {
		return CommissionRefundAdjustment{}, err
	}
	target := original - remaining
	if alreadyReversed > target {
		return CommissionRefundAdjustment{}, ErrAmount
	}
	return CommissionRefundAdjustment{RemainingCommissionRial: remaining, CumulativeReversalRial: target, AdditionalReversalRial: target - alreadyReversed}, nil
}
