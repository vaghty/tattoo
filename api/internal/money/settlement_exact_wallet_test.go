package money

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/publicsite"
)

func completedExactWalletFixture(t *testing.T, wallet int64) (*Store, int64, int64, string, string, string) {
	t.Helper()
	ctx := context.Background()
	s, customer, owner, business := fixture(t)
	id := booking(t, s, customer, business)
	if _, err := s.DB.Exec(ctx, `UPDATE appointments SET status='completed',
	           hold_expires_at=NULL,completed_at=clock_timestamp(),version=5,
	           settlement_requested=true WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	payment := topup(t, s, customer, wallet)
	return s, customer, owner, business, id, payment.ID
}

func TestPayExactSettlementFromWalletReplayAndScope(t *testing.T) {
	s, customer, owner, business, id, payment := completedExactWalletFixture(t, 1200000)
	ctx := context.Background()
	cfg, err := publicsite.New("https://vaghty.test", "vaghty.test")
	if err != nil {
		t.Fatal(err)
	}
	tenant := publicsite.With(ctx, cfg.Site("same.vaghty.test", business, "same", true))
	q, err := s.PreviewExactSettlement(tenant, customer, id)
	if err != nil || q.Due != 1000000 || !q.CanUseWallet {
		t.Fatalf("preview = %+v, %v", q, err)
	}
	key := identity.NewID("exact")
	in := ExactWalletConsent{Version: q.Version, DueRial: q.Due}
	r, err := s.PayExactSettlementFromWallet(tenant, customer, key, id, in)
	if got := decode[exactWalletSettlementResult](t, r, err); got != (exactWalletSettlementResult{BookingID: id, PaidRial: 1000000, State: "paid"}) {
		t.Fatalf("result = %+v", got)
	}
	r, e := s.PayExactSettlementFromWallet(tenant, customer, key, id, in)
	if got := decode[exactWalletSettlementResult](t, r, e); got.PaidRial != q.Due || got.BookingID != id {
		t.Fatalf("replayed result = %+v", got)
	}
	reuse := ExactWalletConsent{Version: q.Version, DueRial: q.Due - 10}
	if _, err = s.PayExactSettlementFromWallet(tenant, customer, key, id, reuse); !errors.Is(err, postgres.ErrKeyReused) {
		t.Fatalf("change same-key amount: %v", err)
	}
	_, other, _, foreign := fixture(t)
	wrongTenant := publicsite.With(ctx, cfg.Site("other.vaghty.test", foreign, "other", true))
	if _, err = s.PayExactSettlementFromWallet(wrongTenant, customer, key, id, in); !errors.Is(err, ErrMissing) {
		t.Fatalf("other tenant replay: %v", err)
	}
	if _, err = s.PayExactSettlementFromWallet(ctx, other, key, id, in); !errors.Is(err, ErrMissing) {
		t.Fatalf("other customer replay: %v", err)
	}
	if _, err = s.PayExactSettlementFromWallet(ctx, customer, identity.NewID("exact"), id, in); !errors.Is(err, ErrConflict) {
		t.Fatalf("new-key stale quote: %v", err)
	}
	checkBalance(t, s, Account("customer", customer), 200000)
	checkBalance(t, s, Account("provider", owner), 1000000)
	assertExactWalletApplied(t, s, id, payment, 1000000, 0, 6)
}

func TestPayExactSettlementFromWalletRejectsStaleAndPending(t *testing.T) {
	s, customer, owner, _, id, payment := completedExactWalletFixture(t, 1200000)
	ctx := context.Background()
	if _, err := s.DB.Exec(ctx, `UPDATE appointments SET offline_rial=200000,collected_rial=200000,version=6 WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	audit := exactReadCounters(t, s, id, customer)
	attempt := func(in ExactWalletConsent) error {
		_, err := s.PayExactSettlementFromWallet(ctx, customer, identity.NewID("exact"), id, in)
		return err
	}
	for _, in := range []ExactWalletConsent{{5, 1000000}, {5, 800000}, {6, 1000000}} {
		if err := attempt(in); !errors.Is(err, ErrConflict) {
			t.Fatalf("stale %+v: %v", in, err)
		}
	}
	pending := identity.NewID("pay")
	if _, err := s.DB.Exec(ctx, `INSERT INTO money_payments(id,realm,actor_id,purpose,booking_id,amount,state)
	                            VALUES($1,'customer',$2,'settlement',$3,800000,'review')`, pending, customer, id); err != nil {
		t.Fatal(err)
	}
	if err := attempt(ExactWalletConsent{6, 800000}); !errors.Is(err, ErrConflict) {
		t.Fatalf("uncertain payment: %v", err)
	}
	audit[1]++ // only the explicit uncertain fixture is new.
	if after := exactReadCounters(t, s, id, customer); after != audit {
		t.Fatalf("rejected consent changed money or appointment: %v -> %v", audit, after)
	}
	checkBalance(t, s, Account("customer", customer), 1200000)
	checkBalance(t, s, Account("provider", owner), 0)
	if _, err := s.DB.Exec(ctx, `UPDATE money_payments SET state='failed' WHERE id=$1`, pending); err != nil {
		t.Fatal(err)
	}
	if err := attempt(ExactWalletConsent{6, 800000}); err != nil {
		t.Fatal(err)
	}
	assertExactWalletApplied(t, s, id, payment, 800000, 200000, 7)
}

func TestPayExactSettlementFromWalletRejectsUnresolvedIssuedToken(t *testing.T) {
	s, customer, owner, _, id, _ := completedExactWalletFixture(t, 1200000)
	ctx := context.Background()
	payment := identity.NewID("pay")
	if _, err := s.DB.Exec(ctx, `INSERT INTO money_payments(id,realm,actor_id,purpose,booking_id,amount,state,token)
	                            VALUES($1,'customer',$2,'settlement',$3,1000000,'failed',$1)`, payment, customer, id); err != nil {
		t.Fatal(err)
	}
	before := exactReadCounters(t, s, id, customer)
	if _, err := s.PreviewExactSettlement(ctx, customer, id); !errors.Is(err, ErrConflict) {
		t.Fatalf("preview with previously issued unresolved token: %v", err)
	}
	if _, err := s.PayExactSettlementFromWallet(ctx, customer, identity.NewID("exact"), id, ExactWalletConsent{5, 1000000}); !errors.Is(err, ErrConflict) {
		t.Fatalf("consent with previously issued unresolved token: %v", err)
	}
	if after := exactReadCounters(t, s, id, customer); after != before {
		t.Fatalf("rejected consent changed money or appointment: %v -> %v", before, after)
	}
	checkBalance(t, s, Account("customer", customer), 1200000)
	checkBalance(t, s, Account("provider", owner), 0)
}

func TestPayExactSettlementFromWalletTwoActiveConsentsPostOnce(t *testing.T) {
	s, customer, owner, _, id, payment := completedExactWalletFixture(t, 2000000)
	ctx := context.Background()
	start := make(chan struct{})
	errs := make(chan error, 2)
	var group sync.WaitGroup
	for range 2 {
		group.Go(func() {
			<-start
			_, err := s.PayExactSettlementFromWallet(ctx, customer, identity.NewID("exact"), id, ExactWalletConsent{5, 1000000})
			errs <- err
		})
	}
	close(start)
	group.Wait()
	close(errs)
	var successful, conflicts int
	for err := range errs {
		switch {
		case err == nil:
			successful++
		case errors.Is(err, ErrConflict):
			conflicts++
		default:
			t.Fatal(err)
		}
	}
	if successful != 1 || conflicts != 1 {
		t.Fatalf("success=%d conflict=%d", successful, conflicts)
	}
	assertExactWalletApplied(t, s, id, payment, 1000000, 0, 6)
	checkBalance(t, s, Account("customer", customer), 1000000)
	checkBalance(t, s, Account("provider", owner), 1000000)
}

func assertExactWalletApplied(t *testing.T, s *Store, id, payment string, online, cash, version int64) {
	t.Helper()
	ctx := context.Background()
	var applied, recordedCash, collected, currentVersion, lot, indexed, posted, count int64
	var requested bool
	var status string
	err := s.DB.QueryRow(ctx, `
		SELECT online_rial,offline_rial,collected_rial,version,settlement_requested,payment_status,
		       (SELECT COALESCE(SUM(amount),0) FROM money_booking_lots
		        WHERE booking_id=$1 AND payment_id=$2),
		       (SELECT COUNT(*) FROM money_payments WHERE booking_id=$1 AND state<>'failed'),
		       (SELECT COALESCE(SUM(amount),0) FROM money_transfers WHERE reference=$1 AND kind='booking.payment'),
		       (SELECT COUNT(*) FROM money_transfers WHERE reference=$1 AND kind='booking.payment')
		  FROM appointments WHERE id=$1`, id, payment).
		Scan(&applied, &recordedCash, &collected, &currentVersion, &requested, &status, &lot, &indexed, &posted, &count)
	if err != nil {
		t.Fatal(err)
	}
	if applied != online || recordedCash != cash || collected != online+cash || currentVersion != version ||
		requested || status != "paid" || lot != online || indexed != 0 || posted != online || count != 1 {
		t.Fatalf("appointment and journal diverged: online=%d cash=%d collected=%d version=%d requested=%t status=%s lot=%d payments=%d posted=%d count=%d",
			applied, recordedCash, collected, currentVersion, requested, status, lot, indexed, posted, count)
	}
}

func TestPayExactSettlementFromWalletPreservesSourceAndRollsBack(t *testing.T) {
	s, customer, owner, _, id, payment := completedExactWalletFixture(t, 900000)
	ctx := context.Background()
	// Represent balance that lacks recognized source provenance; the command
	// must roll back even after the aggregate balance initially looks enough.
	if err := postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		return Transfer(ctx, tx, "unbacked:"+id, "system:clearing", Account("customer", customer),
			100000, "wallet.topup", id)
	}); err != nil {
		t.Fatal(err)
	}
	before := exactReadCounters(t, s, id, customer)
	key := identity.NewID("exact")
	in := ExactWalletConsent{Version: 5, DueRial: 1000000}
	if _, err := s.PayExactSettlementFromWallet(ctx, customer, key, id, in); !errors.Is(err, ErrFunds) {
		t.Fatalf("insufficient sources: %v", err)
	}
	if after := exactReadCounters(t, s, id, customer); after != before {
		t.Fatalf("insufficient source rollback: %v -> %v", before, after)
	}
	var linked, saved bool
	if err := s.DB.QueryRow(ctx, `SELECT
		EXISTS(SELECT 1 FROM money_booking_lots WHERE booking_id=$1 AND payment_id=$2),
		EXISTS(SELECT 1 FROM command_results WHERE operation='settlement.wallet.exact:'||$1 AND logical_key=$3)
	`, id, payment, key).Scan(&linked, &saved); err != nil || linked || saved {
		t.Fatalf("rolled-back writes persisted: lot=%t command=%t (%v)", linked, saved, err)
	}
	checkBalance(t, s, Account("customer", customer), 1000000)
	checkBalance(t, s, Account("provider", owner), 0)
}
