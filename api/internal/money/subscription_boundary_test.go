package money

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
	"testing"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/migrations"
)

func TestSubscriptionBoundaryPreservesLegacyEvidence(t *testing.T) {
	s, customer, provider, _ := paymentLifecycleFixture(t)
	ctx := context.Background()
	var ids []string
	for _, state := range []string{"created", "ready"} {
		r, e := s.Purchase(ctx, "customer", customer, identity.NewID("key"), PurchaseInput{Amount: "100000"})
		p := decode[Payment](t, r, e)
		if state == "ready" {
			if _, e = s.DB.Exec(ctx, "UPDATE money_payments SET state='ready',token='legacy' WHERE id=$1", p.ID); e != nil {
				t.Fatal(e)
			}
		}
		ids = append(ids, p.ID)
	}
	original := s.Gateway
	g := &purposeGuardGateway{Gateway: original}
	s.Gateway = g
	s.RestrictToSubscriptions()
	for _, purpose := range []string{"topup", "sms", "booking", "settlement"} {
		if _, e := s.createPayment(ctx, nil, "customer", customer, purpose, "", 100000, 0); !errors.Is(e, ErrUnavailable) {
			t.Errorf("created %s: %v", purpose, e)
		}
	}
	for _, id := range ids {
		if _, e := s.Payment(ctx, "customer", customer, id); !errors.Is(e, ErrMissing) {
			t.Fatalf("legacy redirect available: %v", e)
		}
		if e := s.SchedulePaymentVerification(ctx, id); e != nil {
			t.Fatal(e)
		}
		if e := s.Process(ctx, "payment", id); !errors.Is(e, ErrUnavailable) {
			t.Errorf("process: %v", e)
		}
		if e := s.Reconcile(ctx, "payment", id, "fixture", "manual retry"); !errors.Is(e, ErrUnavailable) {
			t.Errorf("reconcile: %v", e)
		}
	}
	for _, kind := range []string{"outgoing", "kyc"} {
		if e := s.Process(ctx, kind, "1"); !errors.Is(e, ErrUnavailable) {
			t.Errorf("%s: %v", kind, e)
		}
	}
	var changed int
	if e := s.DB.QueryRow(ctx, "SELECT count(*) FROM money_payments WHERE attempts<>0 OR state NOT IN ('created','ready')").Scan(&changed); e != nil || changed != 0 || g.requests+g.verifications != 0 {
		t.Fatalf("evidence changed %d gateway %+v err %v", changed, g, e)
	}
	s.Gateway = original
	openProCheckout(t, s)
	p := checkoutPro(t, s, provider, "subscription-only", SubscriptionCheckout{OfferID: "pro-1m-v1"})
	work, e := s.pendingWork(ctx)
	if e != nil || len(work) != 1 || work[0].id != p.PaymentID {
		t.Fatalf("queue: %v %v", work, e)
	}
	if e = s.Process(ctx, "payment", p.PaymentID); e != nil {
		t.Fatal(e)
	}
	const workers = 8
	results := make(chan error, workers)
	for range workers {
		go func() {
			if e := s.SchedulePaymentVerification(ctx, p.PaymentID); e != nil {
				results <- e
				return
			}
			results <- s.Process(ctx, "payment", p.PaymentID)
		}()
	}
	for range workers {
		if e := <-results; e != nil {
			t.Error(e)
		}
	}
	var captures, grants, journal int
	e = s.DB.QueryRow(ctx, `SELECT (SELECT count(*) FROM subscription_captures WHERE payment_id=$1),
 (SELECT count(*) FROM subscription_grants WHERE source_order_id=$2),
 (SELECT count(*) FROM money_transfers WHERE id=$3)`, p.PaymentID, p.OrderID, "capture:"+p.PaymentID).Scan(&captures, &grants, &journal)
	if e != nil || captures != 1 || grants != 1 || journal != 1 {
		t.Fatalf("capture %d grants %d journal %d: %v", captures, grants, journal, e)
	}

	// Rehearse a frozen rollback using a new pool and a newly initialized
	// restricted worker. No down migration, no restoration over committed data.
	snapshot := func(db *pgxpool.Pool) string {
		t.Helper()
		var digest string
		if err := db.QueryRow(ctx, `SELECT md5(jsonb_build_array(
 (SELECT jsonb_agg(to_jsonb(p) ORDER BY id) FROM money_payments p),
 (SELECT jsonb_agg(to_jsonb(c) ORDER BY payment_id) FROM subscription_captures c),
 (SELECT jsonb_agg(to_jsonb(g) ORDER BY id) FROM subscription_grants g),
 (SELECT jsonb_agg(to_jsonb(m) ORDER BY id) FROM money_transfers m)
 )::text)`).Scan(&digest); err != nil {
			t.Fatal(err)
		}
		return digest
	}
	before := snapshot(s.DB)
	pool, err := pgxpool.NewWithConfig(ctx, s.DB.Config())
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err = migrations.Apply(ctx, pool); err != nil {
		t.Fatal(err)
	}
	cold := &Store{DB: pool, Gateway: g, PaymentsEnabled: true}
	cold.RestrictToSubscriptions()
	if work, err := cold.pendingWork(ctx); err != nil || len(work) != 0 {
		t.Fatal("unexpected restart claims", work, err)
	}
	for _, id := range ids {
		if err = cold.Process(ctx, "payment", id); !errors.Is(err, ErrUnavailable) {
			t.Fatal(err)
		}
	}
	if snapshot(pool) != before || g.requests+g.verifications != 0 {
		t.Fatal("restart changed financial history or contacted gateway")
	}
}
