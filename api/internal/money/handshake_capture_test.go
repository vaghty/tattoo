package money

import (
	"context"
	"testing"

	"vaghty.com/barbers/internal/identity"
)

// The shop tests exercise request/offer/accept. This test begins with the
// resulting held appointment and exercises the real ledger and payment worker
// with an in-memory gateway, so it never submits a vendor transaction.
func TestHandshakeGatewayCaptureAdvancesOnlyLiveHold(t *testing.T) {
	for _, tc := range []struct {
		name, request, appointment string
		late                       bool
		wallet, allocation         int64
	}{
		{name: "accepted", request: "confirmed", appointment: "confirmed", wallet: 200000, allocation: 200000},
		{name: "expired", request: "expired", appointment: "cancelled", late: true, wallet: 400000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			s, customer, _, business := fixture(t)
			topup(t, s, customer, 100000)
			appointment := booking(t, s, customer, business)
			request := identity.NewID("breq")
			if _, err := s.DB.Exec(ctx, `INSERT INTO booking_requests(id,business_id,customer_id,requested_quote,state,revision,booking_id,expires_at)
				VALUES($1,$2,$3,'{}','payment_pending',1,$4,clock_timestamp()+interval '5 minutes')`, request, business, customer, appointment); err != nil {
				t.Fatal(err)
			}
			r, e := s.Fund(ctx, customer, identity.NewID("key"), appointment, FundInput{Wallet: "100000", Topup: "300000"})
			funding := decode[Funding](t, r, e)
			// First worker pass requests the simulated payment token only.
			if e = s.Process(ctx, "payment", funding.PaymentID); e != nil {
				t.Fatal(e)
			}
			if tc.late {
				if _, e = s.DB.Exec(ctx, `UPDATE appointments SET hold_expires_at=clock_timestamp()-interval '1 second' WHERE id=$1`, appointment); e != nil {
					t.Fatal(e)
				}
			}
			for range 2 {
				if e = s.Process(ctx, "payment", funding.PaymentID); e != nil {
					t.Fatal(e)
				}
			}
			checkBalance(t, s, Account("customer", customer), tc.wallet)
			checkBalance(t, s, "booking:"+appointment, tc.allocation)
			var state, status, payment string
			var version int
			if e = s.DB.QueryRow(ctx, `SELECT r.state,a.status,p.state,r.version
				FROM booking_requests r JOIN appointments a ON a.id=r.booking_id
				JOIN money_payments p ON p.id=$2 WHERE r.id=$1`, request, funding.PaymentID).Scan(&state, &status, &payment, &version); e != nil {
				t.Fatal(e)
			}
			if state != tc.request || status != tc.appointment || payment != "paid" || version != 2 {
				t.Fatalf("request=%q appointment=%q payment=%q version=%d; want request=%q appointment=%q paid once", state, status, payment, version, tc.request, tc.appointment)
			}
		})
	}
}
