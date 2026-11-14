package subscription

import "errors"

var (
	ErrDisabled      = errors.New("subscription.sales_disabled")
	ErrPolicyPending = errors.New("subscription.policy_pending")
)

type Gate string

const (
	GateMonthActivation Gate = "month_activation_terms"
	GateCampaign        Gate = "campaign_window_cohort_bonus"
	GateRefund          Gate = "subscription_refund_bonus_reversal"
	GateCommission      Gate = "commission_base_tax_hold_payout_recovery"
	GateTransition      Gate = "existing_business_transition_grants"
	GateNegotiated      Gate = "negotiated_terms"
	GateAttachments     Gate = "attachment_retention"
	GateVisualRelease   Gate = "visual_release"
)

// PolicyGates records approved policy topics, independently of runtime switches.
// The zero value approves nothing. Proposed durations, campaign eligibility,
// payout cadence and refund/reversal terms cannot activate themselves.
type PolicyGates struct {
	MonthActivation bool `json:"month_activation"`
	Campaign        bool `json:"campaign"`
	Refund          bool `json:"refund"`
	Commission      bool `json:"commission"`
	Transition      bool `json:"transition"`
	Negotiated      bool `json:"negotiated"`
	Attachments     bool `json:"attachments"`
	VisualRelease   bool `json:"visual_release"`
}

func (p PolicyGates) Approved(gate Gate) bool {
	switch gate {
	case GateMonthActivation:
		return p.MonthActivation
	case GateCampaign:
		return p.Campaign
	case GateRefund:
		return p.Refund
	case GateCommission:
		return p.Commission
	case GateTransition:
		return p.Transition
	case GateNegotiated:
		return p.Negotiated
	case GateAttachments:
		return p.Attachments
	case GateVisualRelease:
		return p.VisualRelease
	default:
		return false
	}
}

func (p PolicyGates) Pending() []Gate {
	result := []Gate{}
	for _, gate := range []Gate{GateMonthActivation, GateCampaign, GateRefund, GateCommission, GateTransition, GateNegotiated, GateAttachments, GateVisualRelease} {
		if !p.Approved(gate) {
			result = append(result, gate)
		}
	}
	return result
}

// AdmitPurchase gates only new sales. Capture inquiry/recovery must continue
// after sales are disabled or approval is withdrawn, using the original invoice.
func (p PolicyGates) AdmitPurchase(salesEnabled bool) error {
	if !salesEnabled {
		return ErrDisabled
	}
	if !p.MonthActivation || !p.Refund {
		return ErrPolicyPending
	}
	return nil
}
