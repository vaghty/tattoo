package shop

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

func TestBookingHoldExpiryRecoversAfterWorkerLostBeforeAck(t *testing.T) {
	s, owner := fixture(t)
	s.MockPayments = true // Create an unpaid hold with synthetic customer and no vendor contact.
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	doc := document()
	doc.Services[0].Deposit = 20
	result, err := s.Save(ctx, owner, identity.NewID("key"), 1, Save{Document: doc, Published: true})
	workspace := decode[Workspace](t, result, err)
	customer := bookingCustomer(t, s)
	input := bookingInput(t, workspace, "10:00")
	quote, err := s.QuoteForCustomer(ctx, workspace.Username, input, customer)
	if err != nil {
		t.Fatal(err)
	}
	result, err = s.CreateBooking(ctx, customer, identity.NewID("key"), checkoutInput(t, workspace.Username, input, quote))
	booking := decode[CustomerBooking](t, result, err)
	assertHold := func(wantState string, wantVersion int64, wantExpiry bool) {
		t.Helper()
		var state string
		var version int64
		var hasExpiry bool
		err := s.DB.QueryRow(ctx, "SELECT status,version,hold_expires_at IS NOT NULL FROM appointments WHERE id=$1", booking.ID).Scan(&state, &version, &hasExpiry)
		if err != nil || state != wantState || version != wantVersion || hasExpiry != wantExpiry {
			t.Fatalf("hold state=%q version=%d expiry=%t error=%v; want %q/%d/%t", state, version, hasExpiry, err, wantState, wantVersion, wantExpiry)
		}
	}
	var originalVersion int64
	if err := s.DB.QueryRow(ctx, "SELECT version FROM appointments WHERE id=$1", booking.ID).Scan(&originalVersion); err != nil {
		t.Fatal(err)
	}
	assertHold("held", originalVersion, true)

	const kind = "booking.hold_expire"
	var jobID int64
	// Advance only this fixture's deadlines without sleeping or asking another worker to run.
	err = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "UPDATE appointments SET hold_expires_at=clock_timestamp()-interval '1 second' WHERE id=$1", booking.ID); err != nil {
			return err
		}
		return tx.QueryRow(ctx, "UPDATE jobs SET available_at=clock_timestamp()-interval '1 day' WHERE kind=$1 AND dedupe_key=$2 AND state='queued' RETURNING id", kind, "expire:"+booking.ID).Scan(&jobID)
	})
	if err != nil {
		t.Fatal(err)
	}
	first, err := postgres.Claim(ctx, s.DB, []string{kind}, 45*time.Second)
	if err != nil || first == nil || first.ID != jobID || first.Attempts != 1 {
		t.Fatalf("first worker did not claim the fixture job: %v", err)
	}

	// The handler commits before Finish. Simulate losing the worker at that boundary.
	if err := s.ExpireBookingJob(ctx, first); err != nil {
		t.Fatal(err)
	}
	assertHold("cancelled", originalVersion+1, false)
	tag, err := s.DB.Exec(ctx, "UPDATE jobs SET lease_until=clock_timestamp()-interval '1 second' WHERE id=$1 AND state='running' AND lease_token=$2 AND completed_at IS NULL", jobID, first.Token)
	if err != nil || tag.RowsAffected() != 1 {
		t.Fatalf("expected the first attempt to remain durably unacknowledged: %v", err)
	}

	second, err := postgres.Claim(ctx, s.DB, []string{kind}, 45*time.Second)
	if err != nil || second == nil || second.ID != jobID || second.Attempts != 2 || second.Token == first.Token {
		t.Fatalf("second worker did not reclaim the same job with a new lease: %v", err)
	}
	if err := postgres.Finish(ctx, s.DB, first, ""); !errors.Is(err, postgres.ErrLeaseLost) {
		t.Fatalf("old worker acknowledged the reclaimed lease: %v", err)
	}
	if err := s.ExpireBookingJob(ctx, second); err != nil {
		t.Fatal(err)
	}
	assertHold("cancelled", originalVersion+1, false)
	if err := postgres.Finish(ctx, s.DB, second, ""); err != nil {
		t.Fatal(err)
	}
	if err := postgres.Finish(ctx, s.DB, second, ""); !errors.Is(err, postgres.ErrLeaseLost) {
		t.Fatalf("completed lease accepted another acknowledgment: %v", err)
	}

	var completed int
	err = s.DB.QueryRow(ctx, "SELECT count(*) FROM jobs WHERE id=$1 AND state='complete' AND attempts=2 AND completed_at IS NOT NULL AND lease_token IS NULL AND lease_until IS NULL", jobID).Scan(&completed)
	if err != nil || completed != 1 {
		t.Fatalf("expected one durably completed job; count=%d error=%v", completed, err)
	}
}
