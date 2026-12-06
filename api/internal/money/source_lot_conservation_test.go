package money

import (
	"context"
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"vaghty.com/barbers/internal/identity"
)

type sourceLotRefundCall struct {
	reference string
	amount    int64
}

// Captures use the repository's in-memory gateway. Refunds keep the observed
// source reference so the test can check the actual dispatch, not just DB FKs.
type sourceLotConservationGateway struct {
	*fakeGateway
	refunds   map[string][]sourceLotRefundCall
	inquiries map[string]int
	failRef   string
}

func (g *sourceLotConservationGateway) Refund(_ context.Context, id, reference string, amount int64) (ExternalResult, error) {
	g.refunds[id] = append(g.refunds[id], sourceLotRefundCall{reference, amount})
	return ExternalResult{State: "pending", Reference: id}, nil
}

func (g *sourceLotConservationGateway) Inquiry(_ context.Context, inquiry string) (ExternalResult, error) {
	id, ok := strings.CutPrefix(inquiry, "refund:")
	if !ok || len(g.refunds[id]) != 1 {
		return ExternalResult{}, ErrConflict
	}
	g.inquiries[id]++
	call := g.refunds[id][0]
	if call.reference == g.failRef {
		return ExternalResult{State: "failed", Reference: id, Returned: call.amount}, nil
	}
	return ExternalResult{State: "settled", Reference: id, Settled: call.amount}, nil
}

type sourceLotPosition struct {
	available, booked, reserved, refunded int64
}

type sourceLotPosting struct {
	debit, credit, kind, reference string
	amount                         int64
}

