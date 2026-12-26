package money

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"vaghty.com/barbers/internal/subscription"
)

func TestCommercialPublicPreviewPublishedOnly(t *testing.T) {
	s, _, _, _ := paymentLifecycleFixture(t)
	ctx := t.Context()
	query := func() subscription.CommercialPublicCatalogue {
		t.Helper()
		out, err := subscription.ReadCommercialPublicPreview(ctx, s.DB, 10)
		if err != nil {
			t.Fatal(err)
		}
		if out.SalesEnabled {
			t.Fatal("preview activated sales")
		}
		for _, term := range out.Terms {
			if term.SalesAvailable {
				t.Fatal("preview activated term")
			}
		}
		return out
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := s.DB.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := subscription.ReadCommercialPublicPreview(ctx, s.DB, 10); !errors.Is(err, subscription.ErrCommercialTerms) || len(got.Terms) != 0 {
		t.Fatalf("inactive seeds exposed %v %v", got, err)
	}
	// This is a disposable owner fixture, not runtime role activation.
	exec(`UPDATE subscription_commercial_offers SET state='active'`)
	out := query()
	if len(out.Terms) != 3 || out.Terms[0].Plan != subscription.Basic || out.Terms[1].PriceRial != 9900000 || out.Terms[2].PriceRial != 60000000 || out.Terms[2].ComparisonKind != "annualized_monthly" || out.Terms[2].DiscountPercent != 49 || out.Terms[2].SavingsRial != 58800000 || out.Terms[2].MonthlyEquivalentRial != 5000000 {
		t.Fatalf("initial pricing mismatch %#v", out)
	}
	exec(`INSERT INTO subscription_commercial_revisions(offer_id,revision,plan,paid_months,base_price_rial,name,display_priority,starts_at) VALUES('pro-monthly',2,'pro',1,7900000,'پرو ماهانه',20,clock_timestamp())`)
	if query().Terms[1].PriceRial != 9900000 {
		t.Fatal("draft reprice exposed")
	}
	exec(`INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months) VALUES('dynamic-pro-v1','pro-monthly-r2','pro',1,7900000,0);
 INSERT INTO subscription_commercial_publications(offer_id,revision,plan,paid_months,base_price_rial,variant_id) VALUES('pro-monthly',2,'pro',1,7900000,'pro-monthly-r2');UPDATE subscription_commercial_offers SET current_revision=2 WHERE id='pro-monthly'`)
	if got := query(); got.Terms[1].PriceRial != 7900000 || got.Terms[1].OfferRevision != "pro-monthly-r2" || got.Terms[2].ComparisonPriceRial != 94800000 || got.Terms[2].SavingsRial != 34800000 {
		t.Fatalf("new pricing %#v", got)
	}
	exec(`INSERT INTO subscription_commercial_promotions(id,offer_id) VALUES('limited','pro-annual'),('general','pro-annual');
 INSERT INTO subscription_commercial_promotion_revisions(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,base_variant_id,kind,discount_value,payable_rial,label,starts_at,ends_at,total_limit) VALUES
 ('limited',1,'pro-annual',1,'pro',12,60000000,'pro-annual-r1','fixed_price',3000000,3000000,'محدود',clock_timestamp()-interval '10 minutes',clock_timestamp()+interval '10 minutes',2),
 ('general',1,'pro-annual',1,'pro',12,60000000,'pro-annual-r1','fixed_price',3000000,3000000,'جشنواره',clock_timestamp()-interval '10 minutes',clock_timestamp()+interval '10 minutes',NULL);
 INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months) VALUES('dynamic-pro-v1','promo-limited-r1','pro',12,3000000,0),('dynamic-pro-v1','promo-general-r1','pro',12,3000000,0)`)
	const publish = `INSERT INTO subscription_commercial_promotion_publications(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at,variant_id) SELECT promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at,$2 FROM subscription_commercial_promotion_revisions WHERE promotion_id=$1`
	exec(publish, "limited", "promo-limited-r1")
	if got := query().Terms[2]; got.PriceRial != 60000000 || got.PromotionLabel != "" {
		t.Fatal("private eligibility inferred")
	}
	exec(`UPDATE subscription_commercial_promotion_publications SET state='terminated' WHERE promotion_id='limited'`)
	exec(publish, "general", "promo-general-r1")
	got := query().Terms[2]
	if got.PriceRial != 3000000 || got.OfferRevision != "promo-general-r1" || got.PromotionLabel != "جشنواره" || got.PromotionEndsAt == nil || got.PromotionEndsAt.Location().String() != "UTC" {
		t.Fatalf("public promo %#v", got)
	}
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"total_limit", "account_limit", "provider_id", "internal_name", "eligibility"} {
		if strings.Contains(string(raw), name) {
			t.Fatalf("private field %s in public projection", name)
		}
	}
	exec(`UPDATE subscription_commercial_promotion_publications SET state='terminated' WHERE promotion_id='general'`)
	if got := query().Terms[2]; got.PriceRial != 60000000 || got.PromotionEndsAt != nil {
		t.Fatal("regular price not restored")
	}
	exec(`UPDATE subscription_commercial_offers SET state='inactive' WHERE plan='pro'`)
	if got := query(); len(got.Terms) != 1 || got.Terms[0].Plan != subscription.Basic {
		t.Fatalf("empty pro catalogue %#v", got)
	}
}
