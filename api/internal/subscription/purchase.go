package subscription

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrPurchase      = errors.New("subscription.invalid_purchase")
	ErrCapture       = errors.New("subscription.capture_mismatch")
	ErrState         = errors.New("subscription.state_conflict")
	ErrQualification = errors.New("subscription.qualification_conflict")
)

type PurchaseState string

const (
	AwaitingPayment PurchaseState = "awaiting_payment"
	PaymentReview   PurchaseState = "review"
	PurchasePaid    PurchaseState = "paid"
	PurchaseFailed  PurchaseState = "failed"
)

// Purchase is an immutable-price invoice snapshot, owned by a provider business.
// Its state is independent of any entitlement, bonus or affiliate payout state.
type Purchase struct {
	ID                 string           `json:"id"`
	BusinessID         string           `json:"business_id"`
	ProviderID         int64            `json:"provider_id"`
	Offer              Offer            `json:"offer"`
	State              PurchaseState    `json:"state"`
	Reference          string           `json:"reference,omitempty"`
	PaidAt             time.Time        `json:"paid_at,omitempty"`
	CapturedRial       Rial             `json:"captured_rial"`
	GrantedBonusMonths int              `json:"granted_bonus_months"`
	Campaign           CampaignSnapshot `json:"campaign"`
}

func validID(s string) bool { return s != "" && strings.TrimSpace(s) == s }

func NewPurchase(id, businessID string, providerID int64, offerID string, salesEnabled bool, policy PolicyGates) (Purchase, error) {
	if err := policy.AdmitPurchase(salesEnabled); err != nil {
		return Purchase{}, err
	}
	if !validID(id) || !validID(businessID) || providerID < 1 {
		return Purchase{}, ErrPurchase
	}
	offer, err := OfferByID(offerID)
	if err != nil {
		return Purchase{}, err
	}
	return Purchase{ID: id, BusinessID: businessID, ProviderID: providerID, Offer: offer, State: AwaitingPayment}, nil
}

func (p Purchase) valid() bool { return ValidateOfferSnapshot(p.Offer) == nil && p.validState() }

// validState checks the common historical state independent of the catalogue.
// Only DB-backed dynamic order reading may call it after ValidateDynamicOrderTx.
func (p Purchase) validState() bool {
	if !validID(p.ID) || !validID(p.BusinessID) || p.ProviderID < 1 || p.Offer.PriceRial <= 0 {
		return false
	}
	if p.GrantedBonusMonths == 0 {
		if p.Campaign != (CampaignSnapshot{}) {
			return false
		}
	} else if p.GrantedBonusMonths != p.Offer.PotentialFirstPurchaseBonusMonths || !p.Campaign.valid() {
		return false
	}
	switch p.State {
	case AwaitingPayment, PaymentReview, PurchaseFailed:
		return p.Reference == "" && p.PaidAt.IsZero() && p.CapturedRial == 0
	case PurchasePaid:
		return validID(p.Reference) && !p.PaidAt.IsZero() && p.CapturedRial == p.Offer.PriceRial &&
			(p.GrantedBonusMonths == 0 || !p.PaidAt.Before(p.Campaign.QuotedAt))
	default:
		return false
	}
}

// VerifiedCapture must be produced by an authenticated gateway inquiry adapter,
// never by browser-return query parameters or client JSON. The adapter must bind
// its invoice/factor, amount and transaction reference to the expected payment.
type VerifiedCapture struct {
	PurchaseID string
	AmountRial Rial
	Reference  string
	PaidAt     time.Time
}

// ConfirmCapture records payment truth even while new sales are disabled. The
// bool is true only for a new confirmation; a replay cannot mint new benefits.
// Callers still need one DB transaction and unique references across purchases.
func (p Purchase) ConfirmCapture(c VerifiedCapture) (Purchase, bool, error) {
	if !p.valid() {
		return p, false, ErrPurchase
	}
	if c.PurchaseID != p.ID || c.AmountRial != p.Offer.PriceRial || !validID(c.Reference) || c.PaidAt.IsZero() {
		return p, false, ErrCapture
	}
	if p.GrantedBonusMonths > 0 && c.PaidAt.Before(p.Campaign.QuotedAt) {
		return p, false, ErrCapture
	}
	if p.State == PurchasePaid {
		if p.Reference != c.Reference {
			return p, false, ErrCapture
		}
		return p, false, nil
	}
	if p.State != AwaitingPayment && p.State != PaymentReview {
		return p, false, ErrState
	}
	p.State, p.Reference, p.PaidAt, p.CapturedRial = PurchasePaid, c.Reference, c.PaidAt, c.AmountRial
	return p, true, nil
}

