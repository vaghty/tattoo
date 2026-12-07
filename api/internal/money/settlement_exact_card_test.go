package money

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

func cardFixture(t *testing.T) (*Store, int64, int64, string, string, string) {
	t.Helper()
	s, customer, owner, business, id, wallet := completedExactWalletFixture(t, 1200000)
	ctx := context.Background()
	payment := identity.NewID("pay")
	if _, err := s.DB.Exec(ctx, `WITH payment AS (
		INSERT INTO money_payments(id,realm,actor_id,purpose,booking_id,amount,token,state)
		VALUES($1,'customer',$2,'settlement_exact_card',$3,1000000,$1,'ready') RETURNING id
	) INSERT INTO exact_card_settlement_intents(payment_id,booking_id,business_id,customer_id,provider_id,booking_version,amount_rial)
	   SELECT id,$3,$4,$2,$5,5,1000000 FROM payment`, payment, customer, id, business, owner); err != nil {
		t.Fatal(err)
	}
	return s, customer, owner, id, wallet, payment
}

func TestExactCardPostingUsesOnlyCardSourceAndReplays(t *testing.T) {
	s, customer, owner, id, older, payment := cardFixture(t)
	ctx := context.Background()
	proof := Capture{State: "paid", Amount: 1000000, Reference: "fake-proof:" + payment, Fee: 1000}
	if supportedPaymentPurpose(exactCardPurpose) {
		t.Fatal("unreviewed purpose was enabled in legacy worker")
	}
	start := make(chan struct{})
	type outcome struct {
		disposition exactCaptureDisposition
		err         error
	}
	results := make(chan outcome, 2)
	var group sync.WaitGroup
	for range 2 {
		group.Go(func() {
			<-start
			d, err := s.postVerifiedExactCard(ctx, payment, payment, proof)
			results <- outcome{d, err}
		})
	}
	close(start)
	group.Wait()
	close(results)
	counts := map[exactCaptureDisposition]int{}
	for r := range results {
		if r.err != nil {
			t.Fatal(r.err)
		}
		counts[r.disposition]++
	}
	if counts[exactCaptureApply] != 1 || counts[exactCaptureReplay] != 1 {
		t.Fatalf("outcomes=%v", counts)
	}
	conflicting := proof
	conflicting.Fee++
	if _, err := s.postVerifiedExactCard(ctx, payment, payment, conflicting); !errors.Is(err, ErrConflict) {
		t.Fatalf("changed paid replay fee: %v", err)
	}
	checkBalance(t, s, Account("customer", customer), 1200000)
	checkBalance(t, s, Account("provider", owner), 1000000)
	var appointment, cardAvailable, olderAvailable, cardLinked, otherLinked, posted, fees int64
	err := s.DB.QueryRow(ctx, `SELECT a.collected_rial,
	   (SELECT available FROM money_lots WHERE payment_id=$2),
	   (SELECT available FROM money_lots WHERE payment_id=$3),
	   (SELECT COALESCE(SUM(amount),0) FROM money_booking_lots WHERE payment_id=$2 AND booking_id=$1),
	   (SELECT COUNT(*) FROM money_booking_lots WHERE payment_id<>$2 AND booking_id=$1),
	   (SELECT COALESCE(SUM(amount),0) FROM money_transfers WHERE id='exact-card:'||$2 AND debit='system:clearing'),
	   (SELECT COALESCE(SUM(amount),0) FROM money_transfers WHERE id='fee:'||$2)
	   FROM appointments a WHERE a.id=$1`, id, payment, older).
		Scan(&appointment, &cardAvailable, &olderAvailable, &cardLinked, &otherLinked, &posted, &fees)
	if err != nil || appointment != 1000000 || cardAvailable != 0 || olderAvailable != 1200000 ||
		cardLinked != 1000000 || otherLinked != 0 || posted != 1000000 || fees != 1000 {
		t.Fatalf("receipt=%d card available=%d old available=%d card link=%d other links=%d posted=%d fee=%d (%v)",
			appointment, cardAvailable, olderAvailable, cardLinked, otherLinked, posted, fees, err)
	}
}

