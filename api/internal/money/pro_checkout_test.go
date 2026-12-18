package money

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/subscription"
)

func openProCheckout(t *testing.T, s *Store) {
	t.Helper()
	s.ProSalesEnabled = true
	if _, err := s.DB.Exec(context.Background(), `UPDATE subscription_controls SET active_catalogue_version=$1,policy_version=$2,sales_enabled=true WHERE singleton`, subscription.ProCatalogueVersion, subscription.ProPolicyVersion); err != nil {
		t.Fatal(err)
	}
}

func insertProAgent(t *testing.T, s *Store, code string) string {
	t.Helper()
	ctx := context.Background()
	id := identity.NewID("adm")
	if _, err := s.DB.Exec(ctx, `INSERT INTO admin_staff(id,name,totp_cipher,role) VALUES($1,'Referral tester',$2,'marketing_agent')`, id, []byte("fixture")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB.Exec(ctx, `INSERT INTO marketing_agents(staff_id) VALUES($1)`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB.Exec(ctx, `INSERT INTO marketing_referral_codes(code,staff_id) VALUES($1,$2)`, code, id); err != nil {
		t.Fatal(err)
	}
	return id
}

func checkoutPro(t *testing.T, s *Store, provider int64, key string, in SubscriptionCheckout) subscriptionCheckoutReceipt {
	t.Helper()
	out, err := s.CheckoutSubscription(context.Background(), provider, key, in)
	return decode[subscriptionCheckoutReceipt](t, out, err)
}

func capturePro(t *testing.T, s *Store, payment string) {
	t.Helper()
	for range 2 {
		if err := s.Process(context.Background(), "payment", payment); err != nil {
			t.Fatal(err)
		}
	}
}

func TestProCheckoutInvitePrecedenceCaptureIdempotencyAndDeferredWallet(t *testing.T) {
	s, _, provider, business := paymentLifecycleFixture(t)
	ctx := context.Background()
	input := SubscriptionCheckout{OfferID: "pro-24m-v1", InviteCode: "test-invite", ReferralCode: "other-code"}
	if _, err := s.CheckoutSubscription(ctx, provider, "disabled-key", input); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("closed checkout: %v", err)
	}
	agent := insertProAgent(t, s, "test-invite")
	other := insertProAgent(t, s, "other-code")
	openProCheckout(t, s)
	if valid, err := s.ValidProReferral(ctx, "TEST-INVITE"); err != nil || !valid {
		t.Fatalf("public referral not active: %v %v", valid, err)
	}
	if _, err := s.CheckoutSubscription(ctx, provider, "hidden-key-1", input); !errors.Is(err, ErrInvalid) {
		t.Fatalf("hidden term checkout: %v", err)
	}
	s.Pro24MonthEnabled = true
	receipt := checkoutPro(t, s, provider, "same-key-1", input)
	s.Pro24MonthEnabled = false
	if replay := checkoutPro(t, s, provider, "same-key-1", input); replay != receipt {
		t.Fatalf("idempotent replay changed order: %+v", replay)
	}
	if replay := checkoutPro(t, s, provider, "second-tab-2", input); replay != receipt {
		t.Fatalf("new key did not resume pending order: %+v", replay)
	}
	if _, err := s.CheckoutSubscription(ctx, provider, "change-key-1", SubscriptionCheckout{OfferID: "pro-1m-v1"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("payable order not held: %v", err)
	}
	if _, err := s.Payment(ctx, "provider", provider+1, receipt.PaymentID); !errors.Is(err, ErrMissing) {
		t.Fatalf("foreign payment visible: %v", err)
	}
	// Referral attribution is immutable after admission; disabling new intake
	// must not erase the order or its verified payout obligation.
	if _, err := s.DB.Exec(ctx, `UPDATE marketing_referral_codes SET active=false WHERE code='test-invite';UPDATE subscription_controls SET sales_enabled=false WHERE singleton`); err != nil {
		t.Fatal(err)
	}
	s.ProSalesEnabled = false
	if err := s.Process(ctx, "payment", receipt.PaymentID); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 4)
	for range 4 {
		wg.Go(func() { errs <- s.Process(ctx, "payment", receipt.PaymentID) })
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	payment, err := s.Payment(ctx, "provider", provider, receipt.PaymentID)
	if err != nil || payment.State != "paid" || payment.Amount != "237600000" || payment.SubscriptionOrderID != receipt.OrderID {
		t.Fatalf("unexpected payment: %+v %v", payment, err)
	}
	var source, attributed string
	var amount int64
	if err = s.DB.QueryRow(ctx, `SELECT a.source,a.staff_id,c.amount_rial FROM subscription_checkout_attribution a JOIN marketing_pro_commission_accruals c ON c.order_id=a.order_id WHERE a.order_id=$1`, receipt.OrderID).Scan(&source, &attributed, &amount); err != nil || source != "invite" || attributed != agent || attributed == other || amount != 213840000 {
		t.Fatalf("commission evidence: %q %q %d %v", source, attributed, amount, err)
	}
	state, err := (subscription.Store{DB: s.DB}).Owner(ctx, provider)
	if err != nil || state.SalesEnabled || state.Plan != subscription.Pro || state.ProUntil == nil || len(state.Orders) != 1 || state.Orders[0].PaymentID != receipt.PaymentID {
		t.Fatalf("bad owner status: %+v %v", state, err)
	}
	var grants int
	if err = s.DB.QueryRow(ctx, `SELECT count(*) FROM subscription_grants WHERE business_id=$1 AND months=24`, business).Scan(&grants); err != nil || grants != 1 {
		t.Fatalf("grants %d: %v", grants, err)
	}
	var wallet int64
	err = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if _, e := tx.Exec(ctx, `SELECT staff_id FROM marketing_agents WHERE staff_id=$1 FOR UPDATE`, agent); e != nil {
			return e
		}
		if e := tx.QueryRow(ctx, `INSERT INTO providers(phone_key,phone_cipher,public_id,account_kind) VALUES($1,$1,$2,'agent_wallet') RETURNING id`, []byte(agent), identity.NewID("pro")).Scan(&wallet); e != nil {
			return e
		}
		if _, e := tx.Exec(ctx, `UPDATE marketing_agents SET wallet_provider_id=$2 WHERE staff_id=$1`, agent, wallet); e != nil {
			return e
		}
		if e := PostPendingProCommissions(ctx, tx, agent, wallet); e != nil {
			return e
		}
		return PostPendingProCommissions(ctx, tx, agent, wallet)
	})
	if err != nil {
		t.Fatal(err)
	}
	checkBalance(t, s, Account("provider", wallet), 213840000)
	checkBalance(t, s, "system:subscriptions", 23760000)
	checkBalance(t, s, SpendingAccount("provider", provider), 0)
}

