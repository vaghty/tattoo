package money

import (
	"context"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/subscription"
	"vaghty.com/barbers/internal/testfixture"
	"vaghty.com/barbers/migrations"
)

// Read exact persisted notice output; no fuzzy body, key, recipient or
// navigation assertion. These fixtures never call a vendor.
type subscriptionNotice struct {
	Recipient                    int64
	Kind, Title, Body, Href, Key string
}

func subscriptionNotices(t *testing.T, s *Store) []subscriptionNotice {
	t.Helper()
	ctx := context.Background()
	rows, err := s.DB.Query(ctx, `SELECT provider_id,kind,title,body,href,event_key FROM provider_notifications WHERE kind LIKE 'subscription.%' ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []subscriptionNotice
	for rows.Next() {
		var n subscriptionNotice
		if e := rows.Scan(&n.Recipient, &n.Kind, &n.Title, &n.Body, &n.Href, &n.Key); e != nil {
			t.Fatal(e)
		}
		out = append(out, n)
	}
	if e := rows.Err(); e != nil {
		t.Fatal(e)
	}
	return out
}
func assertSubscriptionNotices(t *testing.T, s *Store, want ...subscriptionNotice) {
	t.Helper()
	got := subscriptionNotices(t, s)
	if len(got) != len(want) {
		t.Fatalf("subscription notice count=%d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("notice %d=%+v want=%+v", i, got[i], want[i])
		}
	}
	var customers, pushes, sms int
	if e := s.DB.QueryRow(context.Background(), `SELECT
 (SELECT count(*) FROM customer_notifications WHERE kind LIKE 'subscription.%'),
 (SELECT count(*) FROM jobs j JOIN provider_notifications n ON j.dedupe_key='notification:push:provider:'||n.id WHERE n.kind LIKE 'subscription.%'),
 (SELECT count(*) FROM sms_notification_events)`).Scan(&customers, &pushes, &sms); e != nil || customers != 0 || pushes != 0 || sms != 0 {
		t.Fatalf("unexpected external or cross-realm output: %d %d %d %v", customers, pushes, sms, e)
	}
}
func expectedSubscriptionNotice(provider int64, order, kind string) subscriptionNotice {
	title := "دسترسی اشتراک ثبت شد"
	body := "برای دیدن وضعیت و مدت دسترسی، بخش اشتراک را باز کنید."
	if kind == "subscription.renewed" {
		title = "تمدید اشتراک ثبت شد"
	}
	if kind == "subscription.payment_failed" {
		title = "پرداخت اشتراک ناموفق بود"
		body = "برای بررسی وضعیت و گزینه‌های موجود، بخش اشتراک را باز کنید."
	}
	return subscriptionNotice{provider, kind, title, body, "/provider/subscription/", "subscription:order:" + order + ":" + kind}
}
func processNoticeConcurrently(t *testing.T, s *Store, payment string) {
	t.Helper()
	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for range 8 {
		wg.Go(func() { errs <- s.Process(context.Background(), "payment", payment) })
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		if e != nil {
			t.Fatal(e)
		}
	}
	// Each contender may legitimately skip the contended operation; verify
	// repeat/replay after the winner releases the existing worker lock.
	if e := s.Process(context.Background(), "payment", payment); e != nil {
		t.Fatal(e)
	}
}
func TestSubscriptionNoticeVerifiedActivationRenewalAndReactivation(t *testing.T) {
	s, _, provider, business := paymentLifecycleFixture(t)
	s.subscriptionOnly = true
	openProCheckout(t, s)
	ctx := context.Background()
	var baseRevision int64
	if e := s.DB.QueryRow(ctx, `SELECT COALESCE((SELECT revision FROM provider_notification_revisions WHERE provider_id=$1),0)`, provider).Scan(&baseRevision); e != nil {
		t.Fatal(e)
	}
	first := checkoutPro(t, s, provider, identity.NewID("cmd"), SubscriptionCheckout{OfferID: "pro-1m-v1"})
	assertSubscriptionNotices(t, s)
	if e := s.Process(ctx, "payment", first.PaymentID); e != nil {
		t.Fatal(e)
	}
	assertSubscriptionNotices(t, s)
	processNoticeConcurrently(t, s, first.PaymentID)
	activation := expectedSubscriptionNotice(provider, first.OrderID, "subscription.activated")
	assertSubscriptionNotices(t, s, activation)
	renewal := checkoutPro(t, s, provider, identity.NewID("cmd"), SubscriptionCheckout{OfferID: "pro-1m-v1"})
	if e := s.Process(ctx, "payment", renewal.PaymentID); e != nil {
		t.Fatal(e)
	}
	processNoticeConcurrently(t, s, renewal.PaymentID)
	extension := expectedSubscriptionNotice(provider, renewal.OrderID, "subscription.renewed")
	assertSubscriptionNotices(t, s, activation, extension)
	// A third early renewal must use the connected chain (first + second).
	third := checkoutPro(t, s, provider, identity.NewID("cmd"), SubscriptionCheckout{OfferID: "pro-1m-v1"})
	capturePro(t, s, third.PaymentID)
	thirdNotice := expectedSubscriptionNotice(provider, third.OrderID, "subscription.renewed")
	assertSubscriptionNotices(t, s, activation, extension, thirdNotice)
	// Existing explicit revocation is not expiry. A subsequent fresh grant
	// must not be mislabeled as renewal merely because history contains a sale.
	if _, e := s.DB.Exec(ctx, `UPDATE subscription_grants SET state='revoked',reversal_reference='test:'||id,reversal_reason='synthetic reversal' WHERE business_id=$1`, business); e != nil {
		t.Fatal(e)
	}
	assertSubscriptionNotices(t, s, activation, extension, thirdNotice)
	fresh := checkoutPro(t, s, provider, identity.NewID("cmd"), SubscriptionCheckout{OfferID: "pro-1m-v1"})
	capturePro(t, s, fresh.PaymentID)
	assertSubscriptionNotices(t, s, activation, extension, thirdNotice, expectedSubscriptionNotice(provider, fresh.OrderID, "subscription.activated"))
	if _, e := s.DB.Exec(ctx, `UPDATE money_payments SET state=state WHERE purpose='subscription'`); e != nil {
		t.Fatal(e)
	}
	assertSubscriptionNotices(t, s, activation, extension, thirdNotice, expectedSubscriptionNotice(provider, fresh.OrderID, "subscription.activated"))
	var rev int64
	if e := s.DB.QueryRow(ctx, `SELECT revision FROM provider_notification_revisions WHERE provider_id=$1`, provider).Scan(&rev); e != nil || rev != baseRevision+4 {
		t.Fatal("wrong owner revision", rev, e)
	}
	owner, e := (subscription.Store{DB: s.DB}).Owner(ctx, provider)
	if e != nil || !owner.Effective || owner.Plan != subscription.Pro {
		t.Fatal("notice changed entitlement", e)
	}
}

type subscriptionNoticeGateway struct {
	Gateway
	outcome string
}

func (g subscriptionNoticeGateway) Verify(ctx context.Context, id, token string, n int64) (Capture, error) {
	switch g.outcome {
	case "failed":
		return Capture{State: "failed"}, nil
	case "ambiguous":
		return Capture{}, ErrUnavailable
	case "mismatch":
		return Capture{}, ErrConflict
	default:
		return g.Gateway.Verify(ctx, id, token, n)
	}
}

func TestSubscriptionNoticeFailedOnlyAfterDefiniteVerification(t *testing.T) {
	s, _, provider, _ := paymentLifecycleFixture(t)
	s.subscriptionOnly = true
	openProCheckout(t, s)
	ctx := context.Background()
	r := checkoutPro(t, s, provider, identity.NewID("cmd"), SubscriptionCheckout{OfferID: "pro-1m-v1"})
	baseGateway := s.Gateway
	if e := s.Process(ctx, "payment", r.PaymentID); e != nil {
		t.Fatal(e)
	}
	s.Gateway = subscriptionNoticeGateway{baseGateway, "ambiguous"}
	if e := s.Process(ctx, "payment", r.PaymentID); e == nil {
		t.Fatal("ambiguous response falsely accepted")
	}
	assertSubscriptionNotices(t, s)
	s.Gateway = subscriptionNoticeGateway{baseGateway, "mismatch"}
	if e := s.Process(ctx, "payment", r.PaymentID); e == nil {
		t.Fatal("mismatch falsely accepted")
	}
	assertSubscriptionNotices(t, s)
	s.Gateway = subscriptionNoticeGateway{baseGateway, "failed"}
	processNoticeConcurrently(t, s, r.PaymentID)
	fail := expectedSubscriptionNotice(provider, r.OrderID, "subscription.payment_failed")
	assertSubscriptionNotices(t, s, fail)
	var order, payment string
	var grants, captures int
	if e := s.DB.QueryRow(ctx, `SELECT o.state,p.state,(SELECT count(*) FROM subscription_grants),(SELECT count(*) FROM subscription_captures) FROM subscription_orders o JOIN money_payments p ON p.id=o.payment_id WHERE o.id=$1`, r.OrderID).Scan(&order, &payment, &grants, &captures); e != nil || order != "failed" || payment != "failed" || grants != 0 || captures != 0 {
		t.Fatal("definite failure evidence", order, payment, grants, captures, e)
	}
	// A failed order alone with a stale/absent verified token isn't enough.
	r2 := checkoutPro(t, s, provider, identity.NewID("cmd"), SubscriptionCheckout{OfferID: "pro-1m-v1"})
	if _, e := s.DB.Exec(ctx, `UPDATE subscription_orders SET state='failed' WHERE id=$1`, r2.OrderID); e != nil {
		t.Fatal(e)
	}
	if _, e := s.DB.Exec(ctx, `UPDATE money_payments SET state='failed',error_code='gateway.failed' WHERE id=$1`, r2.PaymentID); e != nil {
		t.Fatal(e)
	}
	assertSubscriptionNotices(t, s, fail)
}

func TestSubscriptionNoticeRollbackAndHistoricalUpgrade(t *testing.T) {
	s, _, provider, _ := isolatedPaymentFixture(t, func(_ context.Context, db *pgxpool.Pool) error {
		testfixture.InstallBefore(t, db, "085_")
		return nil
	})
	s.subscriptionOnly = true
	openProCheckout(t, s)
	ctx := context.Background()
	old := checkoutPro(t, s, provider, identity.NewID("cmd"), SubscriptionCheckout{OfferID: "pro-1m-v1"})
	capturePro(t, s, old.PaymentID)
	assertSubscriptionNotices(t, s)
	if e := migrations.Apply(ctx, s.DB); e != nil {
		t.Fatal(e)
	}
	if e := migrations.Apply(ctx, s.DB); e != nil {
		t.Fatal(e)
	}
	assertSubscriptionNotices(t, s)
	if e := s.Process(ctx, "payment", old.PaymentID); e != nil {
		t.Fatal(e)
	}
	assertSubscriptionNotices(t, s)
	// New processing after install may extend a historical paid term, but
	// installing the migration must never populate old inbox or remote jobs.
	r := checkoutPro(t, s, provider, identity.NewID("cmd"), SubscriptionCheckout{OfferID: "pro-1m-v1"})
	if e := s.Process(ctx, "payment", r.PaymentID); e != nil {
		t.Fatal(e)
	}
	if _, e := s.DB.Exec(ctx, `CREATE FUNCTION zz_test_subscription_notice_rollback() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN
 IF NEW.state='paid' AND OLD.state IS DISTINCT FROM NEW.state THEN RAISE EXCEPTION 'synthetic commit rollback'; END IF; RETURN NULL; END $$;
 CREATE CONSTRAINT TRIGGER zz_test_subscription_notice_rollback AFTER UPDATE OF state ON money_payments DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION zz_test_subscription_notice_rollback()`); e != nil {
		t.Fatal(e)
	}
	if e := s.Process(ctx, "payment", r.PaymentID); e == nil {
		t.Fatal("synthetic commit should roll back")
	}
	assertSubscriptionNotices(t, s)
	var order, payment string
	var grants, captures, journal int
	if e := s.DB.QueryRow(ctx, `SELECT o.state,p.state,(SELECT count(*) FROM subscription_grants WHERE source_order_id=o.id),(SELECT count(*) FROM subscription_captures WHERE order_id=o.id),(SELECT count(*) FROM money_transfers WHERE id='capture:'||p.id) FROM subscription_orders o JOIN money_payments p ON p.id=o.payment_id WHERE o.id=$1`, r.OrderID).Scan(&order, &payment, &grants, &captures, &journal); e != nil || order != "awaiting_payment" || payment != "ready" || grants != 0 || captures != 0 || journal != 0 {
		t.Fatal("financial rollback changed evidence", order, payment, grants, captures, journal, e)
	}
	if _, e := s.DB.Exec(ctx, `DROP TRIGGER zz_test_subscription_notice_rollback ON money_payments; DROP FUNCTION zz_test_subscription_notice_rollback()`); e != nil {
		t.Fatal(e)
	}
	capturePro(t, s, r.PaymentID)
	assertSubscriptionNotices(t, s, expectedSubscriptionNotice(provider, r.OrderID, "subscription.renewed"))
	// Synthetic contradictory paid state without owned, immutable capture,
	// active grant and journal must never be treated as entitlement.
	malformed := checkoutPro(t, s, provider, identity.NewID("cmd"), SubscriptionCheckout{OfferID: "pro-1m-v1"})
	if e := s.Process(ctx, "payment", malformed.PaymentID); e != nil {
		t.Fatal(e)
	}
	if _, e := s.DB.Exec(ctx, `UPDATE money_payments SET state='paid',external_id='synthetic-unbound' WHERE id=$1`, malformed.PaymentID); e != nil {
		t.Fatal(e)
	}
	assertSubscriptionNotices(t, s, expectedSubscriptionNotice(provider, r.OrderID, "subscription.renewed"))
}

func TestSubscriptionNoticeRemotePolicyIsInboxOnly(t *testing.T) {
	s, _, _, _ := paymentLifecycleFixture(t)
	ctx := context.Background()
	for _, kind := range []any{
		"subscription.activated", "subscription.renewed", "subscription.payment_failed",
		"subscription.expired", "subscription.expiring.7d", "subscription.expiring.24h",
		"subscription.future-unapproved", "subscription.",
		"appointment.payment", "appointment.settlement_requested", "booking_request.payment_failed_retryable", "custom_booking_request.payment_failed_retryable", "system.test", nil,
	} {
		var allowed bool
		if e := s.DB.QueryRow(ctx, `SELECT notification_remote_kind_allowed($1::text)`, kind).Scan(&allowed); e != nil || allowed {
			t.Fatalf("unapproved kind admitted %v: %v %v", kind, allowed, e)
		}
	}
	for _, kind := range []string{"appointment.confirmed", "booking_request.offered", "review.created"} {
		var allowed bool
		if e := s.DB.QueryRow(ctx, `SELECT notification_remote_kind_allowed($1::text)`, kind).Scan(&allowed); e != nil || !allowed {
			t.Fatalf("existing behavior changed for %s: %v %v", kind, allowed, e)
		}
	}
	var found, definer int
	if e := s.DB.QueryRow(ctx, `SELECT count(*),count(*) FILTER(WHERE prosecdef) FROM pg_proc p JOIN pg_namespace n ON n.oid=p.pronamespace WHERE n.nspname=current_schema() AND proname IN ('subscription_payment_inbox_notice','subscription_manual_inbox_notice','notification_remote_kind_allowed')`).Scan(&found, &definer); e != nil || found != 3 || definer != 0 {
		t.Fatal("unexpected function security", found, definer, e)
	}
}
