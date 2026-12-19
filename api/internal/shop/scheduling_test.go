package shop

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/subscription"
)

func TestPaidSchedulingRace(t *testing.T) {
	isolateEnrollment(t)
	s, owner := fixture(t)
	assertEnrollmentSchema(t, s)
	ctx := context.Background()
	s.SchedulingOnly = true
	doc := document()
	doc.Services[0].Deposit = 20
	doc.Services = append(doc.Services, Service{Name: "نمونه", Duration: 15})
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
	if e != nil || q.Total != "" || q.DueNow != "0" || q.Deposit != "0" || q.PolicyVersion != "schedule-v1" {
		t.Fatalf("quote %v %s", e, q.PolicyVersion)
	}
	input := checkoutInput(t, w.Username, in, q)
	// Toggle off blocks new intake but must not invalidate an existing offer.
	applicant := bookingCustomer(t, s)
	if _, err := s.CreateCustomBookingRequest(ctx, applicant, "disabled-custom", CustomBookingRequestInput{Username: w.Username, Note: "نمونه"}); err != ErrBookingUnavailable {
		t.Fatalf("disabled intake %v", err)
	}
	toggle := func(on bool) {
		current, err := s.Get(ctx, owner)
		if err != nil {
			t.Fatal(err)
		}
		current.Document.CustomRequestsEnabled = &on
		r, e := s.Save(ctx, owner, identity.NewID("toggle"), current.Version, Save{Document: current.Document, Published: true})
		w = decode[Workspace](t, r, e)
		public, err := s.PublicUsername(ctx, w.Username)
		if err != nil || public.Document.CustomRequestsEnabled == nil || *public.Document.CustomRequestsEnabled != on {
			t.Fatalf("public switch %v", err)
		}
	}
	toggle(true)
	brief := createCustom(t, s, w, applicant)
	offer := offerCustom(t, s, owner, brief, BookingRequestAction{Duration: 30, Total: "21000000"})
	toggle(false)
	q, e = s.Quote(ctx, w.Username, in)
	if e != nil {
		t.Fatal(e)
	}
	input = checkoutInput(t, w.Username, in, q)
	accept := BookingRequestAction{Action: "accept", Version: offer.Version, Revision: 1, Date: in.Date, Start: in.Start}
	// Lose verified access after quotation. Neither a saved customer offer nor
	// a fresh instant quote may bypass the final policy check.
	if tag, err := s.DB.Exec(ctx, `UPDATE subscription_grants SET state='revoked',
 reversal_reference='fixture-reversal',reversal_reason='synthetic access interruption'
 WHERE business_id=$1 AND source_kind='paid' AND state='active'`, w.ID); err != nil || tag.RowsAffected() != 1 {
		t.Fatal("access fixture", err)
	}
	if _, err := s.RespondBookingRequest(ctx, "customer", applicant, "", offer.ID, "locked-offer", accept); !errors.Is(err, ErrBookingUnavailable) {
		t.Fatal("offer bypass after access loss", err)
	}
	if _, err := s.CreateBooking(ctx, bookingCustomer(t, s), "locked-instant", input); !errors.Is(err, ErrBookingUnavailable) {
		t.Fatal("instant bypass after access loss", err)
	}
	var appointments int
	if err := s.DB.QueryRow(ctx, "SELECT count(*) FROM appointments WHERE business_id=$1", w.ID).Scan(&appointments); err != nil || appointments != 0 {
		t.Fatal("appointment survived denial", appointments, err)
	}
	r, e = m.PurchaseSubscription(ctx, owner, "renew-after-interruption", "pro-1m-v1")
	if e != nil {
		t.Fatal(e)
	}
	previous := purchase.ID
	if err := json.Unmarshal(r.Body, &purchase); err != nil || purchase.ID == previous {
		t.Fatal("missing renewal", err)
	}
	if err := m.Process(ctx, "payment", purchase.ID); err != nil {
		t.Fatal(err)
	}
	if err := sim.Control(ctx, purchase.ID, "settled"); err != nil {
		t.Fatal(err)
	}
	if err := m.Process(ctx, "payment", purchase.ID); err != nil {
		t.Fatal(err)
	}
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

func TestSchedulingOptionalPrice(t *testing.T) {
	s := Store{SchedulingOnly: true}
	d := document()
	d.Services[0].ID = "first"
	d.Services = append(d.Services, Service{ID: "second", Name: "مدل", Duration: 20})
	w := Workspace{Document: d}
	if e := validate(d); e != nil {
		t.Fatal(e)
	}
	q, e := s.makeQuote(w, bookingInput(t, w, "10:00"), time.Now())
	if e != nil || q.Duration != 50 || q.Total != "" || q.Services[0].Price != "2500000" || q.Services[1].Price != "" {
		t.Errorf("mixed total %q duration %d: %v", q.Total, q.Duration, e)
	}
	for _, value := range []string{"0", "-1", "bad", "  ", "199999", "100000000001"} {
		if validSchedulePrice(value) {
			t.Errorf("accepted %q", value)
		}
	}
	d.Services[1].Duration = 0
	if validate(d) == nil {
		t.Error("missing duration")
	}
}

func TestConcurrentSalonArchive(t *testing.T) {
	isolateEnrollment(t)
	s, owner := fixture(t)
	assertEnrollmentSchema(t, s)
	ctx := context.Background()
	d := document()
	d.Services = append(d.Services, Service{Name: "نمونه", Duration: 15})
	r, err := s.Save(ctx, owner, "initial-salon", 1, Save{Document: d, Published: true})
	w := decode[Workspace](t, r, err)
	if _, err = s.DB.Exec(ctx, "UPDATE businesses SET business_type='salon' WHERE id=$1", w.ID); err != nil {
		t.Fatal(err)
	}
	s.SchedulingOnly = true
	start := make(chan struct{})
	results := make(chan error, 2)
	for i := range 2 {
		edit := w.Document
		edit.Services = append([]Service(nil), edit.Services...)
		edit.Services[i].Archived = true
		go func() {
			<-start
			_, e := s.Save(ctx, owner, identity.NewID("archive"), w.Version, Save{Document: edit, Published: true})
			results <- e
		}()
	}
	close(start)
	a, b := <-results, <-results
	if !(a == nil && errors.Is(b, ErrStale) || b == nil && errors.Is(a, ErrStale)) {
		t.Fatal(a, b)
	}
	current, err := s.Get(ctx, owner)
	if err != nil || !current.Published || len(current.Document.Services) != 2 || current.Document.Services[0].Archived == current.Document.Services[1].Archived {
		t.Fatal("expected exactly one active service", err)
	}
	for i := range current.Document.Services {
		current.Document.Services[i].Archived = true
	}
	if _, err = s.Save(ctx, owner, "last-archive", current.Version, Save{Document: current.Document, Published: true}); !errors.Is(err, ErrIncomplete) {
		t.Fatal("published empty salon", err)
	}
}
