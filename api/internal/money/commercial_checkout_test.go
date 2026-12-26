package money

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/subscription"
)

func dynamicFixtureEnabled(t *testing.T, s *Store) {
	t.Helper()
	s.ProSalesEnabled = true
	_, err := s.DB.Exec(t.Context(), `UPDATE subscription_dynamic_admission SET enabled=true WHERE singleton;UPDATE subscription_controls SET sales_enabled=true,active_catalogue_version='dynamic-pro-v1',policy_version='pro-commerce-2026-12-03-v1' WHERE singleton;UPDATE subscription_commercial_offers SET state='active' WHERE state='inactive'`)
	if err != nil {
		t.Fatal(err)
	}
}
func dynamicInput(id, variant, amount string) SubscriptionCheckout {
	return SubscriptionCheckout{OfferID: id, OfferRevision: variant, ExpectedPriceRial: amount}
}
func commercialBuyer(t *testing.T, s *Store) int64 {
	t.Helper()
	var id int64
	nonce := identity.NewID("person")
	if err := s.DB.QueryRow(t.Context(), `INSERT INTO providers(public_id,phone_key,phone_cipher,name) VALUES($1,$2,$2,'fixture') RETURNING id`, nonce, []byte(nonce)).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB.Exec(t.Context(), `INSERT INTO businesses(id,owner_id,document,published) VALUES($1,$2,'{}',true)`, identity.NewID("biz"), id); err != nil {
		t.Fatal(err)
	}
	return id
}
func TestDynamicCheckoutPreservesHistoricalAndRevisionReceipts(t *testing.T) {
	s, _, provider, _ := paymentLifecycleFixture(t)
	ctx := t.Context()
	openProCheckout(t, s)
	oldKey := identity.NewID("cmd")
	old := checkoutPro(t, s, provider, oldKey, SubscriptionCheckout{OfferID: "pro-1m-v1"})
	monthly := dynamicInput("pro-monthly", "pro-monthly-r1", "9900000")
	if _, err := s.CheckoutSubscription(ctx, provider, identity.NewID("cmd"), monthly); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("default flag admitted dynamic: %v", err)
	}
	dynamicFixtureEnabled(t, s)
	if got := checkoutPro(t, s, provider, oldKey, SubscriptionCheckout{OfferID: "pro-1m-v1"}); got != old {
		t.Fatal("historic receipt changed on dynamic controls")
	}
	if _, err := s.CheckoutSubscription(ctx, provider, identity.NewID("cmd"), monthly); !errors.Is(err, ErrConflict) {
		t.Fatalf("historic pending did not block: %v", err)
	}
	capturePro(t, s, old.PaymentID)
	for _, in := range []SubscriptionCheckout{dynamicInput("pro-monthly", "", "9900000"), dynamicInput("pro-monthly", "pro-monthly-r1", "09900000"), dynamicInput("pro-monthly", "pro-monthly-r1", "9900001")} {
		if _, err := s.CheckoutSubscription(ctx, provider, identity.NewID("cmd"), in); !errors.Is(err, ErrInvalid) {
			t.Fatalf("noncanonical quote accepted: %v", err)
		}
	}
	if _, err := s.CheckoutSubscription(ctx, provider, identity.NewID("cmd"), dynamicInput("pro-monthly", "pro-monthly-r1", "9800000")); !errors.Is(err, subscription.ErrCommercialQuoteStale) {
		t.Fatalf("price stale %v", err)
	}
	key := identity.NewID("cmd")
	receipt := checkoutPro(t, s, provider, key, monthly)
	var variant string
	var base, payable, amount int64
	if err := s.DB.QueryRow(ctx, `SELECT x.variant_id,x.base_price_rial,x.payable_rial,p.amount FROM subscription_commercial_orders x JOIN subscription_orders o ON o.id=x.order_id JOIN money_payments p ON p.id=o.payment_id WHERE o.id=$1`, receipt.OrderID).Scan(&variant, &base, &payable, &amount); err != nil || variant != "pro-monthly-r1" || base != 9900000 || payable != base || amount != base {
		t.Fatalf("immutable monthly %s %d %d %d %v", variant, base, payable, amount, err)
	}
	if _, err := s.DB.Exec(ctx, `INSERT INTO subscription_commercial_revisions(offer_id,revision,plan,paid_months,base_price_rial,name,starts_at) VALUES('pro-monthly',2,'pro',2,7900000,'دو ماه',clock_timestamp());INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months) VALUES('dynamic-pro-v1','pro-monthly-r2','pro',2,7900000,0); INSERT INTO subscription_commercial_publications(offer_id,revision,plan,paid_months,base_price_rial,variant_id) VALUES('pro-monthly',2,'pro',2,7900000,'pro-monthly-r2');UPDATE subscription_commercial_offers SET current_revision=2 WHERE id='pro-monthly'`); err != nil {
		t.Fatal(err)
	}
	if got := checkoutPro(t, s, provider, key, monthly); got != receipt {
		t.Fatal("replay repriced")
	}
	if got := checkoutPro(t, s, provider, identity.NewID("cmd"), monthly); got != receipt {
		t.Fatal("pending exact fresh key not recovered")
	}
	next := dynamicInput("pro-monthly", "pro-monthly-r2", "7900000")
	if _, err := s.CheckoutSubscription(ctx, provider, identity.NewID("cmd"), next); !errors.Is(err, ErrConflict) {
		t.Fatalf("pending revised quote %v", err)
	}
	if _, err := s.DB.Exec(ctx, `UPDATE subscription_dynamic_admission SET enabled=false WHERE singleton;UPDATE subscription_commercial_offers SET state='inactive' WHERE id='pro-monthly'`); err != nil {
		t.Fatal(err)
	}
	if got := checkoutPro(t, s, provider, key, monthly); got != receipt {
		t.Fatal("closed flag replay changed")
	}
	capturePro(t, s, receipt.PaymentID)
	historical, err := (subscription.Store{DB: s.DB}).Order(ctx, provider, receipt.OrderID)
	if err != nil || historical.Offer.PriceRial != 9900000 || historical.Offer.PaidMonths != 1 || historical.State != subscription.PurchasePaid {
		t.Fatalf("historical read %#v %v", historical, err)
	}
	dynamicFixtureEnabled(t, s)
	two := checkoutPro(t, s, provider, identity.NewID("cmd"), next)
	capturePro(t, s, two.PaymentID)
	annual := checkoutPro(t, s, provider, identity.NewID("cmd"), dynamicInput("pro-annual", "pro-annual-r1", "60000000"))
	capturePro(t, s, annual.PaymentID)
	for _, v := range []struct {
		id     string
		months int
		amount int64
	}{{two.OrderID, 2, 7900000}, {annual.OrderID, 12, 60000000}} {
		var months int
		var amount int64
		if err = s.DB.QueryRow(ctx, `SELECT g.months,c.captured_rial FROM subscription_grants g JOIN subscription_captures c ON c.order_id=g.source_order_id WHERE g.source_order_id=$1 AND g.source_kind='paid'`, v.id).Scan(&months, &amount); err != nil || months != v.months || amount != v.amount {
			t.Fatalf("dynamic term capture %d %d %v", months, amount, err)
		}
	}
}

