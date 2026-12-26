package money

import (
	"context"
	"crypto/sha256"
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
	"strings"
	"testing"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/subscription"
	"vaghty.com/barbers/internal/testfixture"
	"vaghty.com/barbers/migrations"
)

func TestCommercialProviderPaymentStatusRestrictedLogin(t *testing.T) {
	s, _, a, _ := isolatedPaymentFixture(t, migrations.Apply)
	ctx := t.Context()
	openProCheckout(t, s)
	b := commercialBuyer(t, s)
	makeSession := func(id int64, raw string) (string, [32]byte) {
		session := identity.NewID("session")
		digest := sha256.Sum256([]byte(raw))
		if _, e := s.DB.Exec(ctx, `INSERT INTO auth_sessions(id,realm,provider_id,access_hash) VALUES($1,'provider',$2,$3)`, session, id, digest[:]); e != nil {
			t.Fatal(e)
		}
		return session, digest
	}
	ca, ha := makeSession(a, strings.Repeat("a", 64))
	cb, hb := makeSession(b, strings.Repeat("b", 64))
	old := checkoutPro(t, s, a, identity.NewID("cmd"), SubscriptionCheckout{OfferID: "pro-1m-v1"})
	f := testfixture.ProviderPaymentStatusReader(t, s.DB)
	if e := subscription.VerifyCommercialPaymentStatusReader(ctx, f.Pool, f.Schema); e != nil {
		t.Fatal("capability", e)
	}
	expect := func(state string, token bool) {
		t.Helper()
		v, e := subscription.ReadProviderPaymentObservation(ctx, f.Pool, ca, ha[:], old.PaymentID)
		if e != nil || v.State != state || v.OrderID != old.OrderID || v.PaymentID != old.PaymentID || v.AmountRial != 9900000 || (v.ReadyToken != nil) != token {
			t.Fatalf("status %s, token presence %t, %v", v.State, v.ReadyToken != nil, e)
		}
	}
	expect("created", false)
	if _, e := s.DB.Exec(ctx, "GRANT SELECT(token) ON money_payments TO "+f.Reader); e != nil {
		t.Fatal(e)
	}
	if e := subscription.VerifyCommercialPaymentStatusReader(ctx, f.Pool, f.Schema); e == nil {
		t.Fatal("raw reader drift accepted")
	}
	if _, e := s.DB.Exec(ctx, "REVOKE SELECT(token) ON money_payments FROM "+f.Reader); e != nil {
		t.Fatal(e)
	}
	if e := subscription.VerifyCommercialPaymentStatusReader(ctx, f.Pool, f.Schema); e != nil {
		t.Fatal("restored", e)
	}
	if _, e := subscription.ReadProviderPaymentObservation(ctx, f.Pool, cb, hb[:], old.PaymentID); e == nil {
		t.Fatal("foreign payment")
	}
	if _, e := subscription.ReadProviderPaymentObservation(ctx, f.Pool, ca, hb[:], old.PaymentID); e == nil {
		t.Fatal("foreign digest")
	}
	if _, e := f.Pool.Exec(ctx, `SELECT token FROM money_payments`); e == nil {
		t.Fatal("raw token access")
	}
	if e := s.Process(ctx, "payment", old.PaymentID); e != nil {
		t.Fatal(e)
	}
	expect("ready", true)
	capturePro(t, s, old.PaymentID)
	expect("paid", false)
	if _, e := s.DB.Exec(ctx, `UPDATE auth_sessions SET revoked_at=clock_timestamp() WHERE id=$1`, ca); e != nil {
		t.Fatal(e)
	}
	if _, e := subscription.ReadProviderPaymentObservation(ctx, f.Pool, ca, ha[:], old.PaymentID); e == nil {
		t.Fatal("revoked session")
	}
}

