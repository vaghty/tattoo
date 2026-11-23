package money

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/subscription"
	"vaghty.com/barbers/internal/testfixture"
	"vaghty.com/barbers/migrations"
)

// Reconstruct a committed pre-launch command and its immutable order snapshot.
func historicalBasicPurchase(t *testing.T, s *Store, provider int64, business, key string) string {
	t.Helper()
	ctx := context.Background()
	offer, err := subscription.OfferByID("basic-1m")
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := json.Marshal(offer)
	if err != nil {
		t.Fatal(err)
	}
	result, err := s.Command(ctx, "provider", provider, key, "subscription.purchase", map[string]string{"offer_id": offer.ID}, func(tx pgx.Tx) (any, error) {
		id := identity.NewID("sub")
		if _, err := tx.Exec(ctx, `INSERT INTO subscription_orders(id,business_id,provider_id,catalogue_version,offer_id,offer_snapshot,price_rial,policy_version) VALUES($1,$2,$3,$4,$5,$6,$7,'commerce-test')`, id, business, provider, offer.CatalogueVersion, offer.ID, snapshot, int64(offer.PriceRial)); err != nil {
			return nil, err
		}
		payment, err := s.createPayment(ctx, tx, "provider", provider, "subscription", "", int64(offer.PriceRial), 0)
		if err != nil {
			return nil, err
		}
		if _, err = tx.Exec(ctx, `UPDATE subscription_orders SET payment_id=$2 WHERE id=$1`, id, payment.ID); err != nil {
			return nil, err
		}
		return map[string]string{"order_id": id, "payment_id": payment.ID}, nil
	})
	return decode[map[string]string](t, result, err)["payment_id"]
}

func TestSubscriptionCaptureActivatesAndCreditsAgentOnce(t *testing.T) {
	s, _, provider, business := isolatedPaymentFixture(t, func(_ context.Context, db *pgxpool.Pool) error {
		testfixture.InstallBefore(t, db, "047_")
		return nil
	})
	ctx := context.Background()
	if _, e := s.DB.Exec(ctx, `INSERT INTO subscription_policy_versions(id,approved_gates,recorded_by) VALUES('commerce-test','{"month_activation":true,"campaign":false,"refund":true,"commission":true,"transition":false,"negotiated":false,"attachments":false,"visual_release":true}','test'); UPDATE subscription_controls SET sales_enabled=true,policy_version='commerce-test'`); e != nil {
		t.Fatal(e)
	}
	var agentWallet int64
	if e := s.DB.QueryRow(ctx, `INSERT INTO providers(phone_key,phone_cipher,name,public_id) VALUES($1,$1,'agent wallet',$2) RETURNING id`, []byte(identity.NewID("agent")), identity.NewID("pro")).Scan(&agentWallet); e != nil {
		t.Fatal(e)
	}
	agent := identity.NewID("adm")
	if _, e := s.DB.Exec(ctx, `INSERT INTO admin_staff(id,name,totp_cipher,role) VALUES($1,'Agent',$2,'marketing_agent')`, agent, []byte("test")); e != nil {
		t.Fatal(e)
	}
	if _, e := s.DB.Exec(ctx, `INSERT INTO marketing_agents(staff_id,wallet_provider_id) VALUES($1,$2);`, agent, agentWallet); e != nil {
		t.Fatal(e)
	}
	if _, e := s.DB.Exec(ctx, `INSERT INTO marketing_agent_businesses(business_id,staff_id) VALUES($1,$2)`, business, agent); e != nil {
		t.Fatal(e)
	}
	key := identity.NewID("cmd")
	for _, offerID := range []string{"basic-1m", "basic-3m", "basic-6m", "basic-12m", "basic-free", "pro-monthly-v1"} {
		if _, err := s.PurchaseSubscription(ctx, provider, identity.NewID("cmd"), offerID); !errors.Is(err, ErrUnavailable) {
			t.Fatalf("fresh %s purchase: %v", offerID, err)
		}
	}
	payment := historicalBasicPurchase(t, s, provider, business, key)
	r, e := s.PurchaseSubscription(ctx, provider, key, "basic-1m")
	if replay := decode[map[string]string](t, r, e); replay["payment_id"] != payment {
		t.Fatal("historical purchase replay lost original payment")
	}
	if _, err := s.PurchaseSubscription(ctx, provider, key, "basic-3m"); !errors.Is(err, postgres.ErrKeyReused) {
		t.Fatalf("changed offer replay: %v", err)
	}
	for range 3 {
		if e = s.Process(ctx, "payment", payment); e != nil {
			t.Fatal(e)
		}
	}
	var paid, grants, credits int
	if e = s.DB.QueryRow(ctx, `SELECT (SELECT count(*) FROM subscription_orders WHERE business_id=$1 AND state='paid'),(SELECT count(*) FROM subscription_grants WHERE business_id=$1 AND state='active' AND ends_at>clock_timestamp()),(SELECT count(*) FROM marketing_commissions WHERE staff_id=$2)`, business, agent).Scan(&paid, &grants, &credits); e != nil || paid != 1 || grants != 1 || credits != 1 {
		t.Fatal(paid, grants, credits, e)
	}
	checkBalance(t, s, Account("provider", agentWallet), 2970000)
	checkBalance(t, s, SpendingAccount("provider", provider), 0)
	checkBalance(t, s, "system:subscriptions", 330000)
	renewal := historicalBasicPurchase(t, s, provider, business, identity.NewID("cmd"))
	if err := migrations.Apply(ctx, s.DB); err != nil {
		t.Fatal(err)
	}
	// A stale binary using legacy controls still cannot open a fresh order.
	_, err := s.DB.Exec(ctx, `INSERT INTO subscription_orders(id,business_id,provider_id,catalogue_version,offer_id,offer_snapshot,price_rial,policy_version)
		SELECT $2,business_id,provider_id,catalogue_version,offer_id,offer_snapshot,price_rial,policy_version FROM subscription_orders WHERE payment_id=$1`, renewal, identity.NewID("sub"))
	var retired *pgconn.PgError
	if !errors.As(err, &retired) || retired.Code != "23514" || retired.Message != "retired subscription catalogue" {
		t.Fatalf("retired database admission: %v", err)
	}
	for range 2 {
		if e = s.Process(ctx, "payment", renewal); e != nil {
			t.Fatal(e)
		}
	}
	checkBalance(t, s, Account("provider", agentWallet), 2970000)
	if e = s.DB.QueryRow(ctx, `SELECT count(*) FROM subscription_grants WHERE business_id=$1 AND state='active'`, business).Scan(&grants); e != nil || grants != 2 {
		t.Fatal(grants, e)
	}
}
