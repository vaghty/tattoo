package subscription

import (
	"errors"
	"regexp"
	"time"
)

const MaxCommercialPriceRial Rial = 10000000000
const DynamicCatalogueVersion = "dynamic-pro-v1"

var (
	ErrCommercialTerms      = errors.New("subscription.commercial_terms_invalid")
	ErrCommercialConflict   = errors.New("subscription.promotion_conflict")
	ErrCommercialQuoteStale = errors.New("subscription.quote_stale")
	commercialIdentifier    = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)
)

type CommercialOfferRevision struct {
	ID               string
	Revision         int64
	CatalogueVersion string
	Plan             Plan
	Months           int
	BasePrice        Rial
}

type CommercialPromotionKind string

const (
	CommercialFixedPrice  CommercialPromotionKind = "fixed_price"
	CommercialPercentBPS  CommercialPromotionKind = "percentage_bps"
	CommercialFixedAmount CommercialPromotionKind = "fixed_amount"
)

type CommercialAudience string

const (
	CommercialAll      CommercialAudience = "all"
	CommercialNew      CommercialAudience = "new"
	CommercialExisting CommercialAudience = "existing"
)

// Limits use 0 for unlimited, with used counts supplied from locked DB state.
// Published schedules are start-inclusive/end-exclusive. End must be explicit.
type CommercialPromotion struct {
	ID            string
	Revision      int64
	OfferID       string
	OfferRevision int64
	Published     bool
	StartsAt      time.Time
	EndsAt        time.Time
	Kind          CommercialPromotionKind
	AmountRial    Rial
	BasisPoints   int64
	Audience      CommercialAudience
	TotalLimit    int64
	AccountLimit  int64
}
type CommercialEligibility struct {
	// Callers must supply authoritative account/usage evidence; anonymous catalogue
	// projections cannot guess account-specific or capacity-limited effective prices.
	Known       bool
	Existing    bool
	TotalUsed   int64
	AccountUsed int64
}
type CommercialQuote struct {
	OfferID           string
	OfferRevision     int64
	CatalogueVersion  string
	Plan              Plan
	Months            int
	BasePrice         Rial
	Discount          Rial
	Payable           Rial
	PromotionID       string
	PromotionRevision int64
}

func commercialID(s string) bool { return commercialIdentifier.MatchString(s) }
func validCommercialFloor(floor Rial) bool {
	return floor > 0 && floor <= MaxCommercialPriceRial && floor%10 == 0
}
func validCommercialPrice(price, floor Rial) bool {
	return validCommercialFloor(floor) && price >= floor && price <= MaxCommercialPriceRial && price%10 == 0
}
func (o CommercialOfferRevision) Validate(floor Rial) error {
	if !commercialID(o.ID) || o.CatalogueVersion != DynamicCatalogueVersion || o.Revision < 1 || o.Plan != Pro || o.Months < 1 || o.Months > MaxMonthsPerPurchase || !validCommercialPrice(o.BasePrice, floor) {
		return ErrCommercialTerms
	}
	return nil
}
func validCommercialTime(t time.Time) bool { return !t.IsZero() && t.Year() >= 1 && t.Year() <= 9999 }
func (p CommercialPromotion) effectivePrice(o CommercialOfferRevision, floor Rial) (Rial, error) {
	if err := o.Validate(floor); err != nil {
		return 0, err
	}
	if !commercialID(p.ID) || p.Revision < 1 || p.OfferID != o.ID || p.OfferRevision != o.Revision || !validCommercialTime(p.StartsAt) || !validCommercialTime(p.EndsAt) || !p.EndsAt.After(p.StartsAt) || p.TotalLimit < 0 || p.AccountLimit < 0 || (p.TotalLimit > 0 && p.AccountLimit > p.TotalLimit) {
		return 0, ErrCommercialTerms
	}
	if p.Audience != CommercialAll && p.Audience != CommercialNew && p.Audience != CommercialExisting {
		return 0, ErrCommercialTerms
	}
	var price Rial
	switch p.Kind {
	case CommercialFixedPrice:
		if p.BasisPoints != 0 {
			return 0, ErrCommercialTerms
		}
		price = p.AmountRial
	case CommercialFixedAmount:
		if p.BasisPoints != 0 || p.AmountRial <= 0 || p.AmountRial%10 != 0 || p.AmountRial >= o.BasePrice {
			return 0, ErrCommercialTerms
		}
		price = o.BasePrice - p.AmountRial
	case CommercialPercentBPS:
		if p.AmountRial != 0 || p.BasisPoints <= 0 || p.BasisPoints >= 10000 {
			return 0, ErrCommercialTerms
		}
		// Round the final payable price half-up to whole Toman. Max bounded
		// product is 1e9 Toman*10000 = 1e13, far below int64 overflow.
		price = Rial((int64(o.BasePrice/10)*(10000-p.BasisPoints)+5000)/10000) * 10
	default:
		return 0, ErrCommercialTerms
	}
	if !validCommercialPrice(price, floor) || price >= o.BasePrice {
		return 0, ErrCommercialTerms
	}
	return price, nil
}
func (p CommercialPromotion) Validate(o CommercialOfferRevision, floor Rial) error {
	_, e := p.effectivePrice(o, floor)
	return e
}

