package subscription

import (
	"errors"
	"testing"
	"time"
)

func admittedPurchase(t *testing.T) Purchase {
	t.Helper()
	p, err := NewPurchase("sub-a", "business-a", 7, "basic-3m", true, PolicyGates{MonthActivation: true, Refund: true})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func captureFor(p Purchase) VerifiedCapture {
	return VerifiedCapture{PurchaseID: p.ID, AmountRial: p.Offer.PriceRial, Reference: "gateway-a", PaidAt: time.Date(2026, 11, 14, 12, 30, 0, 0, time.UTC)}
}

func paidPurchase(t *testing.T) Purchase {
	t.Helper()
	p := admittedPurchase(t)
	p, changed, err := p.ConfirmCapture(captureFor(p))
	if err != nil || !changed {
		t.Fatalf("confirm fixture: %v, %v", changed, err)
	}
	return p
}

func paidCampaignPurchase(t *testing.T) Purchase {
	t.Helper()
	at := time.Date(2026, 11, 14, 12, 30, 0, 0, time.UTC)
	campaign := CampaignSnapshot{ID: "launch", TermsVersion: "terms-v1", Cohort: "eligible-pilot", StartsAt: at.Add(-time.Hour), EndsAt: at.Add(time.Hour), QuotedAt: at}
	p, err := NewCampaignPurchase("sub-a", "business-a", 7, "basic-3m", true, PolicyGates{MonthActivation: true, Refund: true, Campaign: true}, true, campaign)
	if err != nil {
		t.Fatal(err)
	}
	p, changed, err := p.ConfirmCapture(captureFor(p))
	if err != nil || !changed {
		t.Fatalf("campaign capture fixture: %v, %v", changed, err)
	}
	return p
}

func TestNewSalesRequireExplicitRuntimeAndPolicyApproval(t *testing.T) {
	for _, tc := range []struct {
		name    string
		enabled bool
		policy  PolicyGates
		want    error
	}{
		{"defaults", false, PolicyGates{}, ErrDisabled},
		{"sales switch alone", true, PolicyGates{}, ErrPolicyPending},
		{"month terms alone", true, PolicyGates{MonthActivation: true}, ErrPolicyPending},
		{"refund terms alone", true, PolicyGates{Refund: true}, ErrPolicyPending},
		{"switch off after approval", false, PolicyGates{MonthActivation: true, Refund: true}, ErrDisabled},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewPurchase("sub-a", "business-a", 7, "basic-1m", tc.enabled, tc.policy)
			if !errors.Is(err, tc.want) {
				t.Fatalf("sales admitted: %v", err)
			}
		})
	}
	if got := (PolicyGates{}).Pending(); len(got) != 8 {
		t.Fatalf("default policy approved a proposed topic: %v", got)
	}
	if (PolicyGates{MonthActivation: true, Refund: true}).Approved(Gate("unknown")) {
		t.Fatal("unknown policy implicitly approved")
	}
	for _, tc := range []struct {
		id, business string
		provider     int64
		offer        string
		want         error
	}{
		{"", "business-a", 7, "basic-1m", ErrPurchase},
		{"sub-a", "", 7, "basic-1m", ErrPurchase},
		{"sub-a", "business-a", 0, "basic-1m", ErrPurchase},
		{"sub-a", "business-a", 7, "pro-1m", ErrOffer},
		{"sub-a", "business-a", 7, "basic-2m", ErrOffer},
	} {
		if _, err := NewPurchase(tc.id, tc.business, tc.provider, tc.offer, true, PolicyGates{MonthActivation: true, Refund: true}); !errors.Is(err, tc.want) {
			t.Fatalf("invalid purchase admitted: %+v: %v", tc, err)
		}
	}
}

