package money

import (
	"context"
	"errors"
	"testing"
	"time"

	"vaghty.com/barbers/internal/identity"
)

func TestExactGatewayVerifiedCaptureDispositions(t *testing.T) {
	intent := exactGatewayIntent{version: 7, amount: 700000}
	snap := exactSettlementSnapshot{status: "completed", paymentMode: "wallet", requested: true,
		version: 7, total: 1000000, online: 200000, cash: 100000}
	proof := Capture{State: "paid", Reference: "fake-ref", Amount: 700000, Fee: 1000}
	for _, tc := range []struct {
		name   string
		want   exactCaptureDisposition
		change func(*exactGatewayIntent, *exactSettlementSnapshot, *Capture)
	}{
		{"same consent and paid proof", exactCaptureApply, nil},
		{"unconfirmed gateway", exactCaptureWait, func(_ *exactGatewayIntent, _ *exactSettlementSnapshot, p *Capture) { p.State = "pending" }},
		{"negative gateway state is not a receipt", exactCaptureWait, func(_ *exactGatewayIntent, _ *exactSettlementSnapshot, p *Capture) { p.State = "failed" }},
		{"late after cash changed", exactCaptureReview, func(_ *exactGatewayIntent, s *exactSettlementSnapshot, _ *Capture) { s.cash += 100000; s.version++ }},
		{"same due but stale version", exactCaptureReview, func(_ *exactGatewayIntent, s *exactSettlementSnapshot, _ *Capture) { s.version++ }},
		{"same version but inconsistent amount", exactCaptureReview, func(_ *exactGatewayIntent, s *exactSettlementSnapshot, _ *Capture) { s.cash += 100000 }},
		{"linked request withdrawn", exactCaptureReview, func(_ *exactGatewayIntent, s *exactSettlementSnapshot, _ *Capture) { s.requested = false }},
		{"another unresolved attempt", exactCaptureReview, func(_ *exactGatewayIntent, s *exactSettlementSnapshot, _ *Capture) { s.pending = true }},
		{"the booking is no longer completed", exactCaptureReview, func(_ *exactGatewayIntent, s *exactSettlementSnapshot, _ *Capture) { s.status = "cancelled" }},
		{"gateway reported a different amount", exactCaptureReview, func(_ *exactGatewayIntent, _ *exactSettlementSnapshot, p *Capture) { p.Amount++ }},
		{"unexpected amount surplus", exactCaptureReview, func(_ *exactGatewayIntent, _ *exactSettlementSnapshot, p *Capture) { p.Surplus = 10 }},
		{"missing receipt reference", exactCaptureReview, func(_ *exactGatewayIntent, _ *exactSettlementSnapshot, p *Capture) { p.Reference = "" }},
		{"late same receipt after booking update", exactCaptureReplay, func(i *exactGatewayIntent, s *exactSettlementSnapshot, p *Capture) {
			i.appliedReference = p.Reference
			s.version++
			s.requested = false
		}},
		{"never replace an accounted reference", exactCaptureReview, func(i *exactGatewayIntent, _ *exactSettlementSnapshot, _ *Capture) {
			i.appliedReference = "original-ref"
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			i, s, p := intent, snap, proof
			if tc.change != nil {
				tc.change(&i, &s, &p)
			}
			if got := decideExactGatewayCapture(i, s, p); got != tc.want {
				t.Fatalf("got %d want %d", got, tc.want)
			}
		})
	}
}

type delayedLocalCapture struct {
	*fakeGateway
	entered chan struct{}
	release chan struct{}
}

func (f delayedLocalCapture) Verify(ctx context.Context, id, token string, amount int64) (Capture, error) {
	select {
	case f.entered <- struct{}{}:
	case <-ctx.Done():
		return Capture{}, ctx.Err()
	}
	select {
	case <-f.release:
	case <-ctx.Done():
		return Capture{}, ctx.Err()
	}
	return f.fakeGateway.Verify(ctx, id, token, amount)
}

