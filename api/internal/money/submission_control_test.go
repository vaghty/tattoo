package money

import (
	"context"
	"testing"

	"vaghty.com/barbers/internal/identity"
)

func outgoingFixture(t *testing.T, kind string) (*Store, Outgoing, string) {
	t.Helper()
	s, customer, provider, business := fixture(t)
	ctx := context.Background()
	payment := topup(t, s, customer, 200000)
	if kind == "refund" {
		r, err := s.Refund(ctx, customer, identity.NewID("key"), "50000")
		out := decode[struct {
			Items []Outgoing `json:"items"`
		}](t, r, err)
		return s, out.Items[0], payment.ID
	}
	appointment := booking(t, s, customer, business)
	if _, err := s.Fund(ctx, customer, identity.NewID("key"), appointment, FundInput{Wallet: "200000", Topup: "0"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB.Exec(ctx, `UPDATE appointments SET status='completed',completed_at=clock_timestamp() WHERE id=$1`, appointment); err != nil {
		t.Fatal(err)
	}
	protected, err := s.seal(Identity{IBAN: "IR820540102680020817909002"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.DB.Exec(ctx, `INSERT INTO money_kyc(provider_id,protected_data,iban_last4,state) VALUES($1,$2,'9002','verified')`, provider, protected); err != nil {
		t.Fatal(err)
	}
	r, err := s.Withdraw(ctx, provider, identity.NewID("key"), "50000")
	return s, decode[Outgoing](t, r, err), payment.ID
}

func TestFrozenControlStopsUnsubmittedOutgoing(t *testing.T) {
	for _, kind := range []string{"refund", "payout"} {
		t.Run(kind, func(t *testing.T) {
			s, out, _ := outgoingFixture(t, kind)
			ctx := context.Background()
			var before bool
			if err := s.DB.QueryRow(ctx, `SELECT frozen FROM money_submission_control WHERE singleton`).Scan(&before); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if _, err := s.DB.Exec(ctx, `UPDATE money_submission_control SET frozen=$1 WHERE singleton`, before); err != nil {
					t.Error(err)
				}
			})
			if _, err := s.DB.Exec(ctx, `UPDATE money_submission_control SET frozen=true WHERE singleton`); err != nil {
				t.Fatal(err)
			}
			// A newly constructed owner models restart without carrying a local flag.
			restarted := &Store{DB: s.DB, Key: s.Key, Gateway: s.Gateway}
			_ = restarted.Process(ctx, "outgoing", out.ID)
			var state string
			if err := s.DB.QueryRow(ctx, `SELECT state FROM money_outgoing WHERE id=$1`, out.ID).Scan(&state); err != nil {
				t.Fatal(err)
			}
			gateway := s.Gateway.(*fakeGateway)
			gateway.mu.Lock()
			calls := gateway.calls
			gateway.mu.Unlock()
			if state != "created" || calls != 0 {
				t.Fatalf("frozen %s submitted across restart: state=%s calls=%d", kind, state, calls)
			}
			checkBalance(t, s, "outgoing:"+out.ID, 50000)
		})
	}
}
