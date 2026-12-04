package shop

import (
	"bytes"
	"errors"
	"sync"
	"testing"
	"time"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

func createCustom(t *testing.T, s Store, w Workspace, customer int64) BookingRequestCommand {
	t.Helper()
	r, e := s.CreateCustomBookingRequest(t.Context(), customer, identity.NewID("key"), CustomBookingRequestInput{Username: w.Username, Note: "درخواست طراحی مدل اختصاصی"})
	return decode[BookingRequestCommand](t, r, e)
}

func offerCustom(t *testing.T, s Store, owner int64, request BookingRequestCommand, terms BookingRequestAction) BookingRequestCommand {
	t.Helper()
	terms.Action = "offer"
	terms.Version = request.Version
	r, e := s.RespondBookingRequest(t.Context(), "provider", owner, "", request.ID, identity.NewID("key"), terms)
	return decode[BookingRequestCommand](t, r, e)
}

func TestCustomBookingStandaloneIntakeAndOwnerOnlyAttachments(t *testing.T) {
	s, owner := fixture(t)
	_, foreign := fixture(t)
	w := saveWorkspace(t, s, owner, true)
	ctx := t.Context()
	// Standalone intake does not depend on services even for a historical
	// published workspace without an active catalogue.
	if _, e := s.DB.Exec(ctx, `UPDATE businesses SET document=jsonb_set(document,'{services}','[]'::jsonb) WHERE id=$1`, w.ID); e != nil {
		t.Fatal(e)
	}
	customer, other := bookingCustomer(t, s), bookingCustomer(t, s)
	note := "طرح سفارشی\nجزئیات اندازه"
	image := bytes.Repeat([]byte{22}, 64) // opaque normalized attachment fixture
	key := identity.NewID("key")
	in := CustomBookingRequestInput{Username: w.Username, Note: note, Attachments: []CustomAttachmentInput{{MIME: "image/png", Data: image}}}
	raw, e := s.CreateCustomBookingRequest(ctx, customer, key, in)
	r := decode[BookingRequestCommand](t, raw, e)
	if r.BookingID != "" {
		t.Fatal(r)
	}
	raw, e = s.CreateCustomBookingRequest(ctx, customer, key, in)
	if again := decode[BookingRequestCommand](t, raw, e); again != r {
		t.Fatal(again, r)
	}
	changed := in
	changed.Note += " جدید"
	if _, e = s.CreateCustomBookingRequest(ctx, customer, key, changed); !errors.Is(e, postgres.ErrKeyReused) {
		t.Fatal(e)
	}
	wrongTenant := in
	wrongTenant.ExpectedBusinessID = "foreign"
	if _, e = s.CreateCustomBookingRequest(ctx, customer, identity.NewID("key"), wrongTenant); !errors.Is(e, ErrMissing) {
		t.Fatal(e)
	}
	bad := in
	bad.Note = ""
	if _, e = s.CreateCustomBookingRequest(ctx, customer, identity.NewID("key"), bad); !errors.Is(e, ErrInvalid) {
		t.Fatal(e)
	}

	p := requireRequest(t, s, "provider", owner, r.ID, "requested")
	if p.Kind != "custom" || p.Note != note || p.Quote.Date != "" || p.Quote.Total != "" || len(p.Quote.Services) != 0 || len(p.Attachments) != 1 {
		t.Fatal(p)
	}
	aid := p.Attachments[0].ID
	rows, e := s.ListPendingCustomBookingRequests(ctx, owner)
	if e != nil || len(rows.Items) != 1 || rows.Items[0].ID != r.ID || rows.Items[0].Note != "" || len(rows.Items[0].Attachments) != 0 {
		t.Fatal(rows, e)
	}
	for _, x := range []struct {
		realm  string
		actor  int64
		tenant string
	}{{"provider", foreign, ""}, {"customer", other, ""}, {"customer", customer, "foreign"}} {
		if _, _, e = s.ReadBookingRequestAttachment(ctx, x.realm, x.actor, x.tenant, r.ID, aid); !errors.Is(e, ErrMissing) {
			t.Fatalf("unowned file: %v", e)
		}
	}
	mime, data, e := s.ReadBookingRequestAttachment(ctx, "customer", customer, w.ID, r.ID, aid)
	if e != nil || !bytes.Equal(data, image) || mime != "image/png" {
		t.Fatal(mime, e)
	}
	var stored []byte
	if e = s.DB.QueryRow(ctx, `SELECT payload FROM booking_request_attachments WHERE request_id=$1`, r.ID).Scan(&stored); e != nil || len(stored) != len(image)+28 || bytes.Contains(stored, image) {
		t.Fatal("not protected", e)
	}
	if _, e = s.RespondBookingRequest(ctx, "provider", owner, "", r.ID, identity.NewID("key"), BookingRequestAction{Action: "offer", Version: 1, Duration: 45, Total: "7000000", Deposit: "7000010"}); !errors.Is(e, ErrInvalid) {
		t.Fatal(e)
	}
	respondApproval(t, s, "provider", owner, r.ID, "decline", 1, 0)
	p = requireRequest(t, s, "customer", customer, r.ID, "declined")
	if p.Proposal != nil || p.BookingID != "" {
		t.Fatal(p)
	}
	rows, e = s.ListPendingCustomBookingRequests(ctx, owner)
	if e != nil || len(rows.Items) != 0 {
		t.Fatal(rows, e)
	}
}

func TestCustomBookingQuoteSlotsAndAtomicConfirmation(t *testing.T) {
	s, owner := fixture(t)
	w := saveWorkspace(t, s, owner, true)
	a, b := bookingCustomer(t, s), bookingCustomer(t, s)
	ctx := t.Context()
	first, second := createCustom(t, s, w, a), createCustom(t, s, w, b)
	quote := BookingRequestAction{Duration: 95, Total: "21000000"}
	x, y := offerCustom(t, s, owner, first, quote), offerCustom(t, s, owner, second, quote)
	date := time.Now().In(Tehran).AddDate(0, 0, 1).Format("2006-01-02")
	slots, e := s.CustomBookingRequestSlots(ctx, a, "", first.ID, date, x.Version, 1)
	if e != nil || slots.Duration != 95 || len(slots.Slots) == 0 || slots.Slots[0] != (Interval{"09:00", "10:35"}) {
		t.Fatal(slots, e)
	}
	if _, e = s.CustomBookingRequestSlots(ctx, b, "", first.ID, date, x.Version, 1); !errors.Is(e, ErrMissing) {
		t.Fatal(e)
	}
	if _, e = s.CustomBookingRequestSlots(ctx, a, "", first.ID, date, x.Version, 2); !errors.Is(e, ErrRequestRevision) {
		t.Fatal(e)
	}
	// Preview/offer do not hold capacity and can be declined without a booking.
	var before int
	if e = s.DB.QueryRow(ctx, `SELECT COUNT(*) FROM appointments WHERE business_id=$1`, w.ID).Scan(&before); e != nil || before != 0 {
		t.Fatal(before, e)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for _, v := range []struct {
		r BookingRequestCommand
		c int64
	}{{x, a}, {y, b}} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, e := s.RespondBookingRequest(ctx, "customer", v.c, "", v.r.ID, identity.NewID("key"), BookingRequestAction{Action: "accept", Version: v.r.Version, Revision: 1, Date: date, Start: "09:00"})
			errs <- e
		}()
	}
	wg.Wait()
	close(errs)
	confirms, conflicts := 0, 0
	for e := range errs {
		if e == nil {
			confirms++
		} else if errors.Is(e, ErrConflict) {
			conflicts++
		} else {
			t.Fatal(e)
		}
	}
	if confirms != 1 || conflicts != 1 {
		t.Fatal(confirms, conflicts)
	}
	var start, end time.Time
	var serviceID, state, price string
	if e = s.DB.QueryRow(ctx, `SELECT starts_at,ends_at,service_id,status,price_rial::text FROM appointments WHERE business_id=$1`, w.ID).Scan(&start, &end, &serviceID, &state, &price); e != nil || end.Sub(start) != 95*time.Minute || state != "confirmed" || price != "21000000" || (serviceID != first.ID && serviceID != second.ID) {
		t.Fatal(start, end, serviceID, state, price, e)
	}
}

