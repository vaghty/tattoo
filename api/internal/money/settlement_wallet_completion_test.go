package money

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/shop"
	"vaghty.com/barbers/internal/sms"
)

type completedSettlementGateway struct {
	*fakeGateway
	requests, verifies int
}

func (g *completedSettlementGateway) Request(ctx context.Context, id string, amount int64, callback string) (string, error) {
	g.requests++
	return g.fakeGateway.Request(ctx, id, amount, callback)
}

func (g *completedSettlementGateway) Verify(ctx context.Context, id, token string, amount int64) (Capture, error) {
	g.verifies++
	return g.fakeGateway.Verify(ctx, id, token, amount)
}

func TestWalletSettlementAfterCompletionCreditsProviderOnce(t *testing.T) {
	s, _, _, _ := paymentLifecycleFixture(t)
	ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
	defer cancel()
	key := func() string { return identity.NewID("key") }

	// The supplied sender is in memory; no test identity or OTP goes outside
	// this isolated schema. Create the principals and booking through the
	// ordinary identity and scheduling commands.
	auth, err := identity.New(s.DB, bytes.Repeat([]byte{74}, 32), sms.TestSender{})
	if err != nil {
		t.Fatal(err)
	}
	auth.UseTestCode("123456")
	login := func(realm, phone, name string) int64 {
		t.Helper()
		challenge, err := auth.Request(ctx, realm, phone, "127.0.0.1")
		if err != nil {
			t.Fatal(err)
		}
		session, err := auth.Verify(ctx, realm, challenge.ID, "123456")
		if err != nil {
			t.Fatal(err)
		}
		profile, err := auth.Profile(ctx, session)
		if err != nil {
			t.Fatal(err)
		}
		if err = auth.Update(ctx, session, name, profile.Version); err != nil {
			t.Fatal(err)
		}
		return session.Principal
	}
	provider := login("provider", "+989000000001", "Fixture Provider")
	customer := login("customer", "+989000000002", "Fixture Customer")
	shopStore := shop.Store{DB: s.DB, Identity: auth, RealPayments: true}
	doc := shop.Document{
		Name: "Settlement Fixture", OwnerName: "Fixture Provider", Neighborhood: "Fixture neighborhood", Address: "Example street",
		Services: []shop.Service{{Name: "Settlement service", Price: "1000000", Duration: 30, Deposit: 20}},
	}
	for day := range 7 {
		doc.Week = append(doc.Week, shop.Day{Day: day, Intervals: []shop.Interval{{Start: "09:00", End: "18:00"}}})
	}
	reply, err := shopStore.Save(ctx, provider, key(), 1, shop.Save{Document: doc, Published: true})
	workspace := decode[shop.Workspace](t, reply, err)
	var now time.Time
	if err := s.DB.QueryRow(ctx, "SELECT clock_timestamp()").Scan(&now); err != nil {
		t.Fatal(err)
	}
	date := now.In(shop.Tehran)
	query := shop.QuoteInput{ServiceIDs: []string{workspace.Document.Services[0].ID}, Date: date.AddDate(0, 0, 1).Format("2006-01-02"), Start: "10:00"}
	quote, err := shopStore.QuoteForCustomer(ctx, workspace.Username, query, customer)
	if err != nil || quote.DueNow != "200000" || quote.Remaining != "800000" {
		t.Fatalf("unexpected wallet quote: deposit=%q remainder=%q err=%v", quote.DueNow, quote.Remaining, err)
	}
	reply, err = shopStore.CreateBooking(ctx, customer, key(), shop.CheckoutInput{Username: workspace.Username, Quote: query, QuoteToken: quote.Token})
	held := decode[shop.CustomerBooking](t, reply, err)
	if held.Status != "held" || held.PaymentMode != "wallet" {
		t.Fatalf("booking was not held for wallet funding: %q, %q", held.Status, held.PaymentMode)
	}
	id := held.ID
	const price, deposit, cash, rest, change = int64(1000000), int64(200000), int64(125000), int64(675000), int64(375000)
	depositLot := topup(t, s, customer, deposit)
	reply, err = s.Fund(ctx, customer, key(), id, FundInput{Wallet: "200000", Topup: "0"})
	if got := decode[Funding](t, reply, err); got.State != "confirmed" || got.BookingID != id || got.PaymentID != "" {
		t.Fatal("wallet-only deposit did not confirm")
	}
	remainderLot := topup(t, s, customer, rest+change)
	customerAccount, providerAccount, holdAccount := Account("customer", customer), Account("provider", provider), "booking:"+id
	checkBalance(t, s, providerAccount, 0)
	checkBalance(t, s, holdAccount, deposit)

	// Model elapsed time without test sleeps. Only timestamps of the fixture
	// appointment change here; transitions and accounting use the real API.
	start := quote.StartsAt.In(shop.Tehran).AddDate(0, 0, -2)
	end := start.Add(quote.EndsAt.Sub(quote.StartsAt))
	if tag, err := s.DB.Exec(ctx, "UPDATE appointments SET starts_at=$1,ends_at=$2 WHERE id=$3", start, end, id); err != nil || tag.RowsAffected() != 1 {
		t.Fatalf("failed to set the elapsed fixture schedule: %v", err)
	}
	progress := func(target, collected string) {
		t.Helper()
		var version int64
		if err := s.DB.QueryRow(ctx, "SELECT version FROM appointments WHERE id=$1", id).Scan(&version); err != nil {
			t.Fatal(err)
		}
		reply, err := shopStore.Progress(ctx, provider, key(), id, version, shop.Progress{Status: target, Collected: collected})
		got := decode[map[string]string](t, reply, err)
		if got["id"] != id || got["status"] != target {
			t.Fatalf("did not progress to %q", target)
		}
	}
	progress("in_progress", "0")
	progress("completed", "125000")

	type appointmentState struct {
		business, client, service, serviceName, services, checkout string
		status, paymentStatus, paymentMode                         string
		owner, customer, price, online, cash, collected, version   int64
		start, end, completed                                      time.Time
		requested, holdReleased                                    bool
	}
	read := func() appointmentState {
		t.Helper()
		var a appointmentState
		if err := s.DB.QueryRow(ctx, `
SELECT a.business_id,a.client_id,a.service_id,a.service_name,a.services::text,a.checkout::text,
 b.owner_id,a.customer_id,a.status,a.payment_status,a.payment_mode,a.price_rial,
 a.online_rial,a.offline_rial,a.collected_rial,a.version,a.starts_at,a.ends_at,a.completed_at,a.settlement_requested,a.hold_expires_at IS NULL
FROM appointments a JOIN businesses b ON b.id=a.business_id WHERE a.id=$1`, id).
			Scan(&a.business, &a.client, &a.service, &a.serviceName, &a.services, &a.checkout,
				&a.owner, &a.customer, &a.status, &a.paymentStatus, &a.paymentMode, &a.price,
				&a.online, &a.cash, &a.collected, &a.version, &a.start, &a.end, &a.completed, &a.requested, &a.holdReleased); err != nil {
			t.Fatal(err)
		}
		return a
	}
	before := read()
	if before.business != workspace.ID || before.owner != provider || before.customer != customer || before.status != "completed" ||
		before.client == "" || before.service != query.ServiceIDs[0] || before.serviceName != doc.Services[0].Name ||
		!before.holdReleased || before.paymentStatus != "paid" || before.paymentMode != "wallet" || before.price != price ||
		before.online != deposit || before.cash != cash || before.collected != deposit+cash || before.requested ||
		!before.start.Equal(start) || !before.end.Equal(end) || before.completed.Before(end) {
		t.Fatalf("wrong completed pre-settlement state: %+v", before)
	}
	checkBalance(t, s, providerAccount, deposit) // completion releases escrow; recorded cash is not wallet credit
	checkBalance(t, s, holdAccount, 0)
	checkBalance(t, s, customerAccount, rest+change)
	checkLot := func(p Payment, original, available, allocated int64, rows int) {
		t.Helper()
		var amount, left, used int64
		var allocations, returned int
		if err := s.DB.QueryRow(ctx, `
SELECT l.amount,l.available,count(b.booking_id),COALESCE(sum(b.amount),0),
 count(b.booking_id) FILTER (WHERE b.returned)
FROM money_lots l LEFT JOIN money_booking_lots b ON b.payment_id=l.payment_id AND b.booking_id=$2
WHERE l.payment_id=$1 AND l.customer_id=$3 GROUP BY l.amount,l.available`, p.ID, id, customer).
			Scan(&amount, &left, &allocations, &used, &returned); err != nil ||
			amount != original || left != available || used != allocated || allocations != rows || returned != 0 || left+used != amount {
			t.Fatalf("incorrect source allocation: original=%d available=%d allocated=%d rows=%d returned=%d err=%v", amount, left, used, allocations, returned, err)
		}
	}
	checkLot(depositLot, deposit, 0, deposit, 1)
	checkLot(remainderLot, rest+change, rest+change, 0, 0)
	moneyBefore, err := s.BookingMoney(ctx, customer, id)
	if err != nil || moneyBefore.PendingPayment != nil || moneyBefore.Total != "1000000" || moneyBefore.Online != "200000" || moneyBefore.Offline != "125000" {
		t.Fatalf("incorrect booking payment view before settlement: %+v %v", moneyBefore, err)
	}

	// Inspect durable inbox records only; no notification transport is run.
	type notices struct{ requests, payments, completions int }
	readNotices := func() [2]notices {
		t.Helper()
		var result [2]notices
		if err := s.DB.QueryRow(ctx, `
SELECT
 count(*) FILTER(WHERE realm='provider' AND kind='appointment.settlement_requested'),
 count(*) FILTER(WHERE realm='provider' AND kind='appointment.payment'),
 count(*) FILTER(WHERE realm='provider' AND kind='appointment.completed'),
 count(*) FILTER(WHERE realm='customer' AND kind='appointment.settlement_requested'),
 count(*) FILTER(WHERE realm='customer' AND kind='appointment.payment'),
 count(*) FILTER(WHERE realm='customer' AND kind='appointment.completed')
FROM (
 SELECT 'provider' AS realm,kind FROM provider_notifications WHERE provider_id=$1 AND href=$3
 UNION ALL
 SELECT 'customer' AS realm,kind FROM customer_notifications WHERE customer_id=$2 AND href=$4
) inbox`, provider, customer, "/booking/?realm=provider&id="+id, "/booking/?realm=customer&id="+id).
			Scan(&result[0].requests, &result[0].payments, &result[0].completions,
				&result[1].requests, &result[1].payments, &result[1].completions); err != nil {
			t.Fatal(err)
		}
		return result
	}
	beforeNotices := readNotices()
	for _, n := range beforeNotices {
		if n.requests != 0 || n.completions != 1 {
			t.Fatalf("unexpected notice state before settlement: %+v", beforeNotices)
		}
	}

	gateway := &completedSettlementGateway{fakeGateway: s.Gateway.(*fakeGateway)}
	s.Gateway = gateway
	requestKey := key()
	request := func() {
		t.Helper()
		reply, err := s.RequestSettlement(ctx, provider, requestKey, id)
		got := decode[map[string]string](t, reply, err)
		if reply.Status != 200 || got["booking_id"] != id || got["href"] != "/booking/?id="+id {
			t.Fatal("settlement request did not acknowledge the owned booking")
		}
	}
	request()
	request() // UI/network replay must not create another request or notice
	requested := read()
	wantRequest := before
	wantRequest.requested, wantRequest.version = true, before.version+1
	if requested != wantRequest {
		t.Fatalf("settlement request changed more than the request flag and version: %+v", requested)
	}
	wantNotices := beforeNotices
	for i := range wantNotices {
		wantNotices[i].requests++
	}
	if got := readNotices(); got != wantNotices {
		t.Fatalf("expected one durable request notice per participant, got %+v", got)
	}
	checkBalance(t, s, providerAccount, deposit)
	checkBalance(t, s, customerAccount, rest+change)
	checkLot(remainderLot, rest+change, rest+change, 0, 0)

	settlementKey := key()
	input := FundInput{Wallet: "675000", Topup: "0", Settlement: true}
	fund := func() Funding {
		t.Helper()
		reply, err := s.Fund(ctx, customer, settlementKey, id, input)
		funding := decode[Funding](t, reply, err)
		// Funding.State is an acknowledgement, not the appointment lifecycle.
		// JSONB may reorder response keys, so compare the typed result on replay.
		if reply.Status != 200 || funding.BookingID != id || funding.State != "confirmed" || funding.PaymentID != "" {
			t.Fatalf("wrong wallet-only settlement acknowledgement: %+v", funding)
		}
		return funding
	}
	ack := fund()
	after := read()
	wantPaid := requested
	wantPaid.requested, wantPaid.version = false, requested.version+1
	wantPaid.online, wantPaid.collected = deposit+rest, price
	if after != wantPaid {
		t.Fatalf("incorrect settled appointment or changed schedule: %+v", after)
	}
	if replay := fund(); replay != ack || read() != after {
		t.Fatal("same-key settlement replay changed its result or the completed appointment")
	}
	if _, err := s.RequestSettlement(ctx, provider, key(), id); !errors.Is(err, ErrConflict) {
		t.Fatalf("fully paid appointment accepted a fresh request: %v", err)
	}
	if _, err := s.Fund(ctx, customer, key(), id, input); !errors.Is(err, ErrConflict) || read() != after {
		t.Fatalf("fully paid appointment allowed a fresh payment or changed state: %v", err)
	}
	for i := range wantNotices {
		wantNotices[i].payments++
	}
	if got := readNotices(); got != wantNotices {
		t.Fatalf("expected one durable payment notice per participant and no duplicates, got %+v", got)
	}

	checkBalance(t, s, customerAccount, change)
	checkBalance(t, s, providerAccount, deposit+rest)
	checkBalance(t, s, SpendingAccount("provider", provider), 0)
	checkBalance(t, s, holdAccount, 0)
	checkBalance(t, s, "system:clearing", -(deposit + rest + change))
	checkLot(depositLot, deposit, 0, deposit, 1)
	checkLot(remainderLot, rest+change, change, rest, 1)
	paidView, err := s.BookingMoney(ctx, customer, id)
	if err != nil || paidView.Total != "1000000" || paidView.Online != "875000" || paidView.Offline != "125000" ||
		paidView.Available != "375000" || paidView.PendingPayment != nil || paidView.SettlementRequested {
		t.Fatalf("incorrect settled customer payment view: %+v %v", paidView, err)
	}

	var bookings, allocationRows, intents, linked, outgoing, ledger, settlementCredits, completionCredits int
	var net int64
	if err := s.DB.QueryRow(ctx, `
SELECT (SELECT count(*) FROM appointments WHERE business_id=$1),
 (SELECT count(*) FROM money_booking_lots WHERE booking_id=$2),
 (SELECT count(*) FROM money_payments),(SELECT count(*) FROM money_payments WHERE booking_id=$2),
 (SELECT count(*) FROM money_outgoing),(SELECT count(*) FROM money_transfers),
 (SELECT count(*) FROM money_transfers WHERE id=$3 AND reference=$2 AND kind='booking.payment' AND debit=$4 AND credit=$5 AND amount=$6),
 (SELECT count(*) FROM money_transfers WHERE id=$7 AND reference=$2 AND kind='service.completed' AND debit=$8 AND credit=$5 AND amount=$9),
 (SELECT COALESCE(sum(balance),0) FROM money_accounts)`,
		workspace.ID, id, "fund:"+id+":"+settlementKey, customerAccount, providerAccount, rest, "complete:"+id, holdAccount, deposit).
		Scan(&bookings, &allocationRows, &intents, &linked, &outgoing, &ledger, &settlementCredits, &completionCredits, &net); err != nil ||
		bookings != 1 || allocationRows != 2 || intents != 2 || linked != 0 || outgoing != 0 || ledger != 5 ||
		settlementCredits != 1 || completionCredits != 1 || net != 0 {
		t.Fatalf("unexpected persisted effects: appointments=%d allocations=%d intents=%d linked=%d outgoing=%d ledger=%d settlement=%d completion=%d net=%d err=%v",
			bookings, allocationRows, intents, linked, outgoing, ledger, settlementCredits, completionCredits, net, err)
	}
	if gateway.requests != 0 || gateway.verifies != 0 || gateway.calls != 0 {
		t.Fatalf("wallet settlement contacted the fake PSP: request=%d verify=%d outgoing=%d", gateway.requests, gateway.verifies, gateway.calls)
	}
}
