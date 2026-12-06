package shop

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"testing"
	"time"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/postgres"
)

type moveSnapshot struct {
	start, end time.Time
	version    int64
	unchanged  []byte
}

func readMoveSnapshot(t *testing.T, ctx context.Context, s Store, id string) moveSnapshot {
	t.Helper()
	var snap moveSnapshot
	err := s.DB.QueryRow(ctx, `
		SELECT starts_at, ends_at, version, to_jsonb(a) - ARRAY['starts_at','ends_at','version']
		FROM appointments a WHERE id=$1
	`, id).Scan(&snap.start, &snap.end, &snap.version, &snap.unchanged)
	if err != nil {
		t.Fatal(err)
	}
	return snap
}

func assertMoveUnchanged(t *testing.T, before, after moveSnapshot) {
	t.Helper()
	if !before.start.Equal(after.start) || !before.end.Equal(after.end) || before.version != after.version || !bytes.Equal(before.unchanged, after.unchanged) {
		t.Fatal("appointment or its stored terms changed without a successful move")
	}
}

func moveTomorrow(t *testing.T, ctx context.Context, s Store) string {
	t.Helper()
	var date string
	if err := s.DB.QueryRow(ctx, `SELECT ((clock_timestamp() AT TIME ZONE 'Asia/Tehran')::date + 1)::text`).Scan(&date); err != nil {
		t.Fatal(err)
	}
	return date
}

func startMoveFixtureInPast(t *testing.T, ctx context.Context, s Store, id string) {
	t.Helper()
	// Establish a still-confirmed appointment whose original start passed.
	// Use a single database instant and keep duration, version and funds intact.
	tag, err := s.DB.Exec(ctx, `
		WITH fixture_time AS (SELECT clock_timestamp() - interval '1 day' AS starts_at)
		UPDATE appointments a SET
			starts_at=fixture_time.starts_at,
			ends_at=fixture_time.starts_at + (a.ends_at - a.starts_at)
		FROM fixture_time WHERE a.id=$1 AND a.status='confirmed'
	`, id)
	if err != nil || tag.RowsAffected() != 1 {
		t.Fatalf("establish started fixture: %v", err)
	}
}

func assertMoveEventCount(t *testing.T, ctx context.Context, s Store, id string, want int) {
	t.Helper()
	var events int
	if err := s.DB.QueryRow(ctx, `SELECT count(*) FROM shop_events WHERE resource_id=$1 AND kind='appointment.moved'`, id).Scan(&events); err != nil {
		t.Fatal(err)
	}
	if events != want {
		t.Fatalf("move events = %d, want %d", events, want)
	}
}

func TestMoveRejectsStartedConfirmedAppointment(t *testing.T) {
	s, owner := fixture(t)
	w := saveWorkspace(t, s, owner, true)
	c := client(t, s, owner)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	date := moveTomorrow(t, ctx, s)
	res, err := s.Book(ctx, owner, identity.NewID("key"), Book{
		ClientID: c.ID, ServiceID: w.Document.Services[0].ID, Date: date, Start: "10:00",
	})
	appointment := decode[Appointment](t, res, err)
	startMoveFixtureInPast(t, ctx, s, appointment.ID)
	before := readMoveSnapshot(t, ctx, s, appointment.ID)

	res, err = s.Move(ctx, owner, identity.NewID("key"), appointment.ID, before.version, Move{Date: date, Start: "11:00"})
	if !errors.Is(err, ErrStale) {
		t.Fatalf("started move: status=%d error=%v, want ErrStale", res.Status, err)
	}
	assertMoveUnchanged(t, before, readMoveSnapshot(t, ctx, s, appointment.ID))
	assertMoveEventCount(t, ctx, s, appointment.ID, 0)
}

