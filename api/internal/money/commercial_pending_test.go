package money

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/testfixture"
	"vaghty.com/barbers/migrations"
)

// A historical renewal is not necessarily a first-sale candidate. After the
// catalogue is replaced it must still prevent a second payable order.
func TestCommercialPendingHistoricalRenewalBlocksFreshCheckout(t *testing.T) {
	s, _, provider, business := isolatedPaymentFixture(t, func(_ context.Context, db *pgxpool.Pool) error {
		testfixture.InstallBefore(t, db, "047_")
		return nil
	})
	ctx := context.Background()
	if _, err := s.DB.Exec(ctx, `INSERT INTO subscription_policy_versions(id,approved_gates,recorded_by) VALUES ('commerce-test','{"month_activation":true,"campaign":false,"refund":true,"commission":true,"transition":false,"negotiated":false,"attachments":false,"visual_release":true}','test'); UPDATE subscription_controls SET sales_enabled=true,policy_version='commerce-test'`); err != nil {
		t.Fatal(err)
	}
	first := historicalBasicPurchase(t, s, provider, business, identity.NewID("cmd"))
	if err := s.Process(ctx, "payment", first); err != nil {
		t.Fatal(err)
	}
	if err := s.Process(ctx, "payment", first); err != nil {
		t.Fatal(err)
	}
	oldKey := identity.NewID("cmd")
	renewal := historicalBasicPurchase(t, s, provider, business, oldKey)
	var candidate bool
	if err := s.DB.QueryRow(ctx, `SELECT first_sale_candidate FROM subscription_orders WHERE payment_id=$1`, renewal).Scan(&candidate); err != nil || candidate {
		t.Fatalf("fixture expected unresolved non-first renewal: %v %v", candidate, err)
	}
	if err := migrations.Apply(ctx, s.DB); err != nil {
		t.Fatal(err)
	}
	openProCheckout(t, s)
	if _, err := s.CheckoutSubscription(ctx, provider, identity.NewID("cmd"), SubscriptionCheckout{OfferID: "pro-1m-v1"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("historical pending renewal must block fresh checkout: %v", err)
	}
	var count int
	if err := s.DB.QueryRow(ctx, `SELECT count(*) FROM subscription_orders WHERE provider_id=$1`, provider).Scan(&count); err != nil || count != 2 {
		t.Fatalf("order count changed: %d %v", count, err)
	}
	replay, err := s.PurchaseSubscription(ctx, provider, oldKey, "basic-1m")
	if got := decode[map[string]string](t, replay, err)["payment_id"]; got != renewal {
		t.Fatal("historic receipt changed")
	}
	if err := s.Process(ctx, "payment", renewal); err != nil {
		t.Fatal(err)
	}
	if err := s.Process(ctx, "payment", renewal); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CheckoutSubscription(ctx, provider, identity.NewID("cmd"), SubscriptionCheckout{OfferID: "pro-1m-v1"}); err != nil {
		t.Fatalf("definitive historic recovery must unblock checkout: %v", err)
	}
}