type dynamicTestGateway struct {
	Gateway
	outcome string
}

func (g dynamicTestGateway) Verify(ctx context.Context, id, token string, n int64) (Capture, error) {
	switch g.outcome {
	case "failed":
		return Capture{State: "failed"}, nil
	case "ambiguous":
		return Capture{}, ErrUnavailable
	case "mismatch":
		return Capture{State: "paid", Amount: n + 10, Reference: "bad-fixture"}, nil
	}
	return g.Gateway.Verify(ctx, id, token, n)
}
func TestDynamicPromotionAtomicCapacityAndDefinitiveRecovery(t *testing.T) {
	s, _, a, _ := paymentLifecycleFixture(t)
	ctx := t.Context()
	b := commercialBuyer(t, s)
	dynamicFixtureEnabled(t, s)
	if _, err := s.DB.Exec(ctx, `INSERT INTO subscription_commercial_promotions(id,offer_id) VALUES('one-slot','pro-annual');
 INSERT INTO subscription_commercial_promotion_revisions(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,base_variant_id,kind,discount_value,payable_rial,label,starts_at,ends_at,total_limit,per_account_limit,eligibility)
 VALUES('one-slot',1,'pro-annual',1,'pro',12,60000000,'pro-annual-r1','fixed_price',3000000,3000000,'fixture',clock_timestamp()-interval '10 minutes',clock_timestamp()+interval '10 minutes',1,1,'all');
 INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months) VALUES('dynamic-pro-v1','promo-one-slot-r1','pro',12,3000000,0);
 INSERT INTO subscription_commercial_promotion_publications(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at,variant_id) SELECT promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at,'promo-one-slot-r1' FROM subscription_commercial_promotion_revisions WHERE promotion_id='one-slot'`); err != nil {
		t.Fatal(err)
	}
	in := dynamicInput("pro-annual", "promo-one-slot-r1", "3000000")
	type attempt struct {
		id      int64
		receipt subscriptionCheckoutReceipt
		err     error
	}
	out := make(chan attempt, 2)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for _, id := range []int64{a, b} {
		wg.Go(func() {
			<-start
			r, e := s.CheckoutSubscription(ctx, id, identity.NewID("cmd"), in)
			var receipt subscriptionCheckoutReceipt
			if e == nil {
				e = json.Unmarshal(r.Body, &receipt)
			}
			out <- attempt{id, receipt, e}
		})
	}
	close(start)
	wg.Wait()
	close(out)
	var first attempt
	var loser int64
	for x := range out {
		if x.err == nil {
			if first.id != 0 {
				t.Fatal("promotion oversubscribed")
			}
			first = x
		} else if errors.Is(x.err, subscription.ErrCommercialQuoteStale) {
			loser = x.id
		} else {
			t.Fatalf("unexpected parallel outcome %v", x.err)
		}
	}
	if first.id == 0 || loser == 0 {
		t.Fatalf("expected one winner one stale %v %d", first, loser)
	}
	var reservations, orders, payments int
	if err := s.DB.QueryRow(ctx, `SELECT (SELECT count(*) FROM subscription_promotion_reservations),(SELECT count(*) FROM subscription_orders),(SELECT count(*) FROM money_payments WHERE purpose='subscription')`).Scan(&reservations, &orders, &payments); err != nil || reservations != 1 || orders != 1 || payments != 1 {
		t.Fatalf("atomic counts %d %d %d %v", reservations, orders, payments, err)
	}
	realFake := s.Gateway
	if err := s.Process(ctx, "payment", first.receipt.PaymentID); err != nil {
		t.Fatal(err)
	}
	s.Gateway = dynamicTestGateway{Gateway: realFake, outcome: "ambiguous"}
	if err := s.Process(ctx, "payment", first.receipt.PaymentID); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("ambiguous outcome %v", err)
	}
	if _, err := s.CheckoutSubscription(ctx, loser, identity.NewID("cmd"), in); !errors.Is(err, subscription.ErrCommercialQuoteStale) {
		t.Fatalf("ambiguous capacity released %v", err)
	}
	s.Gateway = dynamicTestGateway{Gateway: realFake, outcome: "mismatch"}
	if err := s.Process(ctx, "payment", first.receipt.PaymentID); !errors.Is(err, ErrConflict) {
		t.Fatalf("amount mismatch %v", err)
	}
	var grants int
	if err := s.DB.QueryRow(ctx, `SELECT count(*) FROM subscription_grants`).Scan(&grants); err != nil || grants != 0 {
		t.Fatalf("unverified grant %d %v", grants, err)
	}
	s.Gateway = dynamicTestGateway{Gateway: realFake, outcome: "failed"}
	if err := s.Process(ctx, "payment", first.receipt.PaymentID); err != nil {
		t.Fatal(err)
	}
	s.Gateway = realFake
	second := checkoutPro(t, s, loser, identity.NewID("cmd"), in)
	if _, err := s.DB.Exec(ctx, `UPDATE subscription_commercial_promotion_publications SET state='terminated' WHERE promotion_id='one-slot';UPDATE subscription_dynamic_admission SET enabled=false WHERE singleton;UPDATE subscription_controls SET sales_enabled=false WHERE singleton`); err != nil {
		t.Fatal(err)
	}
	capturePro(t, s, second.PaymentID)
	capturePro(t, s, second.PaymentID)
	var amount int64
	if err := s.DB.QueryRow(ctx, `SELECT captured_rial FROM subscription_captures WHERE order_id=$1`, second.OrderID).Scan(&amount); err != nil || amount != 3000000 {
		t.Fatalf("promotion capture %d %v", amount, err)
	}
	if err := s.DB.QueryRow(ctx, `SELECT count(*) FROM subscription_grants WHERE source_order_id=$1`, second.OrderID).Scan(&grants); err != nil || grants != 1 {
		t.Fatalf("duplicate grant %d %v", grants, err)
	}
	if err := s.DB.QueryRow(ctx, `SELECT count(*) FROM subscription_promotion_reservations`).Scan(&reservations); err != nil || reservations != 2 {
		t.Fatalf("immutable reservation log %d %v", reservations, err)
	}
	// Revisions do not reset stable-promotion capacity or per-account usage.
	dynamicFixtureEnabled(t, s)
	if _, err := s.DB.Exec(ctx, `INSERT INTO subscription_commercial_promotion_revisions(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,base_variant_id,kind,discount_value,payable_rial,label,starts_at,ends_at,total_limit,per_account_limit,eligibility)
 VALUES('one-slot',2,'pro-annual',1,'pro',12,60000000,'pro-annual-r1','fixed_price',4000000,4000000,'fixture revised',clock_timestamp()-interval '10 minutes',clock_timestamp()+interval '10 minutes',2,1,'all');
 INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months) VALUES('dynamic-pro-v1','promo-one-slot-r2','pro',12,4000000,0);
 INSERT INTO subscription_commercial_promotion_publications(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at,variant_id)
 SELECT promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at,'promo-one-slot-r2' FROM subscription_commercial_promotion_revisions WHERE promotion_id='one-slot' AND revision=2`); err != nil {
		t.Fatal(err)
	}
	revised := dynamicInput("pro-annual", "promo-one-slot-r2", "4000000")
	if _, err := s.CheckoutSubscription(ctx, loser, identity.NewID("cmd"), revised); !errors.Is(err, subscription.ErrCommercialQuoteStale) {
		t.Fatalf("paid revision reset account cap %v", err)
	}
	checkoutPro(t, s, first.id, identity.NewID("cmd"), revised)
	third := commercialBuyer(t, s)
	if _, err := s.CheckoutSubscription(ctx, third, identity.NewID("cmd"), revised); !errors.Is(err, subscription.ErrCommercialQuoteStale) {
		t.Fatalf("stable total cap reset %v", err)
	}

}