// All proposed published intervals for the exact offer revision must not overlap,
// including different audiences. No order-dependent or implicit promotion stacking.
func ValidateCommercialSchedule(o CommercialOfferRevision, promos []CommercialPromotion, floor Rial) error {
	if err := o.Validate(floor); err != nil {
		return err
	}
	for i, p := range promos {
		if err := p.Validate(o, floor); err != nil {
			return err
		}
		for j := 0; j < i; j++ {
			q := promos[j]
			if p.ID == q.ID && p.Revision == q.Revision {
				return ErrCommercialConflict
			}
			if p.Published && q.Published && p.StartsAt.Before(q.EndsAt) && q.StartsAt.Before(p.EndsAt) {
				return ErrCommercialConflict
			}
		}
	}
	return nil
}

// At most one published currently effective promotion; candidate eligibility counts
// are inputs only, not a reservation. The DB caller must atomically recheck/lock and
// persist the quote with the actual order and payment before committing admission.
func ResolveCommercialQuote(o CommercialOfferRevision, promos []CommercialPromotion, at time.Time, e CommercialEligibility, floor Rial) (CommercialQuote, error) {
	if err := o.Validate(floor); err != nil {
		return CommercialQuote{}, err
	}
	if !validCommercialTime(at) || e.TotalUsed < 0 || e.AccountUsed < 0 || e.AccountUsed > e.TotalUsed || (!e.Known && (e.Existing || e.TotalUsed != 0 || e.AccountUsed != 0)) {
		return CommercialQuote{}, ErrCommercialTerms
	}
	q := CommercialQuote{OfferID: o.ID, OfferRevision: o.Revision, CatalogueVersion: o.CatalogueVersion, Plan: o.Plan, Months: o.Months, BasePrice: o.BasePrice, Payable: o.BasePrice}
	if err := ValidateCommercialSchedule(o, promos, floor); err != nil {
		return CommercialQuote{}, err
	}
	for _, p := range promos {
		if !p.Published || at.Before(p.StartsAt) || !at.Before(p.EndsAt) {
			continue
		}
		if !e.Known && (p.Audience != CommercialAll || p.TotalLimit > 0 || p.AccountLimit > 0) {
			continue
		}
		if (p.Audience == CommercialNew && e.Existing) || (p.Audience == CommercialExisting && !e.Existing) || (p.TotalLimit > 0 && e.TotalUsed >= p.TotalLimit) || (p.AccountLimit > 0 && e.AccountUsed >= p.AccountLimit) {
			continue
		}
		price, err := p.effectivePrice(o, floor)
		if err != nil {
			return CommercialQuote{}, err
		}
		q.Payable, q.Discount = price, o.BasePrice-price
		q.PromotionID, q.PromotionRevision = p.ID, p.Revision
	}
	return q, nil
}

// Compare the entire immutable commercial identity and exact financial terms;
// caller must recalculate current at the locked admission time. Receipt replay
// is not routed through this comparison; recovery uses the stored snapshot.
func (q CommercialQuote) RequireCurrent(current CommercialQuote) error {
	if q != current {
		return ErrCommercialQuoteStale
	}
	return nil
}

type CommercialAnnualComparison struct {
	AnnualizedMonthlyRial Rial
	SavingsRial           Rial
	DiscountPercent       int64
	MonthlyEquivalentRial Rial
}

// Compare a 12-month effective quote against a current 1-month effective quote.
// Percent conservatively floors; monthly equivalent rounded half-up to Toman.
// Savings never negative, and no fabricated saving is displayed when annual is pricier.
func AnnualComparison(monthly, annual CommercialQuote, floor Rial) (CommercialAnnualComparison, error) {
	if monthly.Plan != Pro || annual.Plan != Pro || monthly.Months != 1 || annual.Months != 12 || !validCommercialPrice(monthly.Payable, floor) || !validCommercialPrice(annual.Payable, floor) {
		return CommercialAnnualComparison{}, ErrCommercialTerms
	}
	reference := monthly.Payable * 12
	out := CommercialAnnualComparison{AnnualizedMonthlyRial: reference, MonthlyEquivalentRial: Rial((int64(annual.Payable/10)+6)/12) * 10}
	if annual.Payable < reference {
		out.SavingsRial = reference - annual.Payable
		out.DiscountPercent = int64(out.SavingsRial) * 100 / int64(reference)
	}
	return out, nil
}
