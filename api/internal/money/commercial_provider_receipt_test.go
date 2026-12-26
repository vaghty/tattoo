package money

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/subscription"
	"vaghty.com/barbers/internal/testfixture"
	"vaghty.com/barbers/migrations"
)

func TestCommercialProviderReceiptRestrictedLogin(t *testing.T) {
	s, _, a, business := isolatedPaymentFixture(t, func(_ context.Context, db *pgxpool.Pool) error { testfixture.InstallBefore(t, db, "047_"); return nil })
	ctx := t.Context()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, e := s.DB.Exec(ctx, sql, args...); e != nil {
			t.Fatal(e)
		}
	}
	exec(`INSERT INTO subscription_policy_versions(id,approved_gates,recorded_by) VALUES('commerce-test','{"month_activation":true,"campaign":false,"refund":true,"commission":true,"transition":false,"negotiated":false,"attachments":false,"visual_release":true}','test'); UPDATE subscription_controls SET sales_enabled=true,policy_version='commerce-test'`)
	basicKey := identity.NewID("cmd")
	basicPay := historicalBasicPurchase(t, s, a, business, basicKey)
	for range 3 {
		if e := s.Process(ctx, "payment", basicPay); e != nil {
			t.Fatal(e)
		}
	}
	var basicOrder string
	if e := s.DB.QueryRow(ctx, `SELECT id FROM subscription_orders WHERE payment_id=$1 AND state='paid'`, basicPay).Scan(&basicOrder); e != nil {
		t.Fatal(e)
	}
	if e := migrations.Apply(ctx, s.DB); e != nil {
		t.Fatal(e)
	}

	b := commercialBuyer(t, s)
	type cred struct{ id, access string }
	makeSession := func(id int64, access string) cred {
		session := identity.NewID("session")
		digest := sha256.Sum256([]byte(access))
		exec(`INSERT INTO auth_sessions(id,realm,provider_id,access_hash) VALUES($1,'provider',$2,$3)`, session, id, digest[:])
		return cred{session, access}
	}
	ca, cb := makeSession(a, strings.Repeat("a", 64)), makeSession(b, strings.Repeat("b", 64))
	fixture := testfixture.ProviderReceiptReader(t, s.DB)
	var viewBody string
	if e := fixture.Pool.QueryRow(ctx, `SELECT pg_catalog.pg_get_viewdef('subscription_purchase_receipt_source'::regclass,false)`).Scan(&viewBody); e != nil {
		t.Fatal(e)
	}
	t.Logf("canonical synthetic view SHA256 %x", sha256.Sum256([]byte(viewBody)))
	if e := subscription.VerifyCommercialReceiptReader(ctx, fixture.Pool, fixture.Schema); e != nil {
		t.Fatal("receipt capability verifier", e)
	}

	s.CommercialProviderReceiptReader = fixture.Pool
	read := func(c cred, key string, in SubscriptionCheckout) (subscription.ProviderPurchaseReceipt, error) {
		return s.ReadOwnSubscriptionReceipt(ctx, c.id, c.access, key, in)
	}
	expect := func(c cred, key string, in SubscriptionCheckout, state, ord, pay string) {
		t.Helper()
		got, e := read(c, key, in)
		if e != nil || got.State != state || got.OrderID != ord || got.PaymentID != pay {
			t.Fatal("receipt mismatch", got, e)
		}
	}
	deny := func(c cred, key string, in SubscriptionCheckout) {
		t.Helper()
		if _, e := read(c, key, in); e == nil {
			t.Fatal("unexpected receipt")
		}
	}
	expect(ca, basicKey, SubscriptionCheckout{OfferID: "basic-1m"}, "committed", basicOrder, basicPay)
	openProCheckout(t, s)
	oldInput := SubscriptionCheckout{OfferID: "pro-1m-v1"}
	key := identity.NewID("cmd")
	old := checkoutPro(t, s, a, key, oldInput)
	expect(ca, key, oldInput, "committed", old.OrderID, old.PaymentID)
	expect(ca, key, SubscriptionCheckout{OfferID: "pro-3m-v1"}, "key_reused", "", "")
	expect(cb, key, oldInput, "missing", "", "")
	deny(cred{cb.id, ca.access}, key, oldInput)
	capturePro(t, s, old.PaymentID)
	expect(ca, key, oldInput, "committed", old.OrderID, old.PaymentID)
	dynamicFixtureEnabled(t, s)

	exec(`INSERT INTO subscription_commercial_promotions(id,offer_id) VALUES('receipt-promo','pro-annual');
 INSERT INTO subscription_commercial_promotion_revisions(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,base_variant_id,kind,discount_value,payable_rial,label,starts_at,ends_at,total_limit,per_account_limit,eligibility) VALUES
 ('receipt-promo',1,'pro-annual',1,'pro',12,60000000,'pro-annual-r1','fixed_price',3000000,3000000,'تخفیف آزمایش',clock_timestamp()-interval '10 minutes',clock_timestamp()+interval '10 minutes',2,1,'all');
 INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months) VALUES('dynamic-pro-v1','promo-receipt-promo-r1','pro',12,3000000,0);
 INSERT INTO subscription_commercial_promotion_publications(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at,variant_id) SELECT promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at,'promo-receipt-promo-r1' FROM subscription_commercial_promotion_revisions WHERE promotion_id='receipt-promo'`)
	dynInput := SubscriptionCheckout{OfferID: "pro-annual", OfferRevision: "promo-receipt-promo-r1", ExpectedPriceRial: "3000000"}
	dyn := checkoutPro(t, s, b, key, dynInput)
	expect(cb, key, dynInput, "committed", dyn.OrderID, dyn.PaymentID)
	expect(ca, key, oldInput, "committed", old.OrderID, old.PaymentID)
	failKey := identity.NewID("cmd")
	pending := checkoutPro(t, s, a, failKey, dynInput)
	fake := s.Gateway
	if e := s.Process(ctx, "payment", pending.PaymentID); e != nil {
		t.Fatal(e)
	}
	s.Gateway = dynamicTestGateway{Gateway: fake, outcome: "ambiguous"}
	if e := s.Process(ctx, "payment", pending.PaymentID); !errors.Is(e, ErrUnavailable) {
		t.Fatal(e)
	}
	expect(ca, failKey, dynInput, "committed", pending.OrderID, pending.PaymentID)
	s.Gateway = dynamicTestGateway{Gateway: fake, outcome: "mismatch"}
	if e := s.Process(ctx, "payment", pending.PaymentID); !errors.Is(e, ErrConflict) {
		t.Fatal(e)
	}
	expect(ca, failKey, dynInput, "committed", pending.OrderID, pending.PaymentID)
	s.Gateway = dynamicTestGateway{Gateway: fake, outcome: "failed"}
	if e := s.Process(ctx, "payment", pending.PaymentID); e != nil {
		t.Fatal(e)
	}
	expect(ca, failKey, dynInput, "committed", pending.OrderID, pending.PaymentID)
	s.Gateway = fake
	exec(`UPDATE subscription_dynamic_admission SET enabled=false; UPDATE subscription_commercial_promotion_publications SET state='terminated' WHERE promotion_id='receipt-promo'`)
	capturePro(t, s, dyn.PaymentID)
	expect(cb, key, dynInput, "committed", dyn.OrderID, dyn.PaymentID)
	expect(ca, basicKey, SubscriptionCheckout{OfferID: "basic-1m"}, "committed", basicOrder, basicPay)

	// Only the projected view can be read by the NOLOGIN capability; neither
	// credential has direct raw ledger access.
	for _, q := range []string{"SELECT request_hash FROM command_results", "SELECT request_hash FROM subscription_purchase_receipt_source", "SELECT id FROM money_payments"} {
		var dummy any
		if e := fixture.Pool.QueryRow(ctx, q).Scan(&dummy); e == nil {
			t.Fatal("reader exposed raw data")
		}
	}
	var rawGrant bool
	if e := s.DB.QueryRow(ctx, `SELECT has_any_column_privilege($1,'command_results','SELECT')`, fixture.CapRole).Scan(&rawGrant); e != nil || rawGrant {
		t.Fatal("cap raw ledger grant", e)
	}
	raw, _ := json.Marshal(oldInput)
	h := sha256.Sum256(raw)
	malformed := identity.NewID("cmd")
	exec(`INSERT INTO command_results(realm,actor_id,operation,logical_key,request_hash,state,status_code,response) VALUES('provider',$1,'subscription.purchase',$2,$3,'complete',200,jsonb_build_object('order_id',$4::text,'payment_id',$5::text,'private','do not reveal'))`, strconv.FormatInt(a, 10), malformed, h[:], old.OrderID, old.PaymentID)
	deny(ca, malformed, oldInput)
	foreign := identity.NewID("cmd")
	exec(`INSERT INTO command_results(realm,actor_id,operation,logical_key,request_hash,state,status_code,response) VALUES('provider',$1,'subscription.purchase',$2,$3,'complete',200,jsonb_build_object('order_id',$4::text,'payment_id',$5::text))`, strconv.FormatInt(a, 10), foreign, h[:], dyn.OrderID, dyn.PaymentID)
	deny(ca, foreign, oldInput)
	// Actual uncommitted ledger row is invisible; a missing observation must not
	// make a new charge or wake a worker.
	tx, e := s.DB.Begin(ctx)
	if e != nil {
		t.Fatal(e)
	}
	uncommitted := identity.NewID("cmd")
	if _, e = tx.Exec(ctx, `INSERT INTO command_results(realm,actor_id,operation,logical_key,request_hash,state) VALUES('provider',$1,'subscription.purchase',$2,$3,'in_flight')`, strconv.FormatInt(a, 10), uncommitted, h[:]); e != nil {
		t.Fatal(e)
	}
	expect(ca, uncommitted, oldInput, "missing", "", "")
	if e = tx.Rollback(ctx); e != nil {
		t.Fatal(e)
	}

	inflight := identity.NewID("cmd")
	exec(`INSERT INTO command_results(realm,actor_id,operation,logical_key,request_hash,state) VALUES('provider',$1,'subscription.purchase',$2,$3,'in_flight')`, strconv.FormatInt(a, 10), inflight, h[:])
	expect(ca, inflight, oldInput, "in_flight", "", "")
	// Policy loss must not produce an apparently valid receipt.
	exec("DROP POLICY commercial_provider_receipt_read ON subscription_orders")
	deny(ca, key, oldInput)
	exec("CREATE POLICY commercial_provider_receipt_read ON subscription_orders FOR SELECT TO " + fixture.Cap + " USING(true)")
	expect(ca, key, oldInput, "committed", old.OrderID, old.PaymentID)
	exec(`UPDATE auth_sessions SET revoked_at=clock_timestamp() WHERE id=$1`, ca.id)
	deny(ca, key, oldInput)
}