// RequireReview preserves ambiguous external outcomes. It does not authorize a
// new gateway token or turn a timeout into a verified payment failure.
func (p Purchase) RequireReview() (Purchase, error) {
	if !p.valid() {
		return p, ErrPurchase
	}
	if p.State != AwaitingPayment && p.State != PaymentReview {
		return p, ErrState
	}
	p.State = PaymentReview
	return p, nil
}

// ConfirmFailure requires definitive gateway evidence supplied by the adapter.
// It cannot erase a payment already confirmed as paid.
func (p Purchase) ConfirmFailure(purchaseID string) (Purchase, error) {
	if !p.valid() {
		return p, ErrPurchase
	}
	if purchaseID != p.ID {
		return p, ErrCapture
	}
	if p.State != AwaitingPayment && p.State != PaymentReview && p.State != PurchaseFailed {
		return p, ErrState
	}
	p.State = PurchaseFailed
	return p, nil
}

type BenefitState string

const (
	BenefitIneligible    BenefitState = "ineligible"
	BenefitPolicyPending BenefitState = "pending_policy"
	BenefitReady         BenefitState = "ready"
)

type Benefit struct {
	State      BenefitState `json:"state"`
	AmountRial Rial         `json:"amount_rial"`
	PartnerID  string       `json:"partner_id,omitempty"`
}

// BonusBenefit is subscription duration, deliberately distinct from money.
type BonusBenefit struct {
	State       BenefitState `json:"state"`
	BonusMonths int          `json:"bonus_months"`
}

type Benefits struct {
	CampaignBonus BonusBenefit `json:"campaign_bonus"`
	Commission    Benefit      `json:"commission"`
}

// Qualification contains facts resolved under the provider/business DB lock.
// One first-verified-Basic-purchase identity must be consumed per business even
// when no valid referral/campaign exists and even after a refund. Later purchases
// cannot become the first purchase. Uniqueness and concurrent/retry handling are
// enforced by the integrating DB transaction, never by client-supplied facts.
// Campaign/referral validity includes approved dates, cohort and attribution.
type Qualification struct {
	FirstVerifiedBasicPurchase bool
	ReferralValid              bool
	PartnerID                  string
	EligibleCollectedBaseRial  Rial
}

// DecideBenefits produces intents only, never wallet credit or payout. Pending
// policy stays explicit so adapters cannot silently consume a once-only award
// as a zero amount while its rules remain unapproved.
func (p Purchase) DecideBenefits(q Qualification, policy PolicyGates) (Benefits, error) {
	result := Benefits{CampaignBonus: BonusBenefit{State: BenefitIneligible}, Commission: Benefit{State: BenefitIneligible}}
	if !p.valid() {
		return result, ErrPurchase
	}
	if p.State != PurchasePaid {
		return result, ErrState
	}
	if q.EligibleCollectedBaseRial < 0 || q.EligibleCollectedBaseRial > p.CapturedRial {
		return result, ErrAmount
	}
	if p.GrantedBonusMonths > 0 {
		if !q.FirstVerifiedBasicPurchase {
			// A paid order's disclosed first-purchase grant cannot silently be
			// dropped. Admission must reserve eligibility under the business
			// lock so concurrent checkouts cannot both promise the same bonus.
			return result, ErrQualification
		}
		if !policy.Campaign || !policy.Refund {
			result.CampaignBonus.State = BenefitPolicyPending
		} else {
			result.CampaignBonus = BonusBenefit{State: BenefitReady, BonusMonths: p.GrantedBonusMonths}
		}
	}
	if q.FirstVerifiedBasicPurchase && q.ReferralValid && validID(q.PartnerID) && q.EligibleCollectedBaseRial > 0 {
		if !policy.Commission || !policy.Refund {
			result.Commission.State = BenefitPolicyPending
		} else {
			amount, err := FirstSubscriptionCommission(q.EligibleCollectedBaseRial)
			if err != nil {
				return result, err
			}
			result.Commission = Benefit{State: BenefitReady, AmountRial: amount, PartnerID: q.PartnerID}
		}
	}
	return result, nil
}
