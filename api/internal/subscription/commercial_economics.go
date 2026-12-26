package subscription

import (
	"strconv"
	"time"
)

// MonthlyProSMSCredits is the existing per-Persian-month segment entitlement.
// A term estimate models full use; it does not allocate or guarantee credits.
const MonthlyProSMSCredits = 100

type CommercialEconomicsInput struct {
	Months      int                     `json:"paid_months"`
	BasePrice   Rial                    `json:"base_price_rial"`
	Kind        CommercialPromotionKind `json:"promotion_kind"`
	AmountRial  Rial                    `json:"amount_rial"`
	BasisPoints int64                   `json:"basis_points"`
}

type CommercialEconomicsCosts struct {
	// Costs are merchant-borne estimates, not actual expenses or retail prices.
	// nil means unknown, while an explicit gateway zero is a configured estimate.
	GatewayRial       *Rial
	SMSPerSegmentRial *Rial
}

type CommercialEconomicsScenario struct {
	CommissionRial                  Rial    `json:"commission_rial"`
	RemainingBeforeUnknownCostsRial string  `json:"remaining_before_unknown_costs_rial"`
	EstimatedContributionRial       *string `json:"estimated_contribution_rial"`
	MarginStatus                    string  `json:"margin_status"`
}

type CommercialEconomics struct {
	PaidMonths              int                         `json:"paid_months"`
	BasePriceRial           Rial                        `json:"base_price_rial"`
	DiscountRial            Rial                        `json:"discount_rial"`
	SalePriceRial           Rial                        `json:"sale_price_rial"`
	CommissionBasisPoints   int                         `json:"commission_basis_points"`
	MonthlyIncludedSegments int                         `json:"monthly_included_segments"`
	FullTermSegments        int                         `json:"full_term_segments"`
	GatewayCostRial         *Rial                       `json:"gateway_cost_rial"`
	SMSPerSegmentRial       *Rial                       `json:"sms_per_segment_rial"`
	SMSFullTermCostRial     *Rial                       `json:"sms_full_term_cost_rial"`
	UnknownCosts            []string                    `json:"unknown_costs"`
	Direct                  CommercialEconomicsScenario `json:"direct"`
	EligibleFirstSale       CommercialEconomicsScenario `json:"eligible_first_sale"`
}

// EstimateCommercialEconomics is a pure, hypothetical full-utilization
// calculation. Actual commission requires captured, attributed first-sale
// evidence; this function never determines eligibility or posts an accrual.
func EstimateCommercialEconomics(in CommercialEconomicsInput, floor Rial, costs CommercialEconomicsCosts) (out CommercialEconomics, err error) {
	offer := CommercialOfferRevision{ID: "preview", Revision: 1, CatalogueVersion: DynamicCatalogueVersion, Plan: Pro, Months: in.Months, BasePrice: in.BasePrice}
	if err = offer.Validate(floor); err != nil {
		return
	}
	payable := in.BasePrice
	if in.Kind == "" {
		if in.AmountRial != 0 || in.BasisPoints != 0 {
			return out, ErrCommercialTerms
		}
	} else {
		start := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
		p := CommercialPromotion{ID: "preview", Revision: 1, OfferID: offer.ID, OfferRevision: offer.Revision, StartsAt: start, EndsAt: start.Add(time.Hour), Kind: in.Kind, AmountRial: in.AmountRial, BasisPoints: in.BasisPoints, Audience: CommercialAll}
		payable, err = p.effectivePrice(offer, floor)
		if err != nil {
			return out, err
		}
	}
	if costs.GatewayRial != nil && (*costs.GatewayRial < 0 || *costs.GatewayRial > MaxCommercialPriceRial) {
		return out, ErrAmount
	}
	if costs.SMSPerSegmentRial != nil && (*costs.SMSPerSegmentRial <= 0 || *costs.SMSPerSegmentRial > MaxCommercialPriceRial) {
		return out, ErrAmount
	}
	out = CommercialEconomics{PaidMonths: in.Months, BasePriceRial: in.BasePrice, DiscountRial: in.BasePrice - payable, SalePriceRial: payable, CommissionBasisPoints: 9000, MonthlyIncludedSegments: MonthlyProSMSCredits, FullTermSegments: in.Months * MonthlyProSMSCredits, UnknownCosts: []string{}}
	// Copy inputs; callers cannot mutate the returned snapshot through their pointers.
	knownCosts := Rial(0)
	if costs.GatewayRial != nil {
		v := *costs.GatewayRial
		out.GatewayCostRial = &v
		knownCosts += v
	} else {
		out.UnknownCosts = append(out.UnknownCosts, "gateway")
	}
	if costs.SMSPerSegmentRial != nil {
		v := *costs.SMSPerSegmentRial
		out.SMSPerSegmentRial = &v
		total := Rial(out.FullTermSegments) * v
		out.SMSFullTermCostRial = &total
		knownCosts += total
	} else {
		out.UnknownCosts = append(out.UnknownCosts, "sms")
	}
	scenario := func(commission Rial) CommercialEconomicsScenario {
		remaining := payable - commission - knownCosts
		s := CommercialEconomicsScenario{CommissionRial: commission, RemainingBeforeUnknownCostsRial: strconv.FormatInt(int64(remaining), 10), MarginStatus: "indeterminate"}
		if remaining < 0 {
			s.MarginStatus = "negative"
		}
		if len(out.UnknownCosts) == 0 {
			s.EstimatedContributionRial = &s.RemainingBeforeUnknownCostsRial
			if remaining >= 0 {
				s.MarginStatus = "nonnegative"
			}
		}
		return s
	}
	commission, err := FirstSubscriptionCommission(payable)
	if err != nil {
		return CommercialEconomics{}, err
	}
	out.Direct = scenario(0)
	out.EligibleFirstSale = scenario(commission)
	return out, nil
}
