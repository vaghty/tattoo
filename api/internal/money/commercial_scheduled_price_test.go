package money

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/subscription"
)

func TestCommercialScheduledPriceLockBoundary(t *testing.T) {
	s, _, a, _ := paymentLifecycleFixture(t)
	ctx := t.Context()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, e := s.DB.Exec(ctx, sql, args...); e != nil {
			t.Fatal(e)
		}
	}
	b := commercialBuyer(t, s)
	dynamicFixtureEnabled(t, s)
	oldInput := dynamicInput("pro-annual", "pro-annual-r1", "60000000")
	old := checkoutPro(t, s, a, identity.NewID("cmd"), oldInput)
	exec(`INSERT INTO subscription_commercial_revisions(offer_id,revision,plan,paid_months,base_price_rial,name,starts_at,ends_at) VALUES('pro-annual',2,'pro',12,65000000,'نسخه آینده',statement_timestamp()+interval '3 seconds',statement_timestamp()+interval '10 seconds');
 INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months) VALUES('dynamic-pro-v1','pro-annual-r2','pro',12,65000000,0);
 INSERT INTO subscription_commercial_publications(offer_id,revision,plan,paid_months,base_price_rial,variant_id) VALUES('pro-annual',2,'pro',12,65000000,'pro-annual-r2')`)
	// Direct active future pointer replacement must fail rather than create gap.
	if _, e := s.DB.Exec(ctx, `UPDATE subscription_commercial_offers SET current_revision=2 WHERE id='pro-annual'`); e == nil {
		t.Fatal("future immediate replacement accepted")
	} else {
		var pe *pgconn.PgError
		if !errors.As(e, &pe) || pe.Code != "23514" {
			t.Fatal(e)
		}
	}
	exec(`UPDATE subscription_commercial_offers SET scheduled_revision=2,scheduled_starts_at=(SELECT starts_at FROM subscription_commercial_revisions WHERE offer_id='pro-annual' AND revision=2) WHERE id='pro-annual'`)
	var before bool
	if e := s.DB.QueryRow(ctx, `SELECT clock_timestamp()<scheduled_starts_at FROM subscription_commercial_offers WHERE id='pro-annual'`).Scan(&before); e != nil || !before {
		t.Fatal("missed boundary fixture", e)
	}
	lock, e := s.DB.Begin(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer lock.Rollback(ctx)
	if _, e = lock.Exec(ctx, `SELECT id FROM subscription_commercial_offers WHERE id='pro-annual' FOR UPDATE`); e != nil {
		t.Fatal(e)
	}
	start := make(chan struct{})
	done := make(chan error, 1)
	staleKey := identity.NewID("cmd")
	go func() { close(start); _, e := s.CheckoutSubscription(ctx, b, staleKey, oldInput); done <- e }()
	<-start
	// Observe the actual waiting checkout connection in the isolated PG server.
	deadline := time.Now().Add(time.Second)
	waiting := false
	for time.Now().Before(deadline) {
		if e = s.DB.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE pid<>pg_backend_pid() AND wait_event_type='Lock' AND query LIKE '%subscription_commercial_offers%FOR UPDATE%')`).Scan(&waiting); e != nil {
			t.Fatal(e)
		}
		if waiting {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !waiting {
		t.Fatal("checkout did not reach actual row lock before boundary")
	}
	exec(`SELECT pg_sleep(GREATEST(0,extract(epoch FROM (SELECT scheduled_starts_at FROM subscription_commercial_offers WHERE id='pro-annual')-clock_timestamp())+0.03))`)
	if e = lock.Commit(ctx); e != nil {
		t.Fatal(e)
	}
	select {
	case e = <-done:
		if !errors.Is(e, subscription.ErrCommercialQuoteStale) {
			t.Fatal("stale checkout after lock", e)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("checkout hung")
	}
	var count int
	if e = s.DB.QueryRow(ctx, `SELECT count(*) FROM subscription_orders WHERE provider_id=$1`, b).Scan(&count); e != nil || count != 0 {
		t.Fatal("stale checkout created order", count, e)
	}
	if e = s.DB.QueryRow(ctx, `SELECT count(*) FROM command_results WHERE logical_key=$1`, staleKey).Scan(&count); e != nil || count != 0 {
		t.Fatal("stale checkout created command", count, e)
	}
	capturePro(t, s, old.PaymentID)
	newer := checkoutPro(t, s, b, identity.NewID("cmd"), dynamicInput("pro-annual", "pro-annual-r2", "65000000"))
	if e = s.DB.QueryRow(ctx, `SELECT count(*) FROM subscription_orders WHERE id=$1 AND offer_id='pro-annual-r2' AND price_rial=65000000`, newer.OrderID).Scan(&count); e != nil || count != 1 {
		t.Fatal("new price was not committed", e)
	}
	if e = s.DB.QueryRow(ctx, `SELECT count(*) FROM subscription_captures WHERE order_id=$1 AND captured_rial=60000000`, old.OrderID).Scan(&count); e != nil || count != 1 {
		t.Fatal("old immutable receipt/capture changed", e)
	}
}

func TestCommercialScheduledPromotionBoundary(t *testing.T) {
	s, _, _, _ := paymentLifecycleFixture(t)
	ctx := t.Context()
	exec := func(sql string) {
		t.Helper()
		if _, e := s.DB.Exec(ctx, sql); e != nil {
			t.Fatal(e)
		}
	}
	denied := func(sql string) {
		t.Helper()
		_, e := s.DB.Exec(ctx, sql)
		var p *pgconn.PgError
		if !errors.As(e, &p) || p.Code != "23514" {
			t.Fatal("expected schedule constraint", e)
		}
	}
	dynamicFixtureEnabled(t, s)
	exec(`INSERT INTO subscription_commercial_revisions(offer_id,revision,plan,paid_months,base_price_rial,name,starts_at) VALUES('pro-annual',2,'pro',12,65000000,'نسخه آینده',statement_timestamp()+interval '10 minutes');
 INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months) VALUES('dynamic-pro-v1','pro-annual-r2','pro',12,65000000,0);
 INSERT INTO subscription_commercial_publications(offer_id,revision,plan,paid_months,base_price_rial,variant_id) VALUES('pro-annual',2,'pro',12,65000000,'pro-annual-r2'); 
 INSERT INTO subscription_commercial_promotions(id,offer_id) VALUES('cross-schedule','pro-annual');
 INSERT INTO subscription_commercial_promotion_revisions(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,base_variant_id,kind,discount_value,payable_rial,label,starts_at,ends_at) VALUES('cross-schedule',1,'pro-annual',1,'pro',12,60000000,'pro-annual-r1','fixed_price',3000000,3000000,'تخفیف آزمایش',statement_timestamp(),statement_timestamp()+interval '20 minutes'),('cross-schedule',2,'pro-annual',1,'pro',12,60000000,'pro-annual-r1','fixed_price',4000000,4000000,'نسخه دوم',statement_timestamp(),statement_timestamp()+interval '20 minutes');
 INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months) VALUES('dynamic-pro-v1','promo-cross-schedule-r1','pro',12,3000000,0),('dynamic-pro-v1','promo-cross-schedule-r2','pro',12,4000000,0);
 INSERT INTO subscription_commercial_promotion_publications(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at,variant_id) SELECT promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at,'promo-cross-schedule-r1' FROM subscription_commercial_promotion_revisions WHERE promotion_id='cross-schedule' AND revision=1`)
	const schedule = `UPDATE subscription_commercial_offers SET scheduled_revision=2,scheduled_starts_at=(SELECT starts_at FROM subscription_commercial_revisions WHERE offer_id='pro-annual' AND revision=2) WHERE id='pro-annual'`
	denied(schedule)
	exec(`UPDATE subscription_commercial_promotion_publications SET state='terminated' WHERE promotion_id='cross-schedule' AND revision=1`)
	exec(schedule)
	denied(`INSERT INTO subscription_commercial_promotion_publications(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at,variant_id) SELECT promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at,'promo-cross-schedule-r2' FROM subscription_commercial_promotion_revisions WHERE promotion_id='cross-schedule' AND revision=2`)
	var cur, scheduled int64
	if e := s.DB.QueryRow(ctx, `SELECT current_revision,scheduled_revision FROM subscription_commercial_offers WHERE id='pro-annual'`).Scan(&cur, &scheduled); e != nil || cur != 1 || scheduled != 2 {
		t.Fatal(cur, scheduled, e)
	}
}
