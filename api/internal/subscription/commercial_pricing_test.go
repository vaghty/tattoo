package subscription

import (
	"errors"
	"math"
	"testing"
	"time"
)

func commercialFixture() (CommercialOfferRevision, CommercialPromotion, time.Time) {
	at := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	o := CommercialOfferRevision{ID: "annual", Revision: 1, CatalogueVersion: DynamicCatalogueVersion, Plan: Pro, Months: 12, BasePrice: 60000000}
	p := CommercialPromotion{ID: "promo", Revision: 1, OfferID: o.ID, OfferRevision: o.Revision, Published: true, StartsAt: at, EndsAt: at.Add(time.Hour), Kind: CommercialFixedPrice, AmountRial: 3000000, Audience: CommercialAll}
	return o, p, at
}
func TestCommercialOfferValidation(t *testing.T) {
	o, _, _ := commercialFixture()
	if e := o.Validate(10); e != nil {
		t.Fatal(e)
	}
	for _, months := range []int{1, 2, 3, 6, 9, 12, 24} {
		v := o
		v.Months = months
		if e := v.Validate(10); e != nil {
			t.Errorf("months %d: %v", months, e)
		}
	}
	for _, m := range []func(*CommercialOfferRevision){func(v *CommercialOfferRevision) { v.Plan = Basic }, func(v *CommercialOfferRevision) { v.Months = 0 }, func(v *CommercialOfferRevision) { v.Months = 25 }, func(v *CommercialOfferRevision) { v.BasePrice = 11 }, func(v *CommercialOfferRevision) { v.BasePrice = MaxCommercialPriceRial + 10 }, func(v *CommercialOfferRevision) { v.BasePrice = math.MaxInt64 }, func(v *CommercialOfferRevision) { v.CatalogueVersion = ProCatalogueVersion }, func(v *CommercialOfferRevision) { v.ID = "bad id" }, func(v *CommercialOfferRevision) { v.Revision = 0 }} {
		v := o
		m(&v)
		if !errors.Is(v.Validate(10), ErrCommercialTerms) {
			t.Errorf("accepted %#v", v)
		}
	}
	for _, floor := range []Rial{0, -10, 11, MaxCommercialPriceRial + 10, 60000010} {
		if !errors.Is(o.Validate(floor), ErrCommercialTerms) {
			t.Errorf("accepted floor %d", floor)
		}
	}
}
func TestCommercialPromotionMethods(t *testing.T) {
	for _, tc := range []struct {
		name    string
		kind    CommercialPromotionKind
		amount  Rial
		bps     int64
		want    Rial
		invalid bool
	}{
		{"fixed", CommercialFixedPrice, 3000000, 0, 3000000, false},
		{"fixed amount", CommercialFixedAmount, 57000000, 0, 3000000, false},
		{"bps", CommercialPercentBPS, 0, 9500, 3000000, false},
		{"zero payable", CommercialFixedPrice, 0, 0, 0, true},
		{"negative", CommercialFixedAmount, -10, 0, 0, true},
		{"all off", CommercialPercentBPS, 0, 10000, 0, true},
		{"overflow", CommercialPercentBPS, 0, math.MaxInt64, 0, true},
		{"conflicting fields", CommercialPercentBPS, 10, 5000, 0, true},
		{"fractional toman", CommercialFixedPrice, 3000001, 0, 0, true},
		{"no discount", CommercialFixedPrice, 60000000, 0, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o, p, at := commercialFixture()
			p.Kind, p.AmountRial, p.BasisPoints = tc.kind, tc.amount, tc.bps
			q, e := ResolveCommercialQuote(o, []CommercialPromotion{p}, at, CommercialEligibility{Known: true}, 10)
			if tc.invalid {
				if !errors.Is(e, ErrCommercialTerms) {
					t.Fatalf("error %v", e)
				}
				return
			}
			if e != nil || q.Payable != tc.want || q.Discount != o.BasePrice-tc.want || q.PromotionID != p.ID {
				t.Fatalf("quote %#v error %v", q, e)
			}
		})
	}
	o, p, at := commercialFixture()
	o.BasePrice = 1010
	p.Kind, p.AmountRial, p.BasisPoints = CommercialPercentBPS, 0, 5000
	q, e := ResolveCommercialQuote(o, []CommercialPromotion{p}, at, CommercialEligibility{Known: true}, 10)
	if e != nil || q.Payable != 510 {
		t.Fatalf("half-up: %#v %v", q, e)
	}
	o.BasePrice = MaxCommercialPriceRial
	p.BasisPoints = 1
	q, e = ResolveCommercialQuote(o, []CommercialPromotion{p}, at, CommercialEligibility{Known: true}, 10)
	if e != nil || q.Payable != 9999000000 {
		t.Fatalf("upper bound: %#v %v", q, e)
	}
}
func TestCommercialPromotionWindowAndCapacity(t *testing.T) {
	o, p, at := commercialFixture()
	p.TotalLimit, p.AccountLimit = 2, 1
	p.Audience = CommercialNew
	for _, tc := range []struct {
		name        string
		at          time.Time
		eligibility CommercialEligibility
		discounted  bool
	}{
		{"before", at.Add(-time.Nanosecond), CommercialEligibility{Known: true}, false},
		{"start", at, CommercialEligibility{Known: true}, true},
		{"end", p.EndsAt, CommercialEligibility{Known: true}, false},
		{"last instant", p.EndsAt.Add(-time.Nanosecond), CommercialEligibility{Known: true}, true},
		{"another account", at, CommercialEligibility{Known: true, TotalUsed: 1}, true},
		{"account full", at, CommercialEligibility{Known: true, TotalUsed: 1, AccountUsed: 1}, false},
		{"total full", at, CommercialEligibility{Known: true, TotalUsed: 2}, false},
		{"existing", at, CommercialEligibility{Known: true, Existing: true}, false},
		{"unknown", at, CommercialEligibility{}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q, e := ResolveCommercialQuote(o, []CommercialPromotion{p}, tc.at, tc.eligibility, 10)
			if e != nil || (q.Payable < o.BasePrice) != tc.discounted {
				t.Fatalf("%#v %v", q, e)
			}
		})
	}
	p.Audience = CommercialExisting
	q, e := ResolveCommercialQuote(o, []CommercialPromotion{p}, at, CommercialEligibility{Known: true, Existing: true}, 10)
	if e != nil || q.Payable != 3000000 {
		t.Fatalf("%#v %v", q, e)
	}
	p.Published = false
	q, e = ResolveCommercialQuote(o, []CommercialPromotion{p}, at, CommercialEligibility{Known: true, Existing: true}, 10)
	if e != nil || q.Payable != o.BasePrice {
		t.Fatalf("draft: %#v %v", q, e)
	}
	p.Published = true
	p.StartsAt = at.In(time.FixedZone("Tehran", 12600))
	q, e = ResolveCommercialQuote(o, []CommercialPromotion{p}, at, CommercialEligibility{Known: true, Existing: true}, 10)
	if e != nil || q.Payable != 3000000 {
		t.Fatalf("timezone: %#v %v", q, e)
	}
	if _, e = ResolveCommercialQuote(o, []CommercialPromotion{p}, at, CommercialEligibility{Existing: true}, 10); !errors.Is(e, ErrCommercialTerms) {
		t.Fatal("accepted unknown account evidence")
	}
}
func TestCommercialOverlapDeterministic(t *testing.T) {
	o, p, at := commercialFixture()
	p2 := p
	p2.ID = "next"
	p2.StartsAt = p.EndsAt
	p2.EndsAt = p.EndsAt.Add(time.Hour)
	if e := ValidateCommercialSchedule(o, []CommercialPromotion{p, p2}, 10); e != nil {
		t.Fatal(e)
	}
	p2.StartsAt = p.EndsAt.Add(-time.Nanosecond)
	for _, ps := range [][]CommercialPromotion{{p, p2}, {p2, p}, {p, p}} {
		if _, e := ResolveCommercialQuote(o, ps, at, CommercialEligibility{}, 10); !errors.Is(e, ErrCommercialConflict) {
			t.Fatalf("expected conflict: %v", e)
		}
	}
}
func TestCommercialStaleQuoteAndAnnualComparison(t *testing.T) {
	o, p, at := commercialFixture()
	q, e := ResolveCommercialQuote(o, []CommercialPromotion{p}, at, CommercialEligibility{}, 10)
	if e != nil {
		t.Fatal(e)
	}
	if e = q.RequireCurrent(q); e != nil {
		t.Fatal(e)
	}
	expired, e := ResolveCommercialQuote(o, []CommercialPromotion{p}, p.EndsAt, CommercialEligibility{}, 10)
	if e != nil || !errors.Is(q.RequireCurrent(expired), ErrCommercialQuoteStale) {
		t.Fatalf("expired %v %v", expired, e)
	}
	different := q
	different.OfferRevision++
	if !errors.Is(q.RequireCurrent(different), ErrCommercialQuoteStale) {
		t.Fatal("same price new revision accepted")
	}
	monthly := CommercialQuote{Plan: Pro, Months: 1, Payable: 9900000}
	annual := CommercialQuote{Plan: Pro, Months: 12, Payable: 60000000}
	c, e := AnnualComparison(monthly, annual, 10)
	if e != nil || c.AnnualizedMonthlyRial != 118800000 || c.SavingsRial != 58800000 || c.DiscountPercent != 49 || c.MonthlyEquivalentRial != 5000000 {
		t.Fatalf("%#v %v", c, e)
	}
	monthly.Payable = MaxCommercialPriceRial
	annual.Payable = 10
	if c, e = AnnualComparison(monthly, annual, 10); e != nil || c.DiscountPercent != 99 {
		t.Fatalf("large %#v %v", c, e)
	}
}