func TestSourceLotConservationAcrossFundingAndMixedRefunds(t *testing.T) {
	// All monetary inputs are bounded int64 Rial, in multiples of ten.
	// Keep the generator fixed and finite for stable integration runs.
	const deposit int64 = 200000 // existing booking fixture's required prepayment
	type sample struct {
		name                  string
		first, remainder      int64 // source A and source B's remainder after the booking
		third, refundFromLast int64
	}
	cases := []sample{
		{"minimum_sources_and_refund", 1000, 10, 1000, 10},
		{"almost_funded_by_one_source", deposit - 10, 1000, 1010, 1000},
		{"maximum_refund_and_topup", deposit / 2, 1000, MaxAmount, MaxAmount - 1000},
	}
	generator := rand.New(rand.NewPCG(231, 971))
	for i := range 3 {
		cases = append(cases, sample{
			fmt.Sprintf("generated_%d", i+1),
			1000 + generator.Int64N(17000)*10,
			10 + generator.Int64N(10000)*10,
			50000 + generator.Int64N(40000)*10,
			10 + generator.Int64N(4998)*10,
		})
	}

	for _, sample := range cases {
		t.Run(sample.name, func(t *testing.T) {
			s, customer, provider, business := paymentLifecycleFixture(t)
			ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
			defer cancel()
			gateway := &sourceLotConservationGateway{
				fakeGateway: s.Gateway.(*fakeGateway),
				refunds:     map[string][]sourceLotRefundCall{},
				inquiries:   map[string]int{},
			}
			s.Gateway = gateway
			rial := func(n int64) string { return strconv.FormatInt(n, 10) }
			amounts := [3]int64{sample.first, deposit - sample.first + sample.remainder, sample.third}
			total := amounts[0] + amounts[1] + amounts[2]
			residual := sample.third - sample.refundFromLast
			funds := Account("customer", customer)
			const clearing = "system:clearing"
			postings := make(map[string]sourceLotPosting)
			var sources [3]Payment
			process := func(kind, id string) {
				t.Helper()
				if err := s.Process(ctx, kind, id); err != nil {
					t.Fatalf("process %s: %v", kind, err)
				}
			}
			for i, amount := range amounts {
				r, err := s.Purchase(ctx, "customer", customer, identity.NewID("key"), PurchaseInput{Amount: rial(amount)})
				payment := decode[Payment](t, r, err)
				if payment.Amount != rial(amount) {
					t.Fatalf("source %d: unexpected purchase amount %q", i, payment.Amount)
				}
				process("payment", payment.ID) // issue
				process("payment", payment.ID) // capture
				process("payment", payment.ID) // replay
				sources[i] = payment
				postings["capture:"+payment.ID] = sourceLotPosting{clearing, funds, "wallet.topup", payment.ID, amount}
			}

			bookingID := booking(t, s, customer, business)
			hold := "booking:" + bookingID
			var children [2]Outgoing
			check := func(stage string, want [3]sourceLotPosition) {
				t.Helper()
				var available, booked, refunded, reserved int64
				for i, source := range sources {
					var original int64
					var got sourceLotPosition
					if err := s.DB.QueryRow(ctx, `
SELECT l.amount,l.available,
 COALESCE((SELECT sum(b.amount)::bigint FROM money_booking_lots b WHERE b.payment_id=l.payment_id AND b.booking_id=$2 AND NOT b.returned),0),
 COALESCE((SELECT sum(o.amount)::bigint FROM money_outgoing o WHERE o.payment_id=l.payment_id AND o.kind='refund' AND o.state IN ('created','submitting','pending','review')),0),
 COALESCE((SELECT sum(o.settled_rial)::bigint FROM money_outgoing o WHERE o.payment_id=l.payment_id AND o.kind='refund' AND o.state IN ('settled','partial','failed')),0)
FROM money_lots l WHERE l.payment_id=$1 AND l.customer_id=$3`, source.ID, bookingID, customer).
						Scan(&original, &got.available, &got.booked, &got.reserved, &got.refunded); err != nil {
						t.Fatalf("%s source %d: %v", stage, i, err)
					}
					// Returned principal is already back in available. Count only live
					// reservations and principal which actually left the system.
					if got != want[i] || original != amounts[i] || got.available < 0 ||
						original != got.available+got.booked+got.reserved+got.refunded {
						t.Fatalf("%s source %d: original=%d got=%+v want=%+v", stage, i, original, got, want[i])
					}
					available += got.available
					booked += got.booked
					reserved += got.reserved
					refunded += got.refunded
				}
				wantAccounts := map[string]int64{funds: available, hold: booked, clearing: refunded - total}
				wantAccounts[Account("provider", provider)] = 0 // an uncompleted booking is not earned income
				for i, child := range children {
					if child.ID != "" {
						wantAccounts["outgoing:"+child.ID] = want[i+1].reserved
					}
				}
				var sum, mismatches int64
				if err := s.DB.QueryRow(ctx, `
SELECT COALESCE(sum(a.balance),0),count(*) FILTER(WHERE a.balance<>COALESCE((
 SELECT sum(CASE WHEN t.credit=a.id THEN t.amount ELSE -t.amount END)
 FROM money_transfers t WHERE t.credit=a.id OR t.debit=a.id),0))
FROM money_accounts a`).Scan(&sum, &mismatches); err != nil || sum != 0 || mismatches != 0 ||
					available+booked+reserved+refunded != total {
					t.Fatalf("%s: account net=%d mismatches=%d inconsistent with source partitions: %v", stage, sum, mismatches, err)
				}
				for account, want := range wantAccounts {
					var got int64
					if err := s.DB.QueryRow(ctx, "SELECT COALESCE((SELECT balance FROM money_accounts WHERE id=$1),0)", account).
						Scan(&got); err != nil || got != want {
						t.Fatalf("%s: account %s got=%d want=%d err=%v", stage, account, got, want, err)
					}
				}
				rows, err := s.DB.Query(ctx, "SELECT id,debit,credit,kind,reference,amount FROM money_transfers")
				if err != nil {
					t.Fatal(err)
				}
				defer rows.Close()
				actual := make(map[string]sourceLotPosting)
				for rows.Next() {
					var id string
					var record sourceLotPosting
					if err := rows.Scan(&id, &record.debit, &record.credit, &record.kind, &record.reference, &record.amount); err != nil {
						t.Fatal(err)
					}
					actual[id] = record
				}
				if err := rows.Err(); err != nil || !maps.Equal(actual, postings) {
					t.Fatalf("%s: ledger postings changed (actual %d, wanted %d): %v", stage, len(actual), len(postings), err)
				}
			}
			check("captured", [3]sourceLotPosition{{available: amounts[0]}, {available: amounts[1]}, {available: amounts[2]}})

			fundKey := identity.NewID("key")
			input := FundInput{Wallet: rial(deposit), Topup: "0"}
			pay := func() Funding {
				t.Helper()
				r, err := s.Fund(ctx, customer, fundKey, bookingID, input)
				f := decode[Funding](t, r, err)
				if r.Status != 200 || f.State != "confirmed" || f.BookingID != bookingID || f.PaymentID != "" {
					t.Fatalf("expected wallet-only confirmation: %+v", f)
				}
				return f
			}
			// A persisted JSONB response can reorder keys. Compare its typed
			// meaning rather than treating formatting as a financial effect.
			if first, replay := pay(), pay(); first != replay {
				t.Fatal("fund command replay changed its response")
			}
			postings["fund:"+bookingID+":"+fundKey] = sourceLotPosting{funds, hold, "booking.payment", bookingID, deposit}
			current := [3]sourceLotPosition{{booked: sample.first}, {available: sample.remainder, booked: deposit - sample.first}, {available: sample.third}}
			check("funded and replayed", current)

			refundKey := identity.NewID("key")
			refundAmount := rial(sample.remainder + sample.refundFromLast)
			r, err := s.Refund(ctx, customer, refundKey, refundAmount)
			type refundReply struct {
				Items []Outgoing `json:"items"`
			}
			items := decode[refundReply](t, r, err).Items
			if len(items) != len(children) || items[0].ID == items[1].ID {
				t.Fatalf("refund must split into two distinct source obligations: %d children", len(items))
			}
			copy(children[:], items)
			part := [2]int64{sample.remainder, sample.refundFromLast}
			checkChild := func(i int, state, external string, settled, returned int64) {
				t.Helper()
				var gotState, source, ref, realm, kind string
				var actor, amount, paid, restored int64
				err := s.DB.QueryRow(ctx, `
SELECT state,payment_id,COALESCE(external_id,''),realm,kind,actor_id,amount,settled_rial,returned_rial
FROM money_outgoing WHERE id=$1`, children[i].ID).
					Scan(&gotState, &source, &ref, &realm, &kind, &actor, &amount, &paid, &restored)
				if err != nil || gotState != state || source != sources[i+1].ID || ref != external ||
					realm != "customer" || kind != "refund" || actor != customer || amount != part[i] || paid != settled || restored != returned {
					t.Fatalf("child %d: state=%q source matches=%t reference matches=%t amount=%d settled=%d returned=%d err=%v",
						i, gotState, source == sources[i+1].ID, ref == external, amount, paid, restored, err)
				}
			}
			for i, child := range children {
				checkChild(i, "created", "", 0, 0)
				if child.State != "created" || child.Amount != rial(part[i]) {
					t.Fatalf("child %d response does not match stored principal/state", i)
				}
				postings["reserve:"+child.ID] = sourceLotPosting{funds, "outgoing:" + child.ID, "refund.reserved", child.ID, part[i]}
				current[i+1].available -= part[i]
				current[i+1].reserved = part[i]
			}
			check("reserved", current)
			gateway.failRef = "bank:" + sources[1].ID
			for i, child := range children {
				process("outgoing", child.ID)
				checkChild(i, "pending", child.ID, 0, 0)
			}
			check("pending", current)

			failedID, settledID := children[0].ID, children[1].ID
			process("outgoing", failedID)
			checkChild(0, "failed", failedID, 0, part[0])
			current[1].available, current[1].reserved = part[0], 0
			postings["release:"+failedID] = sourceLotPosting{"outgoing:" + failedID, funds, "refund.released", failedID, part[0]}
			check("one returned, sibling still pending", current)

			process("outgoing", settledID)
			checkChild(1, "settled", settledID, part[1], 0)
			current[2] = sourceLotPosition{available: residual, refunded: part[1]}
			postings["settle:"+settledID] = sourceLotPosting{"outgoing:" + settledID, clearing, "refund.settled", settledID, part[1]}
			check("mixed terminal outcomes", current)
			for i, child := range children {
				process("outgoing", child.ID)
				calls := gateway.refunds[child.ID]
				want := sourceLotRefundCall{"bank:" + sources[i+1].ID, part[i]}
				if len(calls) != 1 || calls[0] != want || gateway.inquiries[child.ID] != 1 {
					t.Fatalf("child %d: expected exactly one original-source dispatch and inquiry", i)
				}
			}
			if len(gateway.refunds) != 2 || len(gateway.inquiries) != 2 {
				t.Fatal("unexpected refund operation reached the fake gateway")
			}
			replay, err := s.Refund(ctx, customer, refundKey, refundAmount)
			if replayed := decode[refundReply](t, replay, err).Items; replay.Status != r.Status || !slices.Equal(replayed, items) {
				t.Fatal("refund command replay changed its response")
			}
			var count int
			if err := s.DB.QueryRow(ctx, "SELECT count(*) FROM money_outgoing").Scan(&count); err != nil || count != 2 {
				t.Fatalf("expected exactly two persisted refund obligations after replay, got %d: %v", count, err)
			}
			checkChild(0, "failed", failedID, 0, part[0])
			checkChild(1, "settled", settledID, part[1], 0)
			check("replay preserved ledger and original obligations", current)
		})
	}
}
