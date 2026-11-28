package money

import (
	"context"
	"errors"
	"slices"
	"testing"

	"vaghty.com/barbers/internal/identity"
)

func TestQueuedRefundExpiresExactlyOnceWhileSubmissionFrozen(t *testing.T) {
	s, actor, out, payment := refundExpiryFixture(t)
	ctx := context.Background()
	ageRefund(t, s, out.ID)
	if err := s.authorizeOutgoing(ctx, out.ID); !errors.Is(err, errQueuedRefundExpired) {
		t.Fatalf("expired refund authorization returned %v", err)
	}

	setSubmissionControl(t, s, true)
	work, err := s.pendingWork(ctx)
	if err != nil || !slices.Contains(work, pendingOperation{kind: "outgoing", id: out.ID}) {
		t.Fatalf("expired refund was not selected while frozen: %v %v", work, err)
	}
	gateway := s.Gateway.(*fakeGateway)
	for range 2 {
		if err := s.Process(ctx, "outgoing", out.ID); err != nil {
			t.Fatal(err)
		}
	}
	if gateway.calls != 0 {
		t.Fatal("an expired refund was sent to the gateway")
	}
	status := refundWalletStatus(t, s, actor, out.ID)
	if status.State != "failed" || !status.Expired || status.ReviewRequired || status.Returned != "50000" {
		t.Fatalf("unexpected expired refund: %+v", status)
	}
	checkBalance(t, s, "outgoing:"+out.ID, 0)
	checkBalance(t, s, Account("customer", actor), 200000)
	var available int64
	if err := s.DB.QueryRow(ctx, `SELECT available FROM money_lots WHERE payment_id=$1`, payment).Scan(&available); err != nil || available != 200000 {
		t.Fatalf("source lot was not restored exactly once: %d %v", available, err)
	}
}

func TestOverdueSubmittedRefundStillReconcilesOriginalRequest(t *testing.T) {
	s, actor, out, _ := refundExpiryFixture(t)
	ctx := context.Background()
	if err := s.authorizeOutgoing(ctx, out.ID); err != nil {
		t.Fatal(err)
	}
	ageRefund(t, s, out.ID)
	fake := s.Gateway.(*fakeGateway)
	gateway := &submissionGateway{Gateway: fake}
	s.Gateway = gateway
	if err := s.Process(ctx, "outgoing", out.ID); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("unknown inquiry returned %v", err)
	}
	status := refundWalletStatus(t, s, actor, out.ID)
	if status.State != "submitting" || status.Expired || !status.ReviewRequired {
		t.Fatalf("unexpected overdue refund: %+v", status)
	}
	checkBalance(t, s, "outgoing:"+out.ID, 50000)
	checkBalance(t, s, Account("customer", actor), 150000)

	fake.outgoing[out.ID] = 50000
	if err := s.Process(ctx, "outgoing", out.ID); err != nil {
		t.Fatal(err)
	}
	status = refundWalletStatus(t, s, actor, out.ID)
	if status.State != "settled" || status.Expired || status.ReviewRequired {
		t.Fatalf("late settlement was not applied: %+v", status)
	}
	if fake.calls != 0 || !slices.Equal(gateway.inquiries, []string{"refund:" + out.ID, "refund:" + out.ID}) {
		t.Fatalf("unexpected gateway calls: %d new requests, inquiries %v", fake.calls, gateway.inquiries)
	}
	checkBalance(t, s, "outgoing:"+out.ID, 0)
	checkBalance(t, s, Account("customer", actor), 150000)
}

func refundExpiryFixture(t *testing.T) (*Store, int64, Outgoing, string) {
	t.Helper()
	s, actor, _, _ := paymentLifecycleFixture(t)
	payment := topup(t, s, actor, 200000)
	result, err := s.Refund(context.Background(), actor, identity.NewID("refund"), "50000")
	out := decode[struct {
		Items []Outgoing `json:"items"`
	}](t, result, err)
	return s, actor, out.Items[0], payment.ID
}

func ageRefund(t *testing.T, s *Store, id string) {
	t.Helper()
	_, err := s.DB.Exec(context.Background(), `UPDATE money_outgoing
      SET created_at=clock_timestamp()-interval '25 hours',updated_at=clock_timestamp()-interval '1 minute'
      WHERE id=$1`, id)
	if err != nil {
		t.Fatal(err)
	}
}

func refundWalletStatus(t *testing.T, s *Store, actor int64, id string) Outgoing {
	t.Helper()
	wallet, err := s.Wallet(context.Background(), "customer", actor)
	if err != nil {
		t.Fatal(err)
	}
	for _, out := range wallet.Outgoing {
		if out.ID == id {
			return out
		}
	}
	t.Fatal("refund missing from wallet")
	return Outgoing{}
}