func TestCustomBookingDepositAndCustomerDecline(t *testing.T) {
	s, owner := fixture(t)
	s.MockPayments = true
	w := saveWorkspace(t, s, owner, true)
	a := bookingCustomer(t, s)
	ctx := t.Context()
	r := createCustom(t, s, w, a)
	date := time.Now().In(Tehran).AddDate(0, 0, 1).Format("2006-01-02")
	q := offerCustom(t, s, owner, r, BookingRequestAction{Duration: 40, Total: "21000000", Deposit: "3500000", Date: date, Start: "09:30"})
	p := requireRequest(t, s, "customer", a, r.ID, "offered")
	if p.Proposal.Date != date || p.Proposal.Deposit != "3500000" || p.Proposal.Remaining != "17500000" {
		t.Fatal(p.Proposal)
	}
	decline := respondApproval(t, s, "customer", a, r.ID, "decline", q.Version, 1)
	if decline.BookingID != "" {
		t.Fatal(decline)
	}
	r = createCustom(t, s, w, a)
	q = offerCustom(t, s, owner, r, BookingRequestAction{Duration: 40, Total: "21000000", Deposit: "3500000"})
	result, e := s.RespondBookingRequest(ctx, "customer", a, "", r.ID, identity.NewID("key"), BookingRequestAction{Action: "accept", Version: q.Version, Revision: 1, Date: date, Start: "09:30"})
	hold := decode[BookingRequestCommand](t, result, e)
	requireRequest(t, s, "provider", owner, r.ID, "payment_pending")
	b, e := s.CustomerBooking(ctx, a, hold.BookingID)
	if e != nil || b.Status != "held" || b.Quote.DueNow != "3500000" || b.HoldExpiresAt == nil {
		t.Fatal(b, e)
	}
	if _, e = s.ConfirmBooking(ctx, a, identity.NewID("key"), hold.BookingID, "success"); e != nil {
		t.Fatal(e)
	}
	requireRequest(t, s, "customer", a, r.ID, "confirmed")
}