func TestCommercialProviderPaymentStatusHistoricalAndUncertain(t *testing.T) {
	s, _, a, business := isolatedPaymentFixture(t, func(_ context.Context, db *pgxpool.Pool) error { testfixture.InstallBefore(t, db, "047_"); return nil })
	ctx := t.Context()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, e := s.DB.Exec(ctx, q, args...); e != nil {
			t.Fatal(e)
		}
	}
	exec(`INSERT INTO subscription_policy_versions(id,approved_gates,recorded_by) VALUES('commerce-test','{"month_activation":true,"campaign":false,"refund":true,"commission":true,"transition":false,"negotiated":false,"attachments":false,"visual_release":true}','test');UPDATE subscription_controls SET sales_enabled=true,policy_version='commerce-test'`)
	basicPay := historicalBasicPurchase(t, s, a, business, identity.NewID("cmd"))
	for range 3 {
		if e := s.Process(ctx, "payment", basicPay); e != nil {
			t.Fatal(e)
		}
	}
	var basicOrder string
	var basicPrice int64
	if e := s.DB.QueryRow(ctx, `SELECT id,price_rial FROM subscription_orders WHERE payment_id=$1 AND state='paid'`, basicPay).Scan(&basicOrder, &basicPrice); e != nil {
		t.Fatal(e)
	}
	if e := migrations.Apply(ctx, s.DB); e != nil {
		t.Fatal(e)
	}
	session := identity.NewID("session")
	digest := sha256.Sum256([]byte(strings.Repeat("x", 64)))
	exec(`INSERT INTO auth_sessions(id,realm,provider_id,access_hash) VALUES($1,'provider',$2,$3)`, session, a, digest[:])
	f := testfixture.ProviderPaymentStatusReader(t, s.DB)
	if e := subscription.VerifyCommercialPaymentStatusReader(ctx, f.Pool, f.Schema); e != nil {
		t.Fatal(e)
	}
	v, e := subscription.ReadProviderPaymentObservation(ctx, f.Pool, session, digest[:], basicPay)
	if e != nil || v.State != "paid" || v.OrderID != basicOrder || int64(v.AmountRial) != basicPrice || v.ReadyToken != nil {
		t.Fatal("historical basic", v.State, e)
	}
	topup := identity.NewID("pay")
	exec(`INSERT INTO money_payments(id,realm,actor_id,purpose,amount) VALUES($1,'provider',$2,'topup',1000)`, topup, a)
	if _, e := subscription.ReadProviderPaymentObservation(ctx, f.Pool, session, digest[:], topup); !errors.Is(e, subscription.ErrCommercialProviderPaymentStatusMissing) {
		t.Fatal("non-subscription", e)
	}
	dynamicFixtureEnabled(t, s)
	dyn := checkoutPro(t, s, a, identity.NewID("cmd"), dynamicInput("pro-annual", "pro-annual-r1", "60000000"))
	if e := s.Process(ctx, "payment", dyn.PaymentID); e != nil {
		t.Fatal(e)
	}
	fake := s.Gateway
	s.Gateway = dynamicTestGateway{Gateway: fake, outcome: "ambiguous"}
	if e := s.Process(ctx, "payment", dyn.PaymentID); !errors.Is(e, ErrUnavailable) {
		t.Fatal(e)
	}
	v, e = subscription.ReadProviderPaymentObservation(ctx, f.Pool, session, digest[:], dyn.PaymentID)
	if e != nil || v.State != "ready" || v.ReadyToken == nil {
		t.Fatal("ambiguous pending remains own ready observation", v.State, e)
	}
	s.Gateway = dynamicTestGateway{Gateway: fake, outcome: "mismatch"}
	if e := s.Process(ctx, "payment", dyn.PaymentID); !errors.Is(e, ErrConflict) {
		t.Fatal(e)
	}
	v, e = subscription.ReadProviderPaymentObservation(ctx, f.Pool, session, digest[:], dyn.PaymentID)
	if e != nil || v.State != "verifying" || v.ReadyToken != nil {
		t.Fatal("mismatch uncertain status", v.State, e)
	}
}
