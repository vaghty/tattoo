package money

import (
	"context"
	"errors"
	"maps"
	"testing"
	"time"

	"vaghty.com/barbers/internal/identity"
)

// The completed appointment is setup only. Recording and replaying the
// offline payment must go through the ordinary provider command.
func TestRecordCashAfterCompletionUpdatesReceiptWithoutWalletEffects(t *testing.T) {
	s, customer, provider, business := paymentLifecycleFixture(t)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	id := booking(t, s, customer, business)
	if _, err := s.DB.Exec(ctx, `
		UPDATE appointments
		SET status='completed',hold_expires_at=NULL,payment_status='none',
		    starts_at=clock_timestamp()-interval '2 hours',
		    ends_at=clock_timestamp()-interval '90 minutes',
		    completed_at=clock_timestamp()-interval '1 hour',
		    offline_rial=125000,collected_rial=125000,settlement_requested=true
		WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	s.Gateway = nil // Recording an amount paid offline cannot need an adapter.

	type receipt struct {
		identity                 string
		online, offline, version int64
		collected                int64
		requested                bool
	}
	read := func() receipt {
		t.Helper()
		var result receipt
		err := s.DB.QueryRow(ctx, `
			SELECT (to_jsonb(a)-ARRAY['online_rial','offline_rial','collected_rial','version','settlement_requested'])::text,
			       online_rial,offline_rial,version,collected_rial,settlement_requested
			FROM appointments a WHERE id=$1`, id).
			Scan(&result.identity, &result.online, &result.offline, &result.version, &result.collected, &result.requested)
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	before := read()
	key := identity.NewID("key")
	reply, err := s.RecordCash(ctx, provider, key, id, "175000")
	got := decode[map[string]string](t, reply, err)
	if reply.Status != 200 || got["booking_id"] != id || got["state"] != "recorded" {
		t.Fatalf("unexpected offline receipt response: %v", got)
	}
	want := before
	want.offline, want.collected, want.version, want.requested = 300000, 300000, before.version+1, false
	if after := read(); after != want {
		t.Fatal("recording cash changed other appointment fields or did not record the correct amount")
	}
	replay, err := s.RecordCash(ctx, provider, key, id, "175000")
	if !maps.Equal(decode[map[string]string](t, replay, err), got) || read() != want {
		t.Fatal("same-command replay duplicated or changed the record")
	}
	if _, err := s.RecordCash(ctx, provider, identity.NewID("key"), id, "700010"); !errors.Is(err, ErrConflict) || read() != want {
		t.Fatalf("an amount above the remaining balance was accepted or changed the receipt: %v", err)
	}

	var bookings, accounts, transfers, sources, intents int
	err = s.DB.QueryRow(ctx, `
		SELECT (SELECT count(*) FROM appointments WHERE business_id=$1),
		       (SELECT count(*) FROM money_accounts WHERE id IN ($2,$3,$4) OR balance<>0),
		       (SELECT count(*) FROM money_transfers),
		       (SELECT count(*) FROM money_lots),
		       (SELECT count(*) FROM money_payments)`, business, Account("customer", customer), Account("provider", provider), "booking:"+id).
		Scan(&bookings, &accounts, &transfers, &sources, &intents)
	if err != nil || bookings != 1 || accounts != 0 || transfers != 0 || sources != 0 || intents != 0 {
		t.Fatalf("offline receipt caused unexpected capacity or financial effects: %d %d %d %d %d (%v)",
			bookings, accounts, transfers, sources, intents, err)
	}
}
