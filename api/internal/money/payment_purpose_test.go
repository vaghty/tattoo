package money

import (
	"context"
	"errors"
	"testing"

	"vaghty.com/barbers/internal/identity"
)

func TestUnknownPurposeCannotCreatePayment(t *testing.T) {
	// No database or gateway is supplied: rejection must precede all effects.
	s := &Store{PaymentsEnabled: true}
	for _, purpose := range []string{"future_subscription", "agent_payout", "", "TOPUP", "future-purpose"} {
		_, err := s.createPayment(context.Background(), nil, "provider", 1, purpose, "", 3300000, 0)
		if !errors.Is(err, ErrInvalid) {
			t.Errorf("purpose %q: got %v, want invalid before any side effect", purpose, err)
		}
	}
}

type purposeGuardGateway struct {
	Gateway
	requests, verifications int
}

func (g *purposeGuardGateway) Request(context.Context, string, int64, string) (string, error) {
	g.requests++
	return "unexpected", ErrUnavailable
}

func (g *purposeGuardGateway) Verify(context.Context, string, string, int64) (Capture, error) {
	g.verifications++
	return Capture{}, ErrUnavailable
}

func TestWorkerRejectsFuturePurposeWithoutFundingWallet(t *testing.T) {
	// This helper creates and later drops its own schema in TEST_DATABASE_URL.
	// Relaxing its constraint simulates a forward-compatible schema deployment;
	// production/applied migration bytes are never changed by this test.
	s, customer, _, _ := paymentLifecycleFixture(t)
	ctx := context.Background()
	if _, err := s.DB.Exec(ctx, `ALTER TABLE money_payments DROP CONSTRAINT money_payments_purpose_check`); err != nil {
		t.Fatal(err)
	}
	gateway := &purposeGuardGateway{Gateway: s.Gateway}
	s.Gateway = gateway
	for _, state := range []string{"created", "ready"} {
		r, err := s.Purchase(ctx, "customer", customer, identity.NewID("key"), PurchaseInput{Amount: "100000"})
		payment := decode[Payment](t, r, err)
		token := ""
		if state == "ready" {
			token = "original-token"
		}
		if _, err = s.DB.Exec(ctx, `UPDATE money_payments SET purpose='future_product',state=$2,token=NULLIF($3,'') WHERE id=$1`, payment.ID, state, token); err != nil {
			t.Fatal(err)
		}
		if err = s.processPayment(ctx, payment.ID); !errors.Is(err, ErrUnavailable) {
			t.Fatalf("future purpose: %v", err)
		}
		var current string
		var lots, transfers int
		if err = s.DB.QueryRow(ctx, `SELECT state,(SELECT count(*) FROM money_lots WHERE payment_id=$1),(SELECT count(*) FROM money_transfers WHERE id=$2) FROM money_payments WHERE id=$1`, payment.ID, "capture:"+payment.ID).Scan(&current, &lots, &transfers); err != nil {
			t.Fatal(err)
		}
		if current != state || lots != 0 || transfers != 0 || gateway.requests != 0 || gateway.verifications != 0 {
			t.Fatalf("unsupported purpose changed evidence or contacted gateway: %s %d %d %+v", current, lots, transfers, gateway)
		}
	}
}