func TestVerifiedCaptureRecoversUnknownAndReplaysWithoutNewEffects(t *testing.T) {
	original := admittedPurchase(t)
	unknown, err := original.RequireReview()
	if err != nil || unknown.State != PaymentReview || original.State != AwaitingPayment {
		t.Fatalf("unknown became failure or mutated original: %+v, %v", unknown, err)
	}
	// Confirmation deliberately takes no runtime switch: turning sales off
	// cannot strand an existing, authenticated and verified paid obligation.
	paid, changed, err := unknown.ConfirmCapture(captureFor(unknown))
	if err != nil || !changed || paid.State != PurchasePaid || paid.Reference != "gateway-a" {
		t.Fatalf("verified recovery failed: %+v, %v, %v", paid, changed, err)
	}
	replay := captureFor(paid)
	replay.PaidAt = replay.PaidAt.Add(time.Hour)
	again, changed, err := paid.ConfirmCapture(replay)
	if err != nil || changed || again != paid {
		t.Fatalf("replay created another effect or changed first evidence: %+v, %v, %v", again, changed, err)
	}
	if got, err := paid.ConfirmFailure(paid.ID); !errors.Is(err, ErrState) || got != paid {
		t.Fatalf("failure erased paid evidence: %+v, %v", got, err)
	}
	if _, err := paid.RequireReview(); !errors.Is(err, ErrState) {
		t.Fatalf("paid regressed to review: %v", err)
	}
}