func TestGatewayDelayBlocksNewExactConsentAndAppliesOnce(t *testing.T) {
	s, customer, owner, _, id, priorWallet := completedExactWalletFixture(t, 1200000)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	f := delayedLocalCapture{fakeGateway: s.Gateway.(*fakeGateway), entered: make(chan struct{}, 2), release: make(chan struct{})}
	s.Gateway = f
	quote, err := s.PreviewExactSettlement(ctx, customer, id)
	if err != nil {
		t.Fatal(err)
	}
	r, err := s.Fund(ctx, customer, identity.NewID("legacy"), id, FundInput{Wallet: "0", Topup: "1000000", Settlement: true})
	pending := decode[Funding](t, r, err)
	if pending.PaymentID == "" || pending.State != "pending" {
		t.Fatalf("not pending: %+v", pending)
	}
	if err := s.Process(ctx, "payment", pending.PaymentID); err != nil {
		t.Fatal(err)
	}

	result := make(chan error, 1)
	go func() { result <- s.Process(ctx, "payment", pending.PaymentID) }()
	defer func() { cancel(); <-result }()
	select {
	case <-f.entered:
	case <-ctx.Done():
		t.Fatal("fake verifier did not enter before deadline")
	}
	if err := s.Process(ctx, "payment", pending.PaymentID); err != nil {
		t.Fatal(err)
	}
	select {
	case <-f.entered:
		t.Fatal("same payment was verified concurrently despite worker lock")
	default:
	}
	// The outstanding payment owns collection while verification is delayed.
	if _, err := s.PreviewExactSettlement(ctx, customer, id); !errors.Is(err, ErrConflict) {
		t.Fatalf("preview after attempt: %v", err)
	}
	if _, err := s.PayExactSettlementFromWallet(ctx, customer, identity.NewID("key"), id,
		ExactWalletConsent{Version: quote.Version, DueRial: quote.Due}); !errors.Is(err, ErrConflict) {
		t.Fatalf("new wallet consent while gateway in flight: %v", err)
	}
	checkBalance(t, s, Account("customer", customer), 1200000)
	checkBalance(t, s, Account("provider", owner), 0)
	close(f.release)
	err = <-result
	close(result)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Process(ctx, "payment", pending.PaymentID); err != nil {
		t.Fatal(err)
	}
	select {
	case <-f.entered:
		t.Fatal("a completed receipt was re-verified")
	default:
	}
	checkBalance(t, s, Account("customer", customer), 1200000)
	checkBalance(t, s, Account("provider", owner), 1000000)
	var state string
	var credited, invoiced, postings, sourceUsed, priorUsed, gatewayUnspent int64
	err = s.DB.QueryRow(ctx, `SELECT p.state,a.online_rial,a.collected_rial,
		(SELECT COUNT(*) FROM money_transfers WHERE id='apply:'||p.id),
		(SELECT COALESCE(SUM(amount),0) FROM money_booking_lots WHERE booking_id=a.id),
		(SELECT COALESCE(SUM(amount),0) FROM money_booking_lots WHERE booking_id=a.id AND payment_id=$3),
		(SELECT available FROM money_lots WHERE payment_id=p.id)
		FROM money_payments p JOIN appointments a ON a.id=p.booking_id
		WHERE p.id=$1 AND a.id=$2`, pending.PaymentID, id, priorWallet).Scan(&state, &credited, &invoiced, &postings, &sourceUsed, &priorUsed, &gatewayUnspent)
	if err != nil || state != "paid" || credited != 1000000 || invoiced != 1000000 || postings != 1 || sourceUsed != 1000000 {
		t.Fatalf("state=%s applied=%d receipt=%d postings=%d lots=%d (%v)", state, credited, invoiced, postings, sourceUsed, err)
	}

	// Characterize legacy Fund's wallet top-up behavior, not an assertion
	// that this is a suitable card-only settlement path.
	if priorUsed != 1000000 || gatewayUnspent != 1000000 {
		t.Fatalf("legacy FIFO source evidence: earlier lot=%d card lot remaining=%d", priorUsed, gatewayUnspent)
	}
}
