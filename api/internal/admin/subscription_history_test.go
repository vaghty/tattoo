package admin

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/subscription"
)

func TestCommercialHistoryAndMetadataMetrics(t *testing.T) {
	s, sms := fixture(t)
	s.Finance = &money.Store{DB: s.DB}
	ctx := context.Background()
	boss, _, _ := staffLogin(t, s, sms, "super_admin")
	growth, _, _ := staffLogin(t, s, sms, "growth")
	reason := "Isolated history and metadata proof"
	id := "pro-" + strings.ToLower(identity.NewID("history"))
	promo := strings.ToLower(identity.NewID("promotion"))
	before, e := s.CommercialCatalogueMetrics(ctx, boss, "metrics-before")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.CommercialCatalogueMetrics(ctx, growth, "denied"); !errors.Is(e, ErrDenied) {
		t.Fatal("growth metrics", e)
	}
	now := time.Now().UTC()
	draft := CommercialOfferInput{ID: id, Action: "draft", Reason: reason, Draft: &CommercialDraftInput{PaidMonths: 3, PriceRial: 22000000, Name: "نسخه تاریخی", StartsAt: now.Add(-time.Hour)}}
	for i := 1; i <= 21; i++ {
		draft.Version = int64(i - 1)
		draft.Draft.PriceRial = subscription.Rial(22000000 + i*10)
		if _, e = s.ChangeCommercialOffer(ctx, boss, identity.NewID("cmd"), "history-draft", draft); e != nil {
			t.Fatal(i, e)
		}
	}
	if _, e = s.ChangeCommercialOffer(ctx, boss, identity.NewID("cmd"), "history-publish", CommercialOfferInput{ID: id, Action: "publish", Version: 21, Revision: 21, Confirmed: true, Reason: reason}); e != nil {
		t.Fatal(e)
	}
	parse := func(raw json.RawMessage) (int64, string, string) {
		var x struct {
			Revision int64  `json:"revision"`
			Price    string `json:"base_price_rial"`
			State    string `json:"publication_state"`
		}
		if e := json.Unmarshal(raw, &x); e != nil {
			t.Fatal(e)
		}
		return x.Revision, x.Price, x.State
	}
	first, e := s.CommercialOfferHistory(ctx, boss, id, "", "offer-history1")
	if e != nil || len(first.Items) != 20 || first.NextCursor != "2" || first.Version != 22 {
		t.Fatalf("first %#v %v", first, e)
	}
	for i, item := range first.Items {
		rev, price, state := parse(item)
		want := int64(21 - i)
		if rev != want || price != strconv.FormatInt(22000000+want*10, 10) || ((i == 0) != (state == "published")) {
			t.Fatal(i, rev, price, state)
		}
	}
	// A newly created higher revision between pages must not splice into old pages.
	draft.Version = 22
	draft.Draft.PriceRial = 23000000
	if _, e = s.ChangeCommercialOffer(ctx, boss, identity.NewID("cmd"), "later", draft); e != nil {
		t.Fatal(e)
	}
	second, e := s.CommercialOfferHistory(ctx, boss, id, first.NextCursor, "offer-history2")
	if e != nil || len(second.Items) != 1 || second.NextCursor != "" || second.Version != 23 {
		t.Fatalf("second %#v %v", second, e)
	}
	if rev, price, _ := parse(second.Items[0]); rev != 1 || price != "22000010" {
		t.Fatal(rev, price)
	}
	empty, e := s.CommercialOfferHistory(ctx, boss, id, "1", "empty")
	if e != nil || empty.Items == nil || len(empty.Items) != 0 || empty.NextCursor != "" {
		t.Fatal(empty, e)
	}
	for _, bad := range []string{"0", "-1", "+1", "01", "9223372036854775808", "1.0", " 1"} {
		if _, e = s.CommercialOfferHistory(ctx, boss, id, bad, "invalid"); !errors.Is(e, ErrInvalid) {
			t.Fatal(bad, e)
		}
	}
	if _, e = s.CommercialOfferHistory(ctx, growth, id, "", "denied-history"); !errors.Is(e, ErrDenied) {
		t.Fatal(e)
	}
	if _, e = s.CommercialOfferHistory(ctx, boss, "missing-"+strings.ToLower(identity.NewID("test")), "", "missing"); !errors.Is(e, ErrMissing) {
		t.Fatal(e)
	}
	promoDraft := CommercialPromotionInput{ID: promo, OfferID: id, OfferRevision: 21, Action: "draft", Reason: reason, Draft: &CommercialPromotionDraft{Kind: subscription.CommercialFixedPrice, AmountRial: 15000000, Audience: subscription.CommercialAll, TotalLimit: 4, AccountLimit: 1, Label: "آزمایش", StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour)}}
	if _, e = s.ChangeCommercialPromotion(ctx, boss, identity.NewID("cmd"), "promo1", promoDraft); e != nil {
		t.Fatal(e)
	}
	pub := CommercialPromotionInput{ID: promo, OfferID: id, OfferRevision: 21, Action: "publish", Version: 1, Revision: 1, Confirmed: true, Reason: reason}
	if _, e = s.ChangeCommercialPromotion(ctx, boss, identity.NewID("cmd"), "promo-publish", pub); e != nil {
		t.Fatal(e)
	}
	metrics, e := s.CommercialCatalogueMetrics(ctx, boss, "metrics-scheduled")
	if e != nil || metrics.TotalOffers != before.TotalOffers+1 || metrics.ActiveOffers != before.ActiveOffers+1 || metrics.ScheduledPromotions != before.ScheduledPromotions+1 || metrics.FinancialEvidenceStatus != "unavailable" || metrics.SuccessfulSales != nil || metrics.ActiveSubscribers != nil || metrics.GrossCapturedRial != nil || metrics.DiscountsRial != nil || metrics.RefundsRial != nil || metrics.NetCollectedRial != nil {
		t.Fatalf("metrics %#v %v", metrics, e)
	}
	pub.Action = "terminate"
	pub.Version = 2
	pub.OfferRevision = 0
	if _, e = s.ChangeCommercialPromotion(ctx, boss, identity.NewID("cmd"), "promo-stop", pub); e != nil {
		t.Fatal(e)
	}
	for i := 2; i <= 22; i++ {
		promoDraft.Version = int64(i + 1)
		if _, e = s.ChangeCommercialPromotion(ctx, boss, identity.NewID("cmd"), "later-promo", promoDraft); e != nil {
			t.Fatal(i, e)
		}
	}
	h, e := s.CommercialPromotionHistory(ctx, boss, promo, "", "promo-history1")
	if e != nil || len(h.Items) != 20 || h.NextCursor != "3" || h.Version != 24 {
		t.Fatalf("%#v %v", h, e)
	}
	tail, e := s.CommercialPromotionHistory(ctx, boss, promo, h.NextCursor, "promo-history2")
	if e != nil || len(tail.Items) != 2 || tail.NextCursor != "" {
		t.Fatalf("%#v %v", tail, e)
	}
	var old struct {
		Revision int64  `json:"revision"`
		State    string `json:"state"`
		Payable  string `json:"payable_rial"`
		Limit    string `json:"total_limit"`
	}
	if e = json.Unmarshal(tail.Items[1], &old); e != nil || old.Revision != 1 || old.State != "terminated" || old.Payable != "15000000" || old.Limit != "4" {
		t.Fatal(old, e)
	}
	after, e := s.CommercialCatalogueMetrics(ctx, boss, "metrics-after")
	if e != nil || after.ScheduledPromotions != before.ScheduledPromotions || after.TerminatedPromotions != before.TerminatedPromotions+1 {
		t.Fatal(after, e)
	}
	if _, e = s.CommercialPromotionHistory(ctx, growth, promo, "", "denied"); !errors.Is(e, ErrDenied) {
		t.Fatal(e)
	}
	var auditCount int
	if e = s.DB.QueryRow(ctx, `SELECT count(*) FROM audit_entries WHERE actor_id=$1 AND action IN('subscription.offer.history.read','subscription.promotion.history.read','subscription.commerce.metrics.read')`, boss.ID).Scan(&auditCount); e != nil || auditCount != 8 {
		t.Fatal("exact successful audited reads", auditCount, e)
	}
}