func TestCaptureMismatchCannotMutateInvoiceOrIssueBenefits(t *testing.T) {
	p := admittedPurchase(t)
	for _, tc := range []struct {
		name   string
		mutate func(*VerifiedCapture)
	}{
		{"different invoice", func(c *VerifiedCapture) { c.PurchaseID = "sub-b" }},
		{"different amount", func(c *VerifiedCapture) { c.AmountRial++ }},
		{"missing reference", func(c *VerifiedCapture) { c.Reference = "" }},
		{"missing payment time", func(c *VerifiedCapture) { c.PaidAt = time.Time{} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := captureFor(p)
			tc.mutate(&c)
			got, changed, err := p.ConfirmCapture(c)
			if !errors.Is(err, ErrCapture) || changed || got != p {
				t.Fatalf("mismatched capture accepted: %+v, %v, %v", got, changed, err)
			}
		})
	}
	if _, err := p.DecideBenefits(Qualification{FirstVerifiedBasicPurchase: true}, PolicyGates{Campaign: true, Refund: true}); !errors.Is(err, ErrState) {
		t.Fatalf("unpaid invoice issued benefit: %v", err)
	}
	paid := paidPurchase(t)
	conflict := captureFor(paid)
	conflict.Reference = "gateway-b"
	if _, changed, err := paid.ConfirmCapture(conflict); !errors.Is(err, ErrCapture) || changed {
		t.Fatalf("changed capture reference accepted: %v, %v", changed, err)
	}
	failed, err := p.ConfirmFailure(p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, changed, err := failed.ConfirmCapture(captureFor(failed)); !errors.Is(err, ErrState) || changed {
		t.Fatalf("terminal failed invoice silently reopened: %v, %v", changed, err)
	}
	p.Offer.PriceRial = 10
	if _, changed, err := p.ConfirmCapture(captureFor(p)); !errors.Is(err, ErrPurchase) || changed {
		t.Fatalf("tampered snapshot accepted: %v, %v", changed, err)
	}
}

func TestFirstQualifyingBenefitsAreSeparateAndNeverRecurring(t *testing.T) {
	p := paidCampaignPurchase(t)
	q := Qualification{FirstVerifiedBasicPurchase: true, ReferralValid: true, PartnerID: "partner-a", EligibleCollectedBaseRial: 9000000}
	ready := PolicyGates{Campaign: true, Commission: true, Refund: true}
	got, err := p.DecideBenefits(q, ready)
	if err != nil || got.CampaignBonus.State != BenefitReady || got.CampaignBonus.BonusMonths != 3 || got.Commission.State != BenefitReady || got.Commission.AmountRial != 8100000 || got.Commission.PartnerID != "partner-a" {
		t.Fatalf("wrong first qualifying benefits: %+v, %v", got, err)
	}
	got, err = p.DecideBenefits(q, PolicyGates{})
	if err != nil || got.CampaignBonus.State != BenefitPolicyPending || got.Commission.State != BenefitPolicyPending || got.CampaignBonus.BonusMonths != 0 || got.Commission.AmountRial != 0 {
		t.Fatalf("unapproved policy created money or consumed qualification: %+v, %v", got, err)
	}
	for _, tc := range []struct {
		name   string
		mutate func(*Qualification)
		bonus  BenefitState
		share  BenefitState
	}{
		{"invalid referral", func(q *Qualification) { q.ReferralValid = false }, BenefitReady, BenefitIneligible},
		{"missing partner", func(q *Qualification) { q.PartnerID = "" }, BenefitReady, BenefitIneligible},
		{"zero collected eligible base", func(q *Qualification) { q.EligibleCollectedBaseRial = 0 }, BenefitReady, BenefitIneligible},
	} {
		t.Run(tc.name, func(t *testing.T) {
			facts := q
			tc.mutate(&facts)
			got, err := p.DecideBenefits(facts, ready)
			if err != nil || got.CampaignBonus.State != tc.bonus || got.Commission.State != tc.share {
				t.Fatalf("wrong eligibility: %+v, %v", got, err)
			}
			if (tc.bonus == BenefitIneligible && got.CampaignBonus.BonusMonths != 0) || (tc.share == BenefitIneligible && got.Commission.AmountRial != 0) {
				t.Fatalf("ineligible benefit created money: %+v", got)
			}
		})
	}
	q.FirstVerifiedBasicPurchase = false
	if _, err := p.DecideBenefits(q, ready); !errors.Is(err, ErrQualification) {
		t.Fatalf("disclosed first-purchase grant silently dropped after conflicting qualification: %v", err)
	}
	plain := paidPurchase(t)
	got, err = plain.DecideBenefits(q, ready)
	if err != nil || got.CampaignBonus.State != BenefitIneligible || got.Commission.State != BenefitIneligible {
		t.Fatalf("renewal/post-refund purchase regained first qualification: %+v, %v", got, err)
	}
	q.FirstVerifiedBasicPurchase = true
	got, err = plain.DecideBenefits(q, ready)
	if err != nil || got.CampaignBonus.State != BenefitIneligible || got.CampaignBonus.BonusMonths != 0 {
		t.Fatalf("capture retroactively granted an undisclosed campaign bonus: %+v, %v", got, err)
	}
	for _, base := range []Rial{-1, p.CapturedRial + 10} {
		facts := q
		facts.EligibleCollectedBaseRial = base
		if _, err := p.DecideBenefits(facts, ready); !errors.Is(err, ErrAmount) {
			t.Fatalf("base exceeded captured amount or was negative: %s, %v", base, err)
		}
	}
}

func TestAccessIntervalUsesExactServerBoundaries(t *testing.T) {
	start := time.Date(2026, 11, 14, 12, 30, 0, 0, time.UTC)
	term := Term{StartsAt: start, EndsAt: start.Add(time.Hour), AnchorAt: start}
	for _, tc := range []struct {
		at   time.Time
		want bool
	}{{start.Add(-time.Nanosecond), false}, {start, true}, {start.Add(time.Hour - time.Nanosecond), true}, {start.Add(time.Hour), false}, {time.Time{}, false}} {
		if got := term.ActiveAt(tc.at); got != tc.want {
			t.Fatalf("wrong access at %s: %v", tc.at, got)
		}
	}
	for _, invalid := range []Term{{}, {StartsAt: start, EndsAt: start, AnchorAt: start}, {StartsAt: start, EndsAt: start.Add(time.Hour)}, {StartsAt: start, EndsAt: start.Add(time.Hour), AnchorAt: start.Add(time.Second)}} {
		if invalid.Valid() || invalid.ActiveAt(start) {
			t.Fatalf("invalid term granted access: %+v", invalid)
		}
	}
}
