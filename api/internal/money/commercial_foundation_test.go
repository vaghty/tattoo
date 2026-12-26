package money

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/testfixture"
	"vaghty.com/barbers/migrations"
)

func TestCommercialFoundationPreservesHistoryAndClosesDynamicAdmission(t *testing.T) {
	s, _, provider, business := isolatedPaymentFixture(t, func(_ context.Context, db *pgxpool.Pool) error { testfixture.InstallBefore(t, db, "089_"); return nil })
	ctx := context.Background()
	openProCheckout(t, s)
	first := checkoutPro(t, s, provider, identity.NewID("cmd"), SubscriptionCheckout{OfferID: "pro-1m-v1"})
	capturePro(t, s, first.PaymentID)
	key := identity.NewID("cmd")
	pending := checkoutPro(t, s, provider, key, SubscriptionCheckout{OfferID: "pro-3m-v1"})
	read := func(t *testing.T, sql string, args ...any) string {
		t.Helper()
		var got string
		if err := s.DB.QueryRow(ctx, sql, args...).Scan(&got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	exec := func(t *testing.T, sql string, args ...any) {
		t.Helper()
		if _, err := s.DB.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	denied := func(t *testing.T, sql string, code string, args ...any) {
		t.Helper()
		_, err := s.DB.Exec(ctx, sql, args...)
		var pgerr *pgconn.PgError
		if !errors.As(err, &pgerr) || pgerr.Code != code {
			t.Fatalf("expected SQLSTATE %s, got %v", code, err)
		}
	}
	const snapshots = `SELECT jsonb_build_array(
 (SELECT jsonb_agg(to_jsonb(x) ORDER BY id) FROM subscription_catalogue_versions x WHERE id<>'dynamic-pro-v1'),
 (SELECT jsonb_agg(to_jsonb(x) ORDER BY catalogue_version,offer_id) FROM subscription_offers x WHERE catalogue_version<>'dynamic-pro-v1'),
 (SELECT jsonb_agg(to_jsonb(x) ORDER BY id) FROM subscription_policy_versions x),
 (SELECT jsonb_agg(to_jsonb(x) ORDER BY id) FROM subscription_orders x),
 (SELECT jsonb_agg(to_jsonb(x) ORDER BY order_id) FROM subscription_captures x),
 (SELECT jsonb_agg(to_jsonb(x) ORDER BY id) FROM subscription_grants x),
 (SELECT jsonb_agg(to_jsonb(x) ORDER BY id) FROM money_payments x),
 (SELECT jsonb_agg(to_jsonb(x) ORDER BY order_id) FROM marketing_pro_commission_accruals x),
 (SELECT jsonb_agg(to_jsonb(x) ORDER BY name) FROM schema_migrations x WHERE name<'089_'),
 (SELECT to_jsonb(x) FROM subscription_controls x WHERE singleton))::text`
	before := read(t, snapshots)
	for range 2 {
		if err := migrations.Apply(ctx, s.DB); err != nil {
			t.Fatal(err)
		}
		if err := migrations.Check(ctx, s.DB); err != nil {
			t.Fatal(err)
		}
		if read(t, snapshots) != before {
			t.Fatal("historic commercial or control rows changed")
		}
	}
	if read(t, `SELECT count(*)::text FROM schema_migrations`) != "100" {
		t.Fatal("wrong migration count")
	}
	if got := read(t, `SELECT string_agg(o.id||':'||o.state||':'||r.paid_months||':'||r.base_price_rial,',' ORDER BY r.display_priority) FROM subscription_commercial_offers o JOIN subscription_commercial_revisions r ON r.offer_id=o.id AND r.revision=o.current_revision`); got != "basic-free:inactive:0:0,pro-monthly:inactive:1:9900000,pro-annual:inactive:12:60000000" {
		t.Fatal(got)
	}
	if read(t, `SELECT count(*)::text FROM subscription_commercial_promotions`) != "0" {
		t.Fatal("unexpected active or draft promotion")
	}
	if read(t, `SELECT count(*)::text FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname=current_schema() AND relname IN ('subscription_commercial_offers','subscription_commercial_revisions','subscription_commercial_publications','subscription_commercial_promotions','subscription_commercial_promotion_revisions','subscription_commercial_promotion_publications','subscription_commercial_orders','subscription_promotion_reservations') AND relrowsecurity AND relforcerowsecurity`) != "8" {
		t.Fatal("missing FORCE RLS")
	}
	if read(t, `SELECT count(*)::text FROM pg_policies WHERE schemaname=current_schema() AND tablename IN ('subscription_commercial_offers','subscription_commercial_revisions','subscription_commercial_publications','subscription_commercial_promotions','subscription_commercial_promotion_revisions','subscription_commercial_promotion_publications','subscription_commercial_orders','subscription_promotion_reservations') AND policyname='commercial_admin_read' AND cmd='SELECT'`) != "8" {
		t.Fatal("missing private read policies")
	}
	t.Run("draft public pointer amount and history invariants", func(t *testing.T) {
		exec(t, `INSERT INTO subscription_commercial_offers(id,plan) VALUES('pro-two','pro');INSERT INTO subscription_commercial_revisions(offer_id,revision,plan,paid_months,base_price_rial,name,starts_at) VALUES('pro-two',1,'pro',2,7000000,'دو ماه',clock_timestamp())`)
		denied(t, `UPDATE subscription_commercial_offers SET state='active',current_revision=1 WHERE id='pro-two'`, "23503")
		denied(t, `UPDATE subscription_commercial_revisions SET base_price_rial=10 WHERE offer_id='pro-two'`, "P0001")
		exec(t, `INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months) VALUES('dynamic-pro-v1','pro-two-r1','pro',2,7000010,0)`)
		denied(t, `INSERT INTO subscription_commercial_publications(offer_id,revision,plan,paid_months,base_price_rial,variant_id) VALUES('pro-two',1,'pro',2,7000000,'pro-two-r1')`, "23503")
		denied(t, `INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months) VALUES('dynamic-pro-v1','invalid-long','pro',25,9900000,0)`, "23514")
		denied(t, `INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months) VALUES('dynamic-pro-v1','invalid-amount','pro',1,11,0)`, "23514")
	})
	t.Run("discount math and publication overlap", func(t *testing.T) {
		exec(t, `INSERT INTO subscription_commercial_promotions(id,offer_id) VALUES('fixture-a','pro-annual'),('fixture-b','pro-annual')`)
		const revision = `INSERT INTO subscription_commercial_promotion_revisions(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,base_variant_id,kind,discount_value,payable_rial,label,starts_at,ends_at) VALUES($1,1,'pro-annual',1,'pro',12,60000000,'pro-annual-r1','percentage_bps',9500,$2,'fixture','2031-01-01T00:00:00Z'::timestamptz,'2031-01-02T00:00:00Z'::timestamptz)`
		denied(t, revision, "23514", "fixture-a", 3000010)
		exec(t, revision, "fixture-a", 3000000)
		exec(t, revision, "fixture-b", 3000000)
		exec(t, `INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months) VALUES('dynamic-pro-v1','promo-fixture-a-r1','pro',12,3000000,0),('dynamic-pro-v1','promo-fixture-b-r1','pro',12,3000000,0)`)
		const publish = `INSERT INTO subscription_commercial_promotion_publications(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at,variant_id) SELECT promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at,$2 FROM subscription_commercial_promotion_revisions WHERE promotion_id=$1`
		exec(t, publish, "fixture-a", "promo-fixture-a-r1")
		denied(t, publish, "23P01", "fixture-b", "promo-fixture-b-r1")
		denied(t, `UPDATE subscription_commercial_promotion_publications SET payable_rial=10 WHERE promotion_id='fixture-a'`, "23514")
		exec(t, `UPDATE subscription_commercial_promotion_publications SET state='terminated' WHERE promotion_id='fixture-a'`)
		exec(t, publish, "fixture-b", "promo-fixture-b-r1")
		denied(t, `UPDATE subscription_commercial_promotion_publications SET state='published' WHERE promotion_id='fixture-a'`, "23514")
	})
	t.Run("dynamic purchases remain closed even with fixture controls switched", func(t *testing.T) {
		exec(t, `UPDATE subscription_controls SET active_catalogue_version='dynamic-pro-v1',sales_enabled=true WHERE singleton`)
		_, err := s.DB.Exec(ctx, `INSERT INTO subscription_orders(id,business_id,provider_id,catalogue_version,offer_id,offer_snapshot,price_rial,policy_version) VALUES('fixture-dynamic-denied',$1,$2,'dynamic-pro-v1','pro-monthly-r1','{"id":"pro-monthly-r1","catalogue_version":"dynamic-pro-v1","plan":"pro","paid_months":1,"price_rial":"9900000","potential_first_purchase_bonus_months":0}',9900000,'pro-commerce-2026-12-03-v1')`, business, provider)
		var pgerr *pgconn.PgError
		if !errors.As(err, &pgerr) || pgerr.Code != "23514" || pgerr.Message != "dynamic subscription admission closed" {
			t.Fatalf("gate result %v", err)
		}
		openProCheckout(t, s)
		if got := checkoutPro(t, s, provider, key, SubscriptionCheckout{OfferID: "pro-3m-v1"}); got != pending {
			t.Fatal("old receipt changed")
		}
		capturePro(t, s, pending.PaymentID)
		if read(t, `SELECT state FROM subscription_orders WHERE id=$1`, pending.OrderID) != "paid" {
			t.Fatal("pending capture not recoverable")
		}
	})
}
