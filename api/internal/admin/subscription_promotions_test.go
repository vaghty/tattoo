package admin

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/subscription"
)

func TestCommercialPromotionLifecycle(t *testing.T) {
	s, sms := fixture(t)
	s.Finance = &money.Store{DB: s.DB}
	ctx := context.Background()
	p, _, _ := staffLogin(t, s, sms, "super_admin")
	g, _, _ := staffLogin(t, s, sms, "growth")
	reason := "Approved private fixture only"
	now := time.Now().UTC()
	id := "pro-" + strings.ToLower(identity.NewID("test"))
	base := CommercialOfferInput{ID: id, Action: "draft", Reason: reason, Draft: &CommercialDraftInput{PaidMonths: 12, PriceRial: subscription.Rial(60000000), Name: "آزمایشی", StartsAt: now.Add(-time.Hour)}}
	if _, e := s.ChangeCommercialOffer(ctx, p, identity.NewID("cmd"), "base", base); e != nil {
		t.Fatal(e)
	}
	if _, e := s.ChangeCommercialOffer(ctx, p, identity.NewID("cmd"), "base-publish", CommercialOfferInput{ID: id, Action: "publish", Version: 1, Revision: 1, Confirmed: true, Reason: reason}); e != nil {
		t.Fatal(e)
	}
	a := CommercialPromotionInput{ID: strings.ToLower(identity.NewID("promo")), OfferID: id, OfferRevision: 1, Action: "draft", Reason: reason, Draft: &CommercialPromotionDraft{Kind: subscription.CommercialFixedPrice, AmountRial: 3000000, Audience: subscription.CommercialAll, TotalLimit: 4, AccountLimit: 1, Label: "آزمایش", StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour)}}
	if _, e := s.ChangeCommercialPromotion(ctx, g, identity.NewID("cmd"), "denied", a); !errors.Is(e, ErrDenied) {
		t.Fatal(e)
	}
	if _, e := s.ChangeCommercialPromotion(ctx, p, identity.NewID("cmd"), "draft1", a); e != nil {
		t.Fatal(e)
	}
	b := a
	b.ID = strings.ToLower(identity.NewID("promo"))
	d := *a.Draft
	d.Kind = subscription.CommercialPercentBPS
	d.AmountRial = 0
	d.BasisPoints = 5000
	b.Draft = &d
	if _, e := s.ChangeCommercialPromotion(ctx, p, identity.NewID("cmd"), "draft2", b); e != nil {
		t.Fatal(e)
	}
	c := a
	c.ID = strings.ToLower(identity.NewID("promo"))
	d2 := *a.Draft
	d2.Kind = subscription.CommercialFixedAmount
	d2.AmountRial = 10000000
	d2.StartsAt = now.Add(3 * time.Hour)
	d2.EndsAt = now.Add(4 * time.Hour)
	c.Draft = &d2
	if _, e := s.ChangeCommercialPromotion(ctx, p, identity.NewID("cmd"), "draft3", c); e != nil {
		t.Fatal(e)
	}
	var amount int64
	if e := s.DB.QueryRow(ctx, `SELECT payable_rial FROM subscription_commercial_promotion_revisions WHERE promotion_id=$1`, c.ID).Scan(&amount); e != nil || amount != 50000000 {
		t.Fatal(amount, e)
	}
	invalid := c
	bad := *c.Draft
	bad.TotalLimit = 1
	bad.AccountLimit = 2
	invalid.Draft = &bad
	invalid.ID = strings.ToLower(identity.NewID("promo"))
	if _, e := s.ChangeCommercialPromotion(ctx, p, identity.NewID("cmd"), "bad", invalid); !errors.Is(e, ErrInvalid) {
		t.Fatal("bad limits accepted", e)
	}
	a.Action = "publish"
	a.Draft = nil
	a.Version = 1
	a.Revision = 1
	a.Confirmed = true
	b.Action = "publish"
	b.Draft = nil
	b.Version = 1
	b.Revision = 1
	b.Confirmed = true
	type resultItem struct {
		in  CommercialPromotionInput
		err error
	}
	ch := make(chan resultItem, 2)
	for _, in := range []CommercialPromotionInput{a, b} {
		go func(in CommercialPromotionInput) {
			_, e := s.ChangeCommercialPromotion(ctx, p, identity.NewID("cmd"), "publish", in)
			ch <- resultItem{in, e}
		}(in)
	}
	x, y := <-ch, <-ch
	if x.err != nil {
		x, y = y, x
	}
	if x.err != nil || !errors.Is(y.err, ErrConflict) {
		t.Fatal(x.err, y.err)
	}
	winner := x.in
	winner.Action = "terminate"
	winner.OfferRevision = 0
	winner.Version = 1
	if _, e := s.ChangeCommercialPromotion(ctx, p, identity.NewID("cmd"), "stale-term", winner); !errors.Is(e, ErrConflict) {
		t.Fatal("stale token", e)
	}
	winner.Version = 2
	if _, e := s.ChangeCommercialPromotion(ctx, p, identity.NewID("cmd"), "terminate", winner); e != nil {
		t.Fatal(e)
	}
	if _, e := s.ChangeCommercialPromotion(ctx, p, identity.NewID("cmd"), "publish-other", y.in); e != nil {
		t.Fatal(e)
	}
	var n int
	var flag bool
	if e := s.DB.QueryRow(ctx, `SELECT count(*) FILTER(WHERE state='published'),(SELECT enabled FROM subscription_dynamic_admission WHERE singleton) FROM subscription_commercial_promotion_publications WHERE offer_id=$1`, id).Scan(&n, &flag); e != nil || n != 1 || flag {
		t.Fatal(n, flag, e)
	}
	var fixed, percent int64
	if e := s.DB.QueryRow(ctx, `SELECT max(payable_rial) FILTER(WHERE kind='fixed_price'),max(payable_rial) FILTER(WHERE kind='percentage_bps') FROM subscription_commercial_promotion_revisions WHERE offer_id=$1`, id).Scan(&fixed, &percent); e != nil || fixed != 3000000 || percent != 30000000 {
		t.Fatal(fixed, percent, e)
	}
	list, e := s.CommercialPromotions(ctx, p, "", "list")
	if e != nil || len(list.Items) < 3 {
		t.Fatal(len(list.Items), e)
	}
}
