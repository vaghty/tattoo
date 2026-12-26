package money

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/subscription"
)

func TestCommercialQuoteTransactionScopedFixture(t *testing.T) {
	s, _, provider, _ := paymentLifecycleFixture(t)
	ctx := t.Context()
	openProCheckout(t, s)
	old := checkoutPro(t, s, provider, identity.NewID("cmd"), SubscriptionCheckout{OfferID: "pro-1m-v1"})
	capturePro(t, s, old.PaymentID)
	var newcomer int64
	if err := s.DB.QueryRow(ctx, `INSERT INTO providers(public_id,phone_key,phone_cipher,account_kind) VALUES($1,$2,$2,'business') RETURNING id`, identity.NewID("pro"), []byte(identity.NewID("phone"))).Scan(&newcomer); err != nil {
		t.Fatal(err)
	}
	resolve := func(p int64, id string) (subscription.CommercialResolvedQuote, error) {
		t.Helper()
		tx, err := s.DB.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		q, err := subscription.ResolveCommercialQuoteTx(ctx, tx, p, id, 10)
		if err != nil {
			return q, err
		}
		if err = tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
		return q, nil
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := s.DB.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := resolve(provider, "pro-annual"); !errors.Is(err, subscription.ErrOffer) {
		t.Fatalf("inactive offer error %v", err)
	}
	exec(`UPDATE subscription_commercial_offers SET state='active' WHERE id='pro-annual'`)
	exec(`INSERT INTO subscription_commercial_promotions(id,offer_id) VALUES('new-only','pro-annual');
 INSERT INTO subscription_commercial_promotion_revisions(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,base_variant_id,kind,discount_value,payable_rial,label,starts_at,ends_at,total_limit,per_account_limit,eligibility)
 VALUES('new-only',1,'pro-annual',1,'pro',12,60000000,'pro-annual-r1','fixed_price',3000000,3000000,'fixture',clock_timestamp()-interval '10 minutes',clock_timestamp()+interval '10 minutes',2,1,'new');
 INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months) VALUES('dynamic-pro-v1','promo-new-only-r1','pro',12,3000000,0);
 INSERT INTO subscription_commercial_promotion_publications(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at,variant_id)
 SELECT promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at,'promo-new-only-r1' FROM subscription_commercial_promotion_revisions WHERE promotion_id='new-only'`)
	q, err := resolve(provider, "pro-annual")
	if err != nil || q.Quote.Payable != 60000000 || q.VariantID != "pro-annual-r1" {
		t.Fatalf("existing paid account %#v %v", q, err)
	}
	q, err = resolve(newcomer, "pro-annual")
	if err != nil || q.Quote.Payable != 3000000 || q.VariantID != "promo-new-only-r1" || q.Quote.PromotionID != "new-only" {
		t.Fatalf("new account %#v %v", q, err)
	}
	if err = q.RequireExpected("promo-new-only-r1", 3000000); err != nil {
		t.Fatal(err)
	}
	if err = q.RequireExpected("pro-annual-r1", 3000000); !errors.Is(err, subscription.ErrCommercialQuoteStale) {
		t.Fatal("wrong variant accepted")
	}
	if err = q.RequireExpected("promo-new-only-r1", 3000010); !errors.Is(err, subscription.ErrCommercialQuoteStale) {
		t.Fatal("wrong amount accepted")
	}
	// The stable logical offer lock serializes two resolution transactions. This
	// is lock evidence, not a reservation-capacity test while admission is closed.
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err = subscription.ResolveCommercialQuoteTx(ctx, tx, newcomer, "pro-annual", 10); err != nil {
		t.Fatal(err)
	}
	other, err := s.DB.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Rollback(ctx)
	if _, err = other.Exec(ctx, `SET LOCAL lock_timeout='100ms'`); err != nil {
		t.Fatal(err)
	}
	_, err = subscription.ResolveCommercialQuoteTx(ctx, other, provider, "pro-annual", 10)
	var pgerr *pgconn.PgError
	if !errors.As(err, &pgerr) || pgerr.Code != "55P03" {
		t.Fatalf("offer lock did not serialize: %v", err)
	}
	if err = other.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if err = tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	exec(`UPDATE subscription_commercial_promotion_publications SET state='terminated' WHERE promotion_id='new-only'`)
	after, err := resolve(newcomer, "pro-annual")
	if err != nil || after.Quote.Payable != 60000000 || !errors.Is(after.RequireExpected(q.VariantID, q.Quote.Payable), subscription.ErrCommercialQuoteStale) {
		t.Fatalf("expired quote %#v %v", after, err)
	}
	var orders, reservations int
	if err = s.DB.QueryRow(ctx, `SELECT (SELECT count(*) FROM subscription_orders),(SELECT count(*) FROM subscription_promotion_reservations)`).Scan(&orders, &reservations); err != nil || orders != 1 || reservations != 0 {
		t.Fatalf("read resolver changed records: %d %d %v", orders, reservations, err)
	}
}
