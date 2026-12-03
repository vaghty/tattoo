package shop

import (
	"context"
	"errors"
	"testing"
	"time"
	"vaghty.com/barbers/internal/identity"
)

func TestCheckoutBindsUsernameQuoteHostAndReplay(t *testing.T) {
	s, ownerA := fixture(t)
	_, ownerB := fixture(t)
	ctx := context.Background()
	a, b := saveWorkspace(t, s, ownerA, true), saveWorkspace(t, s, ownerB, true)
	now := time.Now()
	grantID := identity.NewID("grant")
	if _, err := s.DB.Exec(ctx, `INSERT INTO subscription_grants(id,business_id,source_kind,source_reference,policy_version,state,starts_at,ends_at,anchor_at,reason,recorded_by)
		VALUES($1,$2,'manual',$1,'admin-pro-grant-v1','active',$3,$4,$3,'Vaghty isolated tenant test','fixture:tenant')`, grantID, b.ID, now.Add(-time.Hour), now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	customer := bookingCustomer(t, s)
	selection := bookingInput(t, b, "10:00")
	quote, err := s.Quote(ctx, b.Username, selection)
	if err != nil {
		t.Fatal(err)
	}
	in := checkoutInput(t, b.Username, selection, quote)
	key := identity.NewID("key")
	in.Username = a.Username
	if _, err = s.CreateBooking(ctx, customer, key, in); !errors.Is(err, ErrMissing) {
		t.Fatalf("mixed username: %v", err)
	}
	in.Username = b.Username
	in.ExpectedBusinessID = a.ID
	if _, err = s.CreateBooking(ctx, customer, key, in); !errors.Is(err, ErrMissing) {
		t.Fatalf("mixed host: %v", err)
	}
	var count int
	if err = s.DB.QueryRow(ctx, `SELECT count(*) FROM appointments WHERE customer_id=$1`, customer).Scan(&count); err != nil || count != 0 {
		t.Fatalf("rejected checkout wrote appointment: %d %v", count, err)
	}
	in.ExpectedBusinessID = b.ID
	result, err := s.CreateBooking(ctx, customer, key, in)
	created := decode[CustomerBooking](t, result, err)
	if created.Quote.BusinessID != b.ID {
		t.Fatal("wrong business")
	}
	// Host validation happens before idempotency replay too.
	in.ExpectedBusinessID = a.ID
	if _, err = s.CreateBooking(ctx, customer, key, in); !errors.Is(err, ErrMissing) {
		t.Fatalf("foreign replay: %v", err)
	}
	in.ExpectedBusinessID = b.ID
	result, err = s.CreateBooking(ctx, customer, key, in)
	if replay := decode[CustomerBooking](t, result, err); replay.ID != created.ID {
		t.Fatal("same intent was not replayed")
	}
	// A retained alias resolves to the same business and retains the intent.
	alias := "alias-" + b.Username[7:]
	if _, err = s.RenameUsername(ctx, ownerB, identity.NewID("key"), b.Version, alias); err != nil {
		t.Fatal(err)
	}
	result, err = s.CreateBooking(ctx, customer, key, in)
	if replay := decode[CustomerBooking](t, result, err); replay.ID != created.ID {
		t.Fatal("rename stranded existing intent")
	}
}
