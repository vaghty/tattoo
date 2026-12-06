package money

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

// The existing workspace guard is held once by a synthetic transaction.
// An ordinary Pro operation must wait on that guard, then succeed upon
// retry after it is released. The tests do not create an opposing lock
// order or contact a gateway.
func requireOwnerGuardWait(t *testing.T, s *Store, owner int64, call func(context.Context) error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(context.Background())
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", "shop:"+strconv.FormatInt(owner, 10)); err != nil {
		t.Fatal(err)
	}
	attempt, stop := context.WithTimeout(ctx, 1200*time.Millisecond)
	defer stop()
	if err := call(attempt); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("ordinary Pro operation did not wait for the owner guard: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
}

type ownerGuardGateway struct {
	*fakeGateway
	failVerification bool
	requests         int
}

func (f *ownerGuardGateway) Request(ctx context.Context, id string, amount int64, callback string) (string, error) {
	f.requests++
	return f.fakeGateway.Request(ctx, id, amount, callback)
}

func (f *ownerGuardGateway) Verify(ctx context.Context, id, token string, amount int64) (Capture, error) {
	result, err := f.fakeGateway.Verify(ctx, id, token, amount)
	if err == nil && f.failVerification {
		result.State = "failed"
	}
	return result, err
}

func TestProCheckoutAndCaptureShareWorkspaceOwnerGuard(t *testing.T) {
	t.Run("checkout", func(t *testing.T) {
		s, _, owner, business := paymentLifecycleFixture(t)
		openProCheckout(t, s)
		input := SubscriptionCheckout{OfferID: "pro-1m-v1"}
		key := identity.NewID("key")
		requireOwnerGuardWait(t, s, owner, func(ctx context.Context) error {
			_, err := s.CheckoutSubscription(ctx, owner, key, input)
			return err
		})
		var count int
		if err := s.DB.QueryRow(t.Context(), "SELECT count(*) FROM subscription_orders WHERE business_id=$1", business).Scan(&count); err != nil || count != 0 {
			t.Fatalf("blocked checkout committed an order: %d %v", count, err)
		}
		retryCtx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
		defer cancel()
		ticker := time.NewTicker(20 * time.Millisecond)
		defer ticker.Stop()
		// After cancellation the idempotency lock can briefly remain held
		// while PostgreSQL cleans up. Retry only the original command and
		// only if the previous attempt is reported in flight.
		var first subscriptionCheckoutReceipt
		for {
			result, err := s.CheckoutSubscription(retryCtx, owner, key, input)
			if !errors.Is(err, postgres.ErrInFlight) {
				first = decode[subscriptionCheckoutReceipt](t, result, err)
				break
			}
			select {
			case <-ticker.C:
			case <-retryCtx.Done():
				t.Fatal(retryCtx.Err())
			}
		}
		if replay := checkoutPro(t, s, owner, key, input); replay != first {
			t.Fatal("checkout replay changed the original order")
		}
		if err := s.DB.QueryRow(t.Context(), "SELECT count(*) FROM subscription_orders WHERE business_id=$1", business).Scan(&count); err != nil || count != 1 {
			t.Fatalf("retry expected one order: %d %v", count, err)
		}
	})
	for _, wantState := range []string{"paid", "failed"} {
		t.Run(wantState, func(t *testing.T) {
			s, _, owner, business := paymentLifecycleFixture(t)
			openProCheckout(t, s)
			fake := &ownerGuardGateway{fakeGateway: s.Gateway.(*fakeGateway), failVerification: wantState == "failed"}
			s.Gateway = fake
			first := checkoutPro(t, s, owner, identity.NewID("key"), SubscriptionCheckout{OfferID: "pro-1m-v1"})
			if err := s.Process(t.Context(), "payment", first.PaymentID); err != nil {
				t.Fatal(err)
			}
			assertEffects := func(want int) {
				t.Helper()
				var grants, transfers int
				err := s.DB.QueryRow(t.Context(), `
					SELECT (SELECT count(*) FROM subscription_grants WHERE business_id=$1),
					       (SELECT count(*) FROM money_transfers WHERE reference=$2 AND kind='subscription.capture')`,
					business, first.OrderID).Scan(&grants, &transfers)
				if err != nil || grants != want || transfers != want {
					t.Fatalf("unexpected subscription grant/capture effects: grants=%d transfers=%d want=%d err=%v",
						grants, transfers, want, err)
				}
			}
			requireOwnerGuardWait(t, s, owner, func(ctx context.Context) error {
				return s.Process(ctx, "payment", first.PaymentID)
			})
			assertEffects(0)
			pending, err := s.Payment(t.Context(), "provider", owner, first.PaymentID)
			if err != nil || pending.State != "ready" {
				t.Fatalf("blocked payment lost recoverable state: %v", err)
			}
			capturePro(t, s, first.PaymentID) // retry and replay the same fake transaction
			if wantState == "paid" {
				assertEffects(1)
			} else {
				assertEffects(0)
			}
			payment, err := s.Payment(t.Context(), "provider", owner, first.PaymentID)
			if err != nil || payment.State != wantState || payment.SubscriptionOrderID != first.OrderID || fake.requests != 1 {
				t.Fatalf("retry changed the original order or created another gateway request: %v", err)
			}
		})
	}
}

func TestProCheckoutWithoutWorkspaceDoesNotEnterOwnerGuard(t *testing.T) {
	s, _, _, _ := paymentLifecycleFixture(t)
	openProCheckout(t, s)
	var owner int64
	nonce := identity.NewID("person")
	if err := s.DB.QueryRow(t.Context(),
		"INSERT INTO providers(public_id,phone_key,phone_cipher,name) VALUES($1,$2,$2,'Fixture') RETURNING id",
		nonce, []byte(nonce)).Scan(&owner); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(context.Background())
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", "shop:"+strconv.FormatInt(owner, 10)); err != nil {
		t.Fatal(err)
	}
	attempt, stop := context.WithTimeout(ctx, 1200*time.Millisecond)
	defer stop()
	_, err = s.CheckoutSubscription(attempt, owner, identity.NewID("key"), SubscriptionCheckout{OfferID: "pro-1m-v1"})
	if !errors.Is(err, ErrMissing) {
		t.Fatalf("checkout without an existing workspace should not join the owner guard: %v", err)
	}
}
