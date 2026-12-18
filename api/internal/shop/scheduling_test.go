package shop

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/subscription"
)

func TestPaidSchedulingRace(t *testing.T) {
	isolateEnrollment(t)
	s, owner := fixture(t)
	ctx := context.Background()
	s.SchedulingOnly = true
	doc := document()
	doc.Services[0].Deposit = 20
	r, e := s.Save(ctx, owner, "salon-setup", 1, Save{Document: doc, Published: true})
	w := decode[Workspace](t, r, e)
	if _, e = s.DB.Exec(ctx, "UPDATE businesses SET business_type='salon' WHERE id=$1", w.ID); e != nil {
		t.Fatal(e)
	}
	in := bookingInput(t, w, "10:00")
	if _, e = s.Quote(ctx, w.Username, in); e == nil {
		t.Fatal("unpaid quote")
	}
	if _, e = s.DB.Exec(ctx, "UPDATE subscription_controls SET sales_enabled=true,active_catalogue_version=$1,policy_version=$2 WHERE singleton", subscription.ProCatalogueVersion, subscription.ProPolicyVersion); e != nil {
		t.Fatal(e)
	}
	sim := money.Simulator{DB: s.DB}
	m := &money.Store{DB: s.DB, Gateway: sim, PaymentsEnabled: true, ProSalesEnabled: true}
	m.RestrictToSubscriptions()
	r, e = m.PurchaseSubscription(ctx, owner, "pro-order", "pro-1m-v1")
	if e != nil {
		t.Fatal(e)
	}
	var purchase struct {
		ID string `json:"payment_id"`
	}
	if e = json.Unmarshal(r.Body, &purchase); e != nil {
		t.Fatal(e)
	}
	if e = m.Process(ctx, "payment", purchase.ID); e != nil {
		t.Fatal(e)
	}
	if e = sim.Control(ctx, purchase.ID, "settled"); e != nil {
		t.Fatal(e)
	}
	if e = m.Process(ctx, "payment", purchase.ID); e != nil {
		t.Fatal(e)
	}
	q, e := s.Quote(ctx, w.Username, in)
	if e != nil || q.DueNow != "0" || q.Deposit != "0" || q.PolicyVersion != "schedule-v1" {
		t.Fatalf("quote %v %s", e, q.PolicyVersion)
	}
	input := checkoutInput(t, w.Username, in, q)
	// Toggle off blocks new intake but must not invalidate an existing offer.
	applicant := bookingCustomer(t, s)
	if _, err := s.CreateCustomBookingRequest(ctx, applicant, "disabled-custom", CustomBookingRequestInput{Username: w.Username, Note: "نمونه"}); err != ErrBookingUnavailable {
		t.Fatalf("disabled intake %v", err)
	}
	toggle := func(on bool) {
		if _, err := s.DB.Exec(ctx, "UPDATE businesses SET custom_requests_enabled=$2 WHERE id=$1", w.ID, on); err != nil {
			t.Fatal(err)
		}
	}
	toggle(true)
	brief := createCustom(t, s, w, applicant)
	offer := offerCustom(t, s, owner, brief, BookingRequestAction{Duration: 30, Total: "21000000"})
	toggle(false)
	accept := BookingRequestAction{Action: "accept", Version: offer.Version, Revision: 1, Date: in.Date, Start: in.Start}
	results := make(chan error, 4)
	for range 2 {
		go func() {
			_, err := s.RespondBookingRequest(ctx, "customer", applicant, "", offer.ID, identity.NewID("key"), accept)
			results <- err
		}()
	}
	for _, customer := range []int64{bookingCustomer(t, s), bookingCustomer(t, s)} {
		go func() {
			key := identity.NewID("key")
			r, e := s.CreateBooking(ctx, customer, key, input)
			if e == nil {
				var b CustomerBooking
				if err := json.Unmarshal(r.Body, &b); err != nil || b.Status != "confirmed" || b.PaymentMode != "none" || b.HoldExpiresAt != nil {
					t.Errorf("status %s mode %s: %v", b.Status, b.PaymentMode, err)
				}
				if _, err := s.CreateBooking(ctx, customer, key, input); err != nil {
					t.Error(err)
				}
			}
			results <- e
		}()
	}
	successes := 0
	for range 4 {
		if err := <-results; err == nil {
			successes++
		} else if err != ErrConflict && err != ErrBookingUnavailable && !errors.Is(err, ErrRequestRevision) && err != ErrRequestClosed {
			t.Errorf("conflict: %v", err)
		}
	}
	var count, charges int
	if e = s.DB.QueryRow(ctx, "SELECT (SELECT count(*) FROM appointments WHERE business_id=$1 AND status='confirmed'),(SELECT count(*) FROM money_payments WHERE purpose<>'subscription')", w.ID).Scan(&count, &charges); e != nil || count != 1 || successes != 1 || charges != 0 {
		t.Fatalf("appointments %d successes %d charges %d err %v", count, successes, charges, e)
	}
}