func TestMoveKeepsPaidBookingAndReplaysConcurrentWinner(t *testing.T) {
	s, owner := fixture(t)
	s.RealPayments = true
	ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
	defer cancel()
	doc := document()
	doc.Services[0].Deposit = 20
	res, err := s.Save(ctx, owner, identity.NewID("key"), 1, Save{Document: doc, Published: true})
	w := decode[Workspace](t, res, err)
	customer := bookingCustomer(t, s)
	date := moveTomorrow(t, ctx, s)
	input := bookingInput(t, w, "10:00")
	input.Date = date
	quote, err := s.QuoteForCustomer(ctx, w.Username, input, customer)
	if err != nil {
		t.Fatal(err)
	}
	res, err = s.CreateBooking(ctx, customer, identity.NewID("key"), checkoutInput(t, w.Username, input, quote))
	appointment := decode[CustomerBooking](t, res, err)
	sim := money.Simulator{DB: s.DB} // PostgreSQL fake; no external gateway.
	finance := &money.Store{DB: s.DB, Gateway: sim, Key: bytes.Repeat([]byte{5}, 32), PaymentsEnabled: true, RefundsEnabled: true, Origin: "https://example.test"}
	res, err = finance.Fund(ctx, customer, identity.NewID("key"), appointment.ID, money.FundInput{Wallet: "0", Topup: quote.DueNow})
	funding := decode[money.Funding](t, res, err)
	if err := finance.Process(ctx, "payment", funding.PaymentID); err != nil {
		t.Fatal(err)
	}
	if err := sim.Control(ctx, funding.PaymentID, "settled"); err != nil {
		t.Fatal(err)
	}
	if err := finance.Process(ctx, "payment", funding.PaymentID); err != nil {
		t.Fatal(err)
	}
	receipt, err := s.CustomerBooking(ctx, customer, appointment.ID)
	if err != nil || receipt.Status != "confirmed" || receipt.PaymentStatus != "paid" {
		t.Fatalf("settled fixture: status=%q payment=%q err=%v", receipt.Status, receipt.PaymentStatus, err)
	}
	checkFunds := func() (alloc, available int64, transfers int) {
		t.Helper()
		err := s.DB.QueryRow(ctx, `
			SELECT b.amount, l.available,
				(SELECT count(*) FROM money_transfers WHERE reference IN ($1,$2))
			FROM money_booking_lots b JOIN money_lots l USING (payment_id)
			WHERE b.booking_id=$1 AND b.payment_id=$2 AND NOT b.returned
		`, appointment.ID, funding.PaymentID).Scan(&alloc, &available, &transfers)
		if err != nil {
			t.Fatal(err)
		}
		return
	}
	alloc, available, transfers := checkFunds()
	if alloc <= 0 || transfers <= 0 {
		t.Fatal("fixture must have a funded appointment and journal transfers")
	}
	assertFundsUnchanged := func() {
		t.Helper()
		gotAlloc, gotAvailable, gotTransfers := checkFunds()
		if gotAlloc != alloc || gotAvailable != available || gotTransfers != transfers {
			t.Fatal("move changed the original funding allocation or posted transfers")
		}
	}

	c := client(t, s, owner)
	res, err = s.Book(ctx, owner, identity.NewID("key"), Book{
		ClientID: c.ID, ServiceID: w.Document.Services[0].ID, Date: date, Start: "11:00",
	})
	_ = decode[Appointment](t, res, err)
	before := readMoveSnapshot(t, ctx, s, appointment.ID)
	if _, err := s.Move(ctx, owner, identity.NewID("key"), appointment.ID, before.version, Move{Date: date, Start: "11:00"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("occupied move: %v, want ErrConflict", err)
	}
	assertMoveUnchanged(t, before, readMoveSnapshot(t, ctx, s, appointment.ID))
	assertFundsUnchanged()
	assertMoveEventCount(t, ctx, s, appointment.ID, 0)

	// Two drag edits for the same current version may race; exactly one is applied.
	type attempt struct {
		key   string
		move  Move
		reply postgres.Result
		err   error
	}
	start := make(chan struct{})
	results := make(chan attempt, 2)
	for _, target := range []string{"13:00", "14:00"} {
		go func() {
			key := identity.NewID("key")
			move := Move{Date: date, Start: target}
			<-start
			reply, err := s.Move(ctx, owner, key, appointment.ID, before.version, move)
			results <- attempt{key, move, reply, err}
		}()
	}
	close(start)
	var winner attempt
	successes, stale := 0, 0
	for range 2 {
		a := <-results
		switch {
		case a.err == nil && a.reply.Status == 200:
			winner = a
			successes++
		case errors.Is(a.err, ErrStale):
			stale++
		default:
			t.Fatalf("unexpected drag result: status=%d err=%v", a.reply.Status, a.err)
		}
	}
	if successes != 1 || stale != 1 {
		t.Fatalf("concurrent drag: %d success, %d stale; want one of each", successes, stale)
	}
	wantStart, err := time.ParseInLocation("2006-01-02 15:04", date+" "+winner.move.Start, Tehran)
	if err != nil {
		t.Fatal(err)
	}
	after := readMoveSnapshot(t, ctx, s, appointment.ID)
	if !after.start.Equal(wantStart) || after.end.Sub(after.start) != before.end.Sub(before.start) ||
		after.version != before.version+1 || !bytes.Equal(after.unchanged, before.unchanged) {
		t.Fatal("successful move didn't preserve duration and immutable appointment terms")
	}
	assertFundsUnchanged()
	assertMoveEventCount(t, ctx, s, appointment.ID, 1)

	// Losing the first response must remain recoverable with the original key, even
	// after the now-current appointment has started and a new move is no longer valid.
	startMoveFixtureInPast(t, ctx, s, appointment.ID)
	beforeReplay := readMoveSnapshot(t, ctx, s, appointment.ID)
	replay, err := s.Move(ctx, owner, winner.key, appointment.ID, before.version, winner.move)
	if err != nil || replay.Status != winner.reply.Status {
		t.Fatalf("same-command replay: status=%d err=%v", replay.Status, err)
	}
	// The replay journal stores JSONB, which may normalize whitespace.
	firstReply := decode[map[string]string](t, winner.reply, nil)
	if replayReply := decode[map[string]string](t, replay, nil); !maps.Equal(firstReply, replayReply) || replayReply["id"] != appointment.ID {
		t.Fatal("same-command replay changed the API result")
	}
	assertMoveUnchanged(t, beforeReplay, readMoveSnapshot(t, ctx, s, appointment.ID))
	assertFundsUnchanged()
	assertMoveEventCount(t, ctx, s, appointment.ID, 1)
}
