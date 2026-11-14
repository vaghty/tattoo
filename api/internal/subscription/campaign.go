package subscription

import "time"

// CampaignSnapshot freezes the approved campaign disclosed before payment.
// Its dates/cohort/version come from authoritative policy and eligibility data,
// never client JSON. No currently configured campaign is implied by this type.
type CampaignSnapshot struct {
	ID           string    `json:"id"`
	TermsVersion string    `json:"terms_version"`
	Cohort       string    `json:"cohort"`
	StartsAt     time.Time `json:"starts_at"`
	EndsAt       time.Time `json:"ends_at"`
	QuotedAt     time.Time `json:"quoted_at"`
}

func (c CampaignSnapshot) valid() bool {
	return validID(c.ID) && validID(c.TermsVersion) && validID(c.Cohort) &&
		!c.StartsAt.IsZero() && !c.EndsAt.IsZero() && !c.QuotedAt.IsZero() &&
		c.EndsAt.After(c.StartsAt) && !c.QuotedAt.Before(c.StartsAt) && c.QuotedAt.Before(c.EndsAt)
}

// NewCampaignPurchase requires approved terms, an eligible first-purchase
// reservation and the exact campaign disclosure before funds are requested.
// NewPurchase alone always grants zero bonus months. Capture never adds a
// campaign retroactively. The adapter must serialize/reserve first eligibility
// and prevent competing payable orders from promising the same first grant.
func NewCampaignPurchase(id, businessID string, providerID int64, offerID string, salesEnabled bool, policy PolicyGates, firstPurchaseEligible bool, campaign CampaignSnapshot) (Purchase, error) {
	if !policy.Campaign {
		return Purchase{}, ErrPolicyPending
	}
	if !firstPurchaseEligible || !campaign.valid() {
		return Purchase{}, ErrQualification
	}
	p, err := NewPurchase(id, businessID, providerID, offerID, salesEnabled, policy)
	if err != nil {
		return Purchase{}, err
	}
	p.GrantedBonusMonths = p.Offer.PotentialFirstPurchaseBonusMonths
	p.Campaign = campaign
	return p, nil
}