func TestExactCardPostingLeavesChangedAmountForReview(t *testing.T) {
	s, customer, owner, id, _, payment := cardFixture(t)
	ctx := context.Background()
	if _, err := s.DB.Exec(ctx, `UPDATE appointments SET offline_rial=200000,collected_rial=200000,version=6 WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	before := exactReadCounters(t, s, id, customer)
	proof := Capture{State: "paid", Amount: 1000000, Reference: "fake-proof:" + payment}
	if _, err := s.postVerifiedExactCard(ctx, payment, "not-the-recorded-token", proof); !errors.Is(err, ErrConflict) {
		t.Fatalf("mismatched token: %v", err)
	}
	out, err := s.postVerifiedExactCard(ctx, payment, payment, proof)
	if out != exactCaptureReview || err != nil {
		t.Fatalf("changed balance: %d %v", out, err)
	}
	// Retry from a fresh DB transaction; observe the same durable review.
	out, err = s.postVerifiedExactCard(ctx, payment, payment, proof)
	if out != exactCaptureReview || err != nil {
		t.Fatalf("review retry: %d %v", out, err)
	}
	var state, reference string
	var reviewRows int
	if err := s.DB.QueryRow(ctx, `SELECT p.state,p.external_id,
		(SELECT COUNT(*) FROM exact_card_settlement_reviews WHERE payment_id=$1 AND verified_rial=p.amount)
		FROM money_payments p WHERE p.id=$1`, payment).Scan(&state, &reference, &reviewRows); err != nil || state != "review" || reference != proof.Reference || reviewRows != 1 {
		t.Fatalf("durable review state %s reference match=%t rows=%d (%v)", state, reference == proof.Reference, reviewRows, err)
	}
	if got := exactReadCounters(t, s, id, customer); got != before {
		t.Fatalf("review changed state: %v -> %v", before, got)
	}
	checkBalance(t, s, Account("customer", customer), 1200000)
	checkBalance(t, s, Account("provider", owner), 0)
}

func TestExactCardDuplicateReferenceRollsBackSourceAndJournal(t *testing.T) {
	s, customer, owner, id, previous, payment := cardFixture(t)
	ctx := context.Background()
	var alreadySeen string
	if err := s.DB.QueryRow(ctx, `SELECT external_id FROM money_payments WHERE id=$1`, previous).Scan(&alreadySeen); err != nil {
		t.Fatal(err)
	}
	before := exactReadCounters(t, s, id, customer)
	proof := Capture{State: "paid", Amount: 1000000, Reference: alreadySeen}
	if _, err := s.postVerifiedExactCard(ctx, payment, payment, proof); err == nil {
		t.Fatal("unexpected success with previous card ref")
	}
	if got := exactReadCounters(t, s, id, customer); got != before {
		t.Fatalf("failed transaction did not roll back: %v -> %v", before, got)
	}
	checkBalance(t, s, Account("customer", customer), 1200000)
	checkBalance(t, s, Account("provider", owner), 0)
	// The attempted, uncommitted source should be entirely absent.
	if err := postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		var n int
		if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM money_booking_lots WHERE booking_id=$1`, id).Scan(&n); err != nil {
			return err
		}
		if n != 0 {
			t.Fatalf("linked sources after failed reference: %d", n)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestExactCardTermsRemainBoundToConsent(t *testing.T) {
	s, customer, owner, id, _, payment := cardFixture(t)
	ctx := context.Background()
	if _, err := s.DB.Exec(ctx, `UPDATE exact_card_settlement_intents SET amount_rial=200000 WHERE payment_id=$1`, payment); err == nil {
		t.Fatal("immutable consent changed")
	}
	if _, err := s.DB.Exec(ctx, `UPDATE money_payments SET amount=200000 WHERE id=$1`, payment); err != nil {
		t.Fatal(err)
	}
	before := exactReadCounters(t, s, id, customer)
	proof := Capture{State: "paid", Amount: 200000, Reference: "fake-proof:" + payment}
	if _, err := s.postVerifiedExactCard(ctx, payment, payment, proof); !errors.Is(err, ErrMissing) {
		t.Fatalf("changed gateway row did not fail its immutable terms check: %v", err)
	}
	if got := exactReadCounters(t, s, id, customer); got != before {
		t.Fatalf("binding failure wrote data: %v -> %v", before, got)
	}
	checkBalance(t, s, Account("customer", customer), 1200000)
	checkBalance(t, s, Account("provider", owner), 0)
}

func TestExactCardReviewCannotAutomaticallyApplyAfterBlockerClears(t *testing.T) {
	s, customer, owner, id, _, payment := cardFixture(t)
	ctx := context.Background()
	blocking := identity.NewID("pay")
	if _, err := s.DB.Exec(ctx, `INSERT INTO money_payments(id,realm,actor_id,purpose,booking_id,amount,state)
	                            VALUES($1,'customer',$2,'settlement',$3,1000000,'review')`, blocking, customer, id); err != nil {
		t.Fatal(err)
	}
	proof := Capture{State: "paid", Amount: 1000000, Reference: "fake-proof:" + payment, Fee: 1000}
	if out, err := s.postVerifiedExactCard(ctx, payment, payment, proof); out != exactCaptureReview || err != nil {
		t.Fatalf("record review: %d %v", out, err)
	}
	if _, err := s.DB.Exec(ctx, `UPDATE money_payments SET state='failed' WHERE id=$1`, blocking); err != nil {
		t.Fatal(err)
	}
	before := exactReadCounters(t, s, id, customer)
	if out, err := s.postVerifiedExactCard(ctx, payment, payment, proof); out != exactCaptureReview || err != nil {
		t.Fatalf("replayed held review: %d %v", out, err)
	}
	proof.Fee++
	if _, err := s.postVerifiedExactCard(ctx, payment, payment, proof); !errors.Is(err, ErrConflict) {
		t.Fatalf("inconsistent evidence replay: %v", err)
	}
	if got := exactReadCounters(t, s, id, customer); got != before {
		t.Fatalf("review replay mutated ledger: %v -> %v", before, got)
	}
	checkBalance(t, s, Account("customer", customer), 1200000)
	checkBalance(t, s, Account("provider", owner), 0)
}