func TestProDirectFirstPurchaseConsumesCommissionAndRenewalExtends(t *testing.T) {
	s, _, provider, _ := paymentLifecycleFixture(t)
	ctx := context.Background()
	openProCheckout(t, s)
	insertProAgent(t, s, "valid-manual")
	input := SubscriptionCheckout{OfferID: "pro-9m-v1", InviteCode: "bad!"}
	if _, err := s.CheckoutSubscription(ctx, provider, "bad-referral", input); !errors.Is(err, ErrReferral) {
		t.Fatalf("invalid referral: %v", err)
	}
	first := checkoutPro(t, s, provider, "first-sale-direct", SubscriptionCheckout{OfferID: "pro-1m-v1"})
	capturePro(t, s, first.PaymentID)
	initial, err := (subscription.Store{DB: s.DB}).Owner(ctx, provider)
	if err != nil || initial.ProUntil == nil {
		t.Fatalf("initial pro status: %+v %v", initial, err)
	}
	input = SubscriptionCheckout{OfferID: "pro-9m-v1", ReferralCode: "valid-manual"}
	renewal := checkoutPro(t, s, provider, "renewal-sale", input)
	if replay := checkoutPro(t, s, provider, "renewal-duplicate", input); replay != renewal {
		t.Fatalf("different keys duplicated pending renewal: %+v", replay)
	}
	capturePro(t, s, renewal.PaymentID)
	state, err := (subscription.Store{DB: s.DB, CheckoutConfigured: true}).Owner(ctx, provider)
	if err != nil || !state.SalesEnabled || !state.CheckoutEnabled || state.ProUntil == nil || !state.ProUntil.After(*initial.ProUntil) {
		t.Fatalf("renewal not connected: %+v %v", state, err)
	}
	var firstOrder string
	var accruals int
	if err = s.DB.QueryRow(ctx, `SELECT order_id,(SELECT count(*) FROM marketing_pro_commission_accruals) FROM subscription_account_first_sales WHERE provider_id=$1`, provider).Scan(&firstOrder, &accruals); err != nil || firstOrder != first.OrderID || accruals != 0 {
		t.Fatalf("unexpected first sale %q, %d accruals: %v", firstOrder, accruals, err)
	}
}

func TestObserveCapabilitiesRequiresVerifiedCapture(t *testing.T) {
	s, _, provider, _ := paymentLifecycleFixture(t)
	ctx := context.Background()
	openProCheckout(t, s)
	if _, err := s.DB.Exec(ctx, "UPDATE businesses SET business_type='tattoo' WHERE owner_id=$1", provider); err != nil {
		t.Fatal(err)
	}
	check := func(want string) {
		t.Helper()
		got, err := (subscription.Store{DB: s.DB}).ObserveCapabilities(ctx, provider)
		if err != nil || got.BusinessType == nil || *got.BusinessType != "tattoo" || string(got.ProviderState) != want || got.Mode != "observe" {
			t.Fatalf("want %s: %+v %v", want, got, err)
		}
	}
	order := checkoutPro(t, s, provider, "observe-checkout", SubscriptionCheckout{OfferID: "pro-1m-v1"})
	check("subscription_required")
	capturePro(t, s, order.PaymentID)
	check("allowed")
}
