package shop

import (
	"bytes"
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/postgres"
)

func TestExpiredPartialHoldTwoNewCustomersAndLateCapture(t *testing.T) {
	s, owner := fixture(t)
	s.RealPayments = true
	ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
	defer cancel()
	doc := document()
	doc.Services[0].Deposit = 20
	result, err := s.Save(ctx, owner, identity.NewID("key"), 1, Save{Document: doc, Published: true})
	workspace := decode[Workspace](t, result, err)
	preset := offerPreset(t, "first_visit")
	preset.ServiceIDs = []string{workspace.Document.Services[0].ID}
	offer := saveOffer(t, s, owner, preset)

	input := bookingInput(t, workspace, "10:00")
	if err := s.DB.QueryRow(ctx, `SELECT ((clock_timestamp() AT TIME ZONE 'Asia/Tehran')::date + 1)::text`).Scan(&input.Date); err != nil {
		t.Fatal(err)
	}
	_, otherOwner := fixture(t)
	otherWorkspace := saveWorkspace(t, s, otherOwner, true)
	otherClient := client(t, s, otherOwner)
	result, err = s.Book(ctx, otherOwner, identity.NewID("key"), Book{
		ClientID: otherClient.ID, ServiceID: otherWorkspace.Document.Services[0].ID, Date: input.Date, Start: input.Start,
	})
	otherBooking := decode[Appointment](t, result, err)
	snapshot := func(id string) []byte {
		t.Helper()
		var value []byte
		if err := s.DB.QueryRow(ctx, `SELECT to_jsonb(a) FROM appointments a WHERE id=$1`, id).Scan(&value); err != nil {
			t.Fatal(err)
		}
		return value
	}
	otherBefore := snapshot(otherBooking.ID)

	previousCustomer := bookingCustomer(t, s)
	entrants := [2]int64{bookingCustomer(t, s), bookingCustomer(t, s)}
	sim := money.Simulator{DB: s.DB} // Database-only, never sends a payment.
	finance := &money.Store{DB: s.DB, Gateway: sim, Key: bytes.Repeat([]byte{5}, 32), PaymentsEnabled: true, RefundsEnabled: true, Origin: "https://example.test"}
	process := func(id string) {
		t.Helper()
		if err := finance.Process(ctx, "payment", id); err != nil {
			t.Fatal(err)
		}
	}
	wallet := func(actor int64, available, held string) {
		t.Helper()
		got, err := finance.Wallet(ctx, "customer", actor)
		if err != nil || got.Available != available || got.Held != held {
			t.Fatalf("wallet: available=%s held=%s err=%v; want %s/%s", got.Available, got.Held, err, available, held)
		}
	}
	paymentState := func(actor int64, id, want string) {
		t.Helper()
		var got string
		if err := s.DB.QueryRow(ctx, `SELECT state FROM money_payments WHERE id=$1 AND actor_id=$2 AND realm='customer'`, id, actor).Scan(&got); err != nil || got != want {
			t.Fatalf("payment: state=%s err=%v; want %s", got, err, want)
		}
	}
	quoteFor := func(actor int64) BookingQuote {
		t.Helper()
		quote, err := s.QuoteForCustomer(ctx, workspace.Username, input, actor)
		if err != nil {
			t.Fatal(err)
		}
		if quote.BusinessID != workspace.ID || quote.AppliedOffer == nil || quote.AppliedOffer.OfferID != offer.ID ||
			quote.Total != "1250000" || quote.DueNow != "250000" || quote.Duration != 30 {
			t.Fatal("fixture needs a 30-minute offer-backed quote and an exact positive deposit")
		}
		return quote
	}
	checkQuote := func(got, want BookingQuote) {
		t.Helper()
		if got.BusinessID != want.BusinessID || got.Total != want.Total || got.DueNow != want.DueNow ||
			got.PolicyVersion != want.PolicyVersion || !got.StartsAt.Equal(want.StartsAt) ||
			!got.EndsAt.Equal(want.EndsAt) || !reflect.DeepEqual(got.Services, want.Services) ||
			got.AppliedOffer == nil || want.AppliedOffer == nil || got.AppliedOffer.OfferID != want.AppliedOffer.OfferID {
			t.Fatal("booking changed its attached quote, offer, services or appointment window")
		}
	}
	receipt := func(actor int64, id string) CustomerBooking {
		t.Helper()
		got, err := s.CustomerBooking(ctx, actor, id)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}

	// The initial wallet credit supplies only part of the old deposit. No worker
	// is started; Process below issues or verifies only the explicitly named fake payment.
	result, err = finance.Purchase(ctx, "customer", previousCustomer, identity.NewID("key"), money.PurchaseInput{Amount: "100000"})
	source := decode[money.Payment](t, result, err)
	process(source.ID)
	if err := sim.Control(ctx, source.ID, "settled"); err != nil {
		t.Fatal(err)
	}
	process(source.ID)
	wallet(previousCustomer, "100000", "0")

	oldQuote := quoteFor(previousCustomer)
	result, err = s.CreateBooking(ctx, previousCustomer, identity.NewID("key"), checkoutInput(t, workspace.Username, input, oldQuote))
	oldBooking := decode[CustomerBooking](t, result, err)
	checkQuote(oldBooking.Quote, oldQuote)
	if oldBooking.Status != "held" || oldBooking.HoldExpiresAt == nil {
		t.Fatal("old booking never obtained the initial hold")
	}
	result, err = finance.Fund(ctx, previousCustomer, identity.NewID("key"), oldBooking.ID, money.FundInput{Wallet: "100000", Topup: "150000"})
	funding := decode[money.Funding](t, result, err)
	if funding.State != "pending" || funding.PaymentID == "" {
		t.Fatal("old booking must have separately allocated wallet funds and a pending top-up")
	}
	process(funding.PaymentID)
	paymentState(previousCustomer, funding.PaymentID, "ready")
	wallet(previousCustomer, "0", "100000")
	available := func() bool {
		t.Helper()
		slots, err := s.Availability(ctx, workspace.Username, input.Date, input.ServiceIDs)
		if err != nil {
			t.Fatal(err)
		}
		for _, slot := range slots.Slots {
			if slot.Start == input.Start {
				return true
			}
		}
		return false
	}
	if available() {
		t.Fatal("active part-funded hold did not reserve the time")
	}
	var job postgres.Job
	var jobState string
	if err := s.DB.QueryRow(ctx, `
		SELECT id,kind,payload,state FROM jobs
		WHERE dedupe_key=$1 AND available_at=$2
	`, "expire:"+oldBooking.ID, oldBooking.HoldExpiresAt).Scan(&job.ID, &job.Kind, &job.Payload, &jobState); err != nil ||
		job.Kind != "booking.hold_expire" || jobState != "queued" {
		t.Fatalf("expected the matching queued expiry job: kind=%s state=%s err=%v", job.Kind, jobState, err)
	}

	// Only the fixture times out the lease. Public availability may show the
	// newly free slot, but no read changes the old booking or its money.
	if _, err := s.DB.Exec(ctx, `UPDATE appointments SET hold_expires_at=clock_timestamp()-interval '1 second' WHERE id=$1`, oldBooking.ID); err != nil {
		t.Fatal(err)
	}
	if !available() {
		t.Fatal("expired hold did not release public availability")
	}
	quotes := [2]BookingQuote{quoteFor(entrants[0]), quoteFor(entrants[1])}
	checkouts := [2]CheckoutInput{
		checkoutInput(t, workspace.Username, input, quotes[0]),
		checkoutInput(t, workspace.Username, input, quotes[1]),
	}
	var beforeRace string
	if err := s.DB.QueryRow(ctx, `SELECT status FROM appointments WHERE id=$1`, oldBooking.ID).Scan(&beforeRace); err != nil || beforeRace != "held" {
		t.Fatalf("read-only quote phase changed the expired hold: status=%s err=%v", beforeRace, err)
	}
	wallet(previousCustomer, "0", "100000")

	type attempt struct {
		index  int
		key    string
		result postgres.Result
		err    error
	}
	results, ready := make(chan attempt, len(entrants)), make(chan struct{}, len(entrants))
	start := make(chan struct{})
	for i, actor := range entrants {
		go func() {
			key := identity.NewID("key")
			ready <- struct{}{}
			<-start
			result, err := s.CreateBooking(ctx, actor, key, checkouts[i])
			results <- attempt{i, key, result, err}
		}()
	}
	for range entrants {
		<-ready
	}
	close(start)
	var winner attempt
	var winningBooking CustomerBooking
	wins, conflicts := 0, 0
	for range entrants {
		a := <-results
		switch {
		case a.err == nil:
			wins++
			winner, winningBooking = a, decode[CustomerBooking](t, a.result, nil)
		case errors.Is(a.err, ErrConflict):
			conflicts++
		default:
			t.Fatalf("competing hold failed unexpectedly: %v", a.err)
		}
	}
	if wins != 1 || conflicts != 1 || winningBooking.Status != "held" || winningBooking.ID == oldBooking.ID {
		t.Fatalf("reopened slot: %d winners, %d conflicts, winning state=%s; want one new hold", wins, conflicts, winningBooking.Status)
	}
	checkQuote(winningBooking.Quote, quotes[winner.index])
	winnerBefore := snapshot(winningBooking.ID)
	oldCancelled := receipt(previousCustomer, oldBooking.ID)
	checkQuote(oldCancelled.Quote, oldQuote)
	if oldCancelled.Status != "cancelled" || oldCancelled.PaymentStatus != "refunded" {
		t.Fatalf("old booking did not release its partial funds: %s/%s", oldCancelled.Status, oldCancelled.PaymentStatus)
	}
	wallet(previousCustomer, "100000", "0")

	// Deliver the original durable fake capture only after the new winner is persisted.
	if err := sim.Control(ctx, funding.PaymentID, "settled"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		process(funding.PaymentID)
		if err := s.ExpireBookingJob(ctx, &job); err != nil {
			t.Fatal(err)
		}
	}
	paymentState(previousCustomer, funding.PaymentID, "paid")
	wallet(previousCustomer, "250000", "0")
	for _, actor := range entrants {
		wallet(actor, "0", "0")
	}
	oldAfter := receipt(previousCustomer, oldBooking.ID)
	if oldAfter.Status != "cancelled" || oldAfter.PaymentStatus != "refunded" || oldAfter.HoldExpiresAt != nil {
		t.Fatal("late capture changed the old booking instead of crediting its owner's wallet")
	}
	checkQuote(oldAfter.Quote, oldQuote)
	if !bytes.Equal(winnerBefore, snapshot(winningBooking.ID)) || !bytes.Equal(otherBefore, snapshot(otherBooking.ID)) {
		t.Fatal("late capture changed the winning hold or another owner's booking")
	}

	var oldFunds, sourceRemaining, capturedRemaining, releasedAmount, capturedAmount int64
	var originalReturned bool
	var releaseCount, captureCount, sendCount, stillCovering int
	if err := s.DB.QueryRow(ctx, `
		SELECT COALESCE((SELECT balance FROM money_accounts WHERE id='booking:'||$1),0),
			l.available, b.returned, c.available
		FROM money_lots l JOIN money_booking_lots b USING(payment_id)
		JOIN money_lots c ON c.payment_id=$3 AND c.customer_id=l.customer_id
		WHERE b.booking_id=$1 AND l.payment_id=$2 AND l.customer_id=$4
	`, oldBooking.ID, source.ID, funding.PaymentID, previousCustomer).Scan(&oldFunds, &sourceRemaining, &originalReturned, &capturedRemaining); err != nil ||
		oldFunds != 0 || !originalReturned || sourceRemaining != 100000 || capturedRemaining != 150000 {
		t.Fatalf("old booking or source-lot amount not conserved: held=%d source=%d returned=%t capture=%d err=%v",
			oldFunds, sourceRemaining, originalReturned, capturedRemaining, err)
	}
	if err := s.DB.QueryRow(ctx, `
		SELECT count(*) FILTER(WHERE kind='booking.released' AND reference=$1),
			COALESCE(sum(amount) FILTER(WHERE kind='booking.released' AND reference=$1 AND credit=$3),0),
			count(*) FILTER(WHERE kind='wallet.topup' AND reference=$2),
			COALESCE(sum(amount) FILTER(WHERE kind='wallet.topup' AND reference=$2 AND credit=$3),0)
		FROM money_transfers WHERE reference IN ($1,$2)
	`, oldBooking.ID, funding.PaymentID, money.Account("customer", previousCustomer)).Scan(&releaseCount, &releasedAmount, &captureCount, &capturedAmount); err != nil ||
		releaseCount != 1 || releasedAmount != 100000 || captureCount != 1 || capturedAmount != 150000 {
		t.Fatalf("release/capture not exactly once to old customer: release=%d/%d capture=%d/%d err=%v",
			releaseCount, releasedAmount, captureCount, capturedAmount, err)
	}
	if err := s.DB.QueryRow(ctx, `SELECT calls FROM money_simulator WHERE id=$1`, funding.PaymentID).Scan(&sendCount); err != nil || sendCount != 1 {
		t.Fatalf("original gateway request count=%d, err=%v; want one", sendCount, err)
	}
	if err := s.DB.QueryRow(ctx, `
		SELECT count(*) FROM appointments
		WHERE business_id=$1 AND starts_at<$3 AND ends_at>$2
		  AND status IN ('held','confirmed','in_progress','completed')
	`, workspace.ID, oldQuote.StartsAt, oldQuote.EndsAt).Scan(&stillCovering); err != nil || stillCovering != 1 {
		t.Fatalf("overlapping capacity count=%d, err=%v; want one", stillCovering, err)
	}
	var oldOfferState, winningOfferState string
	if err := s.DB.QueryRow(ctx, `
		SELECT old.state, winner.state
		FROM offer_redemptions old JOIN offer_redemptions winner ON winner.offer_id=old.offer_id
		WHERE old.booking_id=$1 AND winner.booking_id=$2 AND old.business_id=$3 AND winner.business_id=$3
	`, oldBooking.ID, winningBooking.ID, workspace.ID).Scan(&oldOfferState, &winningOfferState); err != nil ||
		oldOfferState != "released" || winningOfferState != "reserved" {
		t.Fatalf("old/new offer allocations: %s/%s err=%v", oldOfferState, winningOfferState, err)
	}
	result, err = s.CreateBooking(ctx, entrants[winner.index], winner.key, checkouts[winner.index])
	replay := decode[CustomerBooking](t, result, err)
	if replay.ID != winningBooking.ID || !bytes.Equal(winnerBefore, snapshot(winningBooking.ID)) {
		t.Fatal("winning command replay changed the existing hold")
	}
	checkQuote(replay.Quote, quotes[winner.index])
}