// The database fence must reject a direct synthetic INSERT without linked
// commercial evidence, even where the private fixture flag has been enabled.
func TestDynamicCheckoutDatabaseEvidenceGuard(t *testing.T) {
	s, _, provider, business := paymentLifecycleFixture(t)
	ctx := t.Context()
	dynamicFixtureEnabled(t, s)
	orderSQL := `INSERT INTO subscription_orders(id,business_id,provider_id,catalogue_version,offer_id,offer_snapshot,price_rial,policy_version) SELECT $1,$2,$3,offer.catalogue_version,offer.offer_id,jsonb_build_object('id',offer.offer_id,'catalogue_version',offer.catalogue_version,'plan',offer.plan,'paid_months',offer.paid_months,'price_rial',offer.price_rial::text,'potential_first_purchase_bonus_months',0),offer.price_rial,'pro-commerce-2026-12-03-v1' FROM subscription_offers offer WHERE offer.catalogue_version='dynamic-pro-v1' AND offer.offer_id=$4`
	linkSQL := `INSERT INTO subscription_commercial_orders(order_id,offer_id,offer_revision,plan,paid_months,base_price_rial,base_variant_id,payable_rial,variant_id,policy_version,commission_basis_points,promotion_id,promotion_revision) VALUES($1,'pro-annual',1,'pro',12,60000000,'pro-annual-r1',$2,$3,'pro-commerce-2026-12-03-v1',9000,$4,$5)`
	t.Run("deferred commercial evidence required", func(t *testing.T) {
		tx, err := s.DB.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		if _, err = tx.Exec(ctx, orderSQL, identity.NewID("sub"), business, provider, "pro-annual-r1"); err != nil {
			t.Fatal(err)
		}
		err = tx.Commit(ctx)
		if err == nil || !strings.Contains(err.Error(), "dynamic order commercial evidence missing") {
			t.Fatalf("commit without evidence %v", err)
		}
	})
	t.Run("deferred exact payment binding mandatory", func(t *testing.T) {
		tx, err := s.DB.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		id := identity.NewID("sub")
		if _, err = tx.Exec(ctx, orderSQL, id, business, provider, "pro-annual-r1"); err != nil {
			t.Fatal(err)
		}
		if _, err = tx.Exec(ctx, linkSQL, id, 60000000, "pro-annual-r1", nil, nil); err != nil {
			t.Fatal(err)
		}
		if err = tx.Commit(ctx); err == nil || !strings.Contains(err.Error(), "dynamic order payment evidence missing") {
			t.Fatalf("commit without payment %v", err)
		}
	})
	if _, err := s.DB.Exec(ctx, `INSERT INTO subscription_commercial_promotions(id,offer_id) VALUES('fixture-governed','pro-annual');
 INSERT INTO subscription_commercial_promotion_revisions(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,base_variant_id,kind,discount_value,payable_rial,label,starts_at,ends_at,total_limit,eligibility)
 VALUES('fixture-governed',1,'pro-annual',1,'pro',12,60000000,'pro-annual-r1','fixed_price',3000000,3000000,'fixture',clock_timestamp()-interval '10 minutes',clock_timestamp()+interval '10 minutes',1,'all');
 INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months) VALUES('dynamic-pro-v1','promo-fixture-governed-r1','pro',12,3000000,0);
 INSERT INTO subscription_commercial_promotion_publications(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at,variant_id) SELECT promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at,'promo-fixture-governed-r1' FROM subscription_commercial_promotion_revisions WHERE promotion_id='fixture-governed'`); err != nil {
		t.Fatal(err)
	}
	t.Run("base substitution while eligible rejected", func(t *testing.T) {
		tx, err := s.DB.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		id := identity.NewID("sub")
		if _, err = tx.Exec(ctx, orderSQL, id, business, provider, "pro-annual-r1"); err != nil {
			t.Fatal(err)
		}
		if _, err = tx.Exec(ctx, linkSQL, id, 60000000, "pro-annual-r1", nil, nil); err == nil || !strings.Contains(err.Error(), "commercial price stale") || !errors.Is(mapDynamicCheckoutError(err), subscription.ErrCommercialQuoteStale) {
			t.Fatalf("base substitution %v", err)
		}
	})
	t.Run("deferred reservation mandatory", func(t *testing.T) {
		tx, err := s.DB.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		id := identity.NewID("sub")
		if _, err = tx.Exec(ctx, orderSQL, id, business, provider, "promo-fixture-governed-r1"); err != nil {
			t.Fatal(err)
		}
		if _, err = tx.Exec(ctx, linkSQL, id, 3000000, "promo-fixture-governed-r1", "fixture-governed", 1); err != nil {
			t.Fatal(err)
		}
		if err = tx.Commit(ctx); err == nil || !strings.Contains(err.Error(), "dynamic order commercial evidence missing") {
			t.Fatalf("commit with omitted reservation %v", err)
		}
	})
	var orders, reservations, payments int
	if err := s.DB.QueryRow(ctx, `SELECT (SELECT count(*) FROM subscription_orders),(SELECT count(*) FROM subscription_promotion_reservations),(SELECT count(*) FROM money_payments WHERE purpose='subscription')`).Scan(&orders, &reservations, &payments); err != nil || orders != 0 || reservations != 0 || payments != 0 {
		t.Fatalf("failed guard left state %d %d %d %v", orders, reservations, payments, err)
	}
}
