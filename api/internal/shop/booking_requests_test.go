package shop

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

func approvalWorkspace(t *testing.T, s Store, owner int64, deposit int) Workspace {
	t.Helper()
	d := document()
	d.Services[0].ApprovalRequired = true
	d.Services[0].Deposit = deposit
	d.Services = append(d.Services, Service{Name: "اصلاح فوری", Price: "1000000", Duration: 20})
	r, e := s.Save(t.Context(), owner, identity.NewID("key"), 1, Save{Document: d, Published: true})
	return decode[Workspace](t, r, e)
}

func submitApproval(t *testing.T, s Store, customer int64, w Workspace, start, note string) BookingRequestCommand {
	t.Helper()
	in := bookingInput(t, w, start)
	quote, e := s.QuoteForCustomer(t.Context(), w.Username, in, customer)
	if e != nil || !quote.ApprovalRequired {
		t.Fatal(quote, e)
	}
	r, e := s.CreateBookingRequest(t.Context(), customer, identity.NewID("key"), BookingRequestInput{CheckoutInput: checkoutInput(t, w.Username, in, quote), Note: note})
	return decode[BookingRequestCommand](t, r, e)
}

func respondApproval(t *testing.T, s Store, realm string, actor int64, id, action string, version, revision int64) BookingRequestCommand {
	t.Helper()
	r, e := s.RespondBookingRequest(t.Context(), realm, actor, "", id, identity.NewID("key"), BookingRequestAction{Action: action, Version: version, Revision: revision})
	return decode[BookingRequestCommand](t, r, e)
}

func requireRequest(t *testing.T, s Store, realm string, actor int64, id, state string) BookingRequest {
	t.Helper()
	r, e := s.GetBookingRequest(t.Context(), realm, actor, "", id)
	if e != nil || r.State != state {
		t.Fatalf("request %s: wanted %s, got %+v: %v", id, state, r, e)
	}
	return r
}

func TestBookingApprovalRevisionsCapacityAndPrivacy(t *testing.T) {
	s, owner := fixture(t)
	ctx := t.Context()
	w := approvalWorkspace(t, s, owner, 0)
	customer, other := bookingCustomer(t, s), bookingCustomer(t, s)
	_, foreign := fixture(t)
	input := bookingInput(t, w, "09:30")
	quote, e := s.QuoteForCustomer(ctx, w.Username, input, customer)
	if e != nil {
		t.Fatal(e)
	}
	ck := checkoutInput(t, w.Username, input, quote)
	if _, e = s.CreateBooking(ctx, customer, identity.NewID("key"), ck); !errors.Is(e, ErrApprovalRequired) {
		t.Fatalf("instant endpoint must require permission: %v", e)
	}
	if _, e = s.CreateBookingRequest(ctx, customer, identity.NewID("key"), BookingRequestInput{CheckoutInput: CheckoutInput{ExpectedBusinessID: "unknown", Username: ck.Username, Quote: ck.Quote, QuoteToken: ck.QuoteToken}}); !errors.Is(e, ErrMissing) {
		t.Fatalf("wrong host admitted: %v", e)
	}
	note := "یادداشت خصوصی مشتری"
	createKey := identity.NewID("key")
	reqPayload := BookingRequestInput{CheckoutInput: ck, Note: note}
	rr, e := s.CreateBookingRequest(ctx, customer, createKey, reqPayload)
	created := decode[BookingRequestCommand](t, rr, e)
	again, e := s.CreateBookingRequest(ctx, customer, createKey, reqPayload)
	if e != nil || decode[BookingRequestCommand](t, again, e) != created {
		t.Fatalf("idempotent create: %+v %v", again, e)
	}
	if _, e = s.CreateBookingRequest(ctx, customer, createKey, BookingRequestInput{CheckoutInput: ck, Note: "different"}); !errors.Is(e, postgres.ErrKeyReused) {
		t.Fatal(e)
	}
	if _, e = s.GetBookingRequest(ctx, "customer", other, "", created.ID); !errors.Is(e, ErrMissing) {
		t.Fatal(e)
	}
	if _, e = s.GetBookingRequest(ctx, "provider", foreign, "", created.ID); !errors.Is(e, ErrMissing) {
		t.Fatal(e)
	}
	if _, e = s.GetBookingRequest(ctx, "customer", customer, "foreign", created.ID); !errors.Is(e, ErrMissing) {
		t.Fatal(e)
	}
	if _, e = s.RespondBookingRequest(ctx, "provider", foreign, "", created.ID, identity.NewID("key"), BookingRequestAction{Action: "offer", Version: 1}); !errors.Is(e, ErrMissing) {
		t.Fatal(e)
	}
	if _, e = s.RespondBookingRequest(ctx, "customer", customer, "", created.ID, identity.NewID("key"), BookingRequestAction{Action: "offer", Version: 1}); !errors.Is(e, ErrInvalid) {
		t.Fatal(e)
	}
	public := func(start string) bool {
		slot, e := s.Availability(ctx, w.Username, input.Date, input.ServiceIDs)
		if e != nil {
			t.Fatal(e)
		}
		for _, v := range slot.Slots {
			if v.Start == start {
				return true
			}
		}
		return false
	}
	r := requireRequest(t, s, "provider", owner, created.ID, "requested")
	if r.Note != note || r.BookingID != "" || len(r.Timeline) != 1 || r.Timeline[0].Actor != "customer" || !public("09:30") {
		t.Fatalf("request took capacity or missed its owned state: %+v", r)
	}
	page, e := s.ListBookingRequests(ctx, "provider", owner, "")
	if e != nil || len(page.Items) != 1 || page.Items[0].Note != "" {
		t.Fatal(page, e)
	}
	var storedPlain bool
	if e = s.DB.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM command_results WHERE logical_key=$1 AND response::text LIKE '%'||$2||'%')`, createKey, note).Scan(&storedPlain); e != nil || storedPlain {
		t.Fatal("note in retained command response", e)
	}
	a := respondApproval(t, s, "provider", owner, created.ID, "offer", r.Version, 0)
	if !public("09:30") {
		t.Fatal("business proposal consumed capacity")
	}
	update := BookingRequestAction{Action: "offer", Version: a.Version, Date: input.Date, Start: "10:30", Total: "3000000"}
	rr, e = s.RespondBookingRequest(ctx, "provider", owner, "", created.ID, identity.NewID("key"), update)
	decode[BookingRequestCommand](t, rr, e)
	p := requireRequest(t, s, "customer", customer, created.ID, "offered")
	if p.Revision != 2 || p.Proposal.Start != "10:30" || p.Proposal.Total != "3000000" || p.Proposal.Remaining != "3000000" || len(p.Proposal.Services) != 2 || !public("10:30") {
		t.Fatalf("alternative was lost: %+v %+v", p, p.Proposal)
	}
	_, e = s.RespondBookingRequest(ctx, "customer", customer, "", created.ID, identity.NewID("key"), BookingRequestAction{Action: "accept", Version: p.Version, Revision: 1})
	var stale RequestRevisionError
	if !errors.As(e, &stale) || stale.Revision != 2 || stale.Version != p.Version {
		t.Fatalf("stale revision accepted: %v", e)
	}
	accepts := BookingRequestAction{Action: "accept", Version: p.Version, Revision: p.Revision}
	key := identity.NewID("key")
	rr, e = s.RespondBookingRequest(ctx, "customer", customer, "", created.ID, key, accepts)
	accepted := decode[BookingRequestCommand](t, rr, e)
	replay, e := s.RespondBookingRequest(ctx, "customer", customer, "", created.ID, key, accepts)
	if e != nil || decode[BookingRequestCommand](t, replay, e) != accepted || accepted.BookingID == "" || public("10:30") {
		t.Fatal("acceptance replay/capacity", accepted, replay, e)
	}
	final := requireRequest(t, s, "customer", customer, created.ID, "confirmed")
	book, e := s.CustomerBooking(ctx, customer, final.BookingID)
	if e != nil || book.Status != "confirmed" || book.Quote.Total != "3000000" || book.Quote.DueNow != "0" || len(final.Timeline) != 5 {
		t.Fatal(book, final.Timeline, e)
	}
	var proposals, notes int
	if e = s.DB.QueryRow(ctx, `SELECT (SELECT count(*) FROM booking_request_proposals WHERE request_id=$1),(SELECT count(*) FROM customer_notifications WHERE event_key LIKE $1||':%')`, created.ID).Scan(&proposals, &notes); e != nil || proposals != 2 || notes != 2 {
		t.Fatal(proposals, notes, e)
	}
	// N05-04: an actual accepted booking emits one committed appointment
	// confirmation per affected inbox, not a second request-confirmed hint.
	var providerConfirmation, customerConfirmation, providerRequestNotes int
	if e = s.DB.QueryRow(ctx, `SELECT
 (SELECT count(*) FROM provider_notifications WHERE provider_id=$1 AND kind='appointment.confirmed' AND split_part(event_key,':',1)=$3),
 (SELECT count(*) FROM customer_notifications WHERE customer_id=$2 AND kind='appointment.confirmed' AND split_part(event_key,':',1)=$3),
 (SELECT count(*) FROM provider_notifications WHERE provider_id=$1 AND split_part(event_key,':',1)=$4)`, owner, customer, final.BookingID, created.ID).Scan(&providerConfirmation, &customerConfirmation, &providerRequestNotes); e != nil || providerConfirmation != 1 || customerConfirmation != 1 || providerRequestNotes != 1 {
		t.Fatal("negotiated acceptance duplicate or missing", providerConfirmation, customerConfirmation, providerRequestNotes, e)
	}
}

func TestBookingApprovalConcurrentAcceptAndManualCalendar(t *testing.T) {
	s, owner := fixture(t)
	w := approvalWorkspace(t, s, owner, 0)
	a, b := bookingCustomer(t, s), bookingCustomer(t, s)
	first := submitApproval(t, s, a, w, "09:30", "")
	second := submitApproval(t, s, b, w, "09:30", "")
	x := respondApproval(t, s, "provider", owner, first.ID, "offer", first.Version, 0)
	y := respondApproval(t, s, "provider", owner, second.ID, "offer", second.Version, 0)
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	ctx := t.Context()
	for _, v := range []struct {
		id                string
		customer, version int64
	}{{first.ID, a, x.Version}, {second.ID, b, y.Version}} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, e := s.RespondBookingRequest(ctx, "customer", v.customer, "", v.id, identity.NewID("key"), BookingRequestAction{Action: "accept", Version: v.version, Revision: 1})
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
	manual := submitApproval(t, s, b, w, "13:00", "")
	offered := respondApproval(t, s, "provider", owner, manual.ID, "offer", manual.Version, 0)
	d := bookingInput(t, w, "13:00").Date
	patron := client(t, s, owner)
	_, e := s.Book(ctx, owner, identity.NewID("key"), Book{ServiceID: w.Document.Services[0].ID, Date: d, Start: "13:00", ClientID: patron.ID})
	if e != nil {
		t.Fatal(e)
	}
	_, e = s.RespondBookingRequest(ctx, "customer", b, "", manual.ID, identity.NewID("key"), BookingRequestAction{Action: "accept", Version: offered.Version, Revision: 1})
	if !errors.Is(e, ErrConflict) {
		t.Fatalf("manual collision not fenced: %v", e)
	}
	requireRequest(t, s, "customer", b, manual.ID, "offered")
}

func TestBookingApprovalExpiryDenialAndFailedPaymentReoffer(t *testing.T) {
	s, owner := fixture(t)
	s.MockPayments = true
	w := approvalWorkspace(t, s, owner, 20)
	customer := bookingCustomer(t, s)
	ctx := t.Context()
	declined := submitApproval(t, s, customer, w, "09:00", "")
	respondApproval(t, s, "provider", owner, declined.ID, "decline", declined.Version, 0)
	requireRequest(t, s, "customer", customer, declined.ID, "declined")
	rejected := submitApproval(t, s, customer, w, "09:15", "")
	offered := respondApproval(t, s, "provider", owner, rejected.ID, "offer", rejected.Version, 0)
	respondApproval(t, s, "customer", customer, rejected.ID, "decline", offered.Version, 1)
	requireRequest(t, s, "customer", customer, rejected.ID, "declined")
	cancelled := submitApproval(t, s, customer, w, "10:15", "")
	respondApproval(t, s, "customer", customer, cancelled.ID, "cancel", cancelled.Version, 0)
	requireRequest(t, s, "customer", customer, cancelled.ID, "cancelled")
	expiry := submitApproval(t, s, customer, w, "10:00", "")
	newer := respondApproval(t, s, "provider", owner, expiry.ID, "offer", expiry.Version, 0)
	if _, e := s.DB.Exec(ctx, `UPDATE booking_requests SET expires_at=clock_timestamp()-interval '1 second' WHERE id=$1`, expiry.ID); e != nil {
		t.Fatal(e)
	}
	runExpiry := func(version int64) {
		t.Helper()
		payload, _ := json.Marshal(BookingRequestCommand{ID: expiry.ID, Version: version})
		if e := s.ExpireBookingRequestJob(ctx, &postgres.Job{Payload: payload}); e != nil {
			t.Fatal(e)
		}
	}
	runExpiry(expiry.Version)
	var state string
	if e := s.DB.QueryRow(ctx, `SELECT state FROM booking_requests WHERE id=$1`, expiry.ID).Scan(&state); e != nil || state != "offered" {
		t.Fatal(state, e)
	}
	runExpiry(newer.Version)
	runExpiry(newer.Version)
	exp := requireRequest(t, s, "provider", owner, expiry.ID, "expired")
	if len(exp.Timeline) != 3 || exp.Timeline[2].Actor != "platform" {
		t.Fatal(exp.Timeline)
	}
	// The real expiry job reaches the current business owner once, without
	// new remote provider work or changing the existing customer expiry.
	var providerNotice, customerNotice, providerQueue, customerQueue int
	key := fmt.Sprintf("%s:%d", expiry.ID, newer.Version+1)
	if e := s.DB.QueryRow(ctx, `SELECT
 (SELECT count(*) FROM provider_notifications WHERE provider_id=$1 AND event_key=$3 AND kind='booking_request.expired' AND href=$4),
 (SELECT count(*) FROM customer_notifications WHERE customer_id=$2 AND event_key=$3 AND kind='booking_request.expired'),
 (SELECT count(*) FROM provider_notifications n JOIN jobs j ON j.dedupe_key='notification:push:provider:'||n.id WHERE n.event_key=$3),
 (SELECT count(*) FROM customer_notifications n JOIN jobs j ON j.dedupe_key='notification:push:customer:'||n.id WHERE n.event_key=$3)`, owner, customer, key, "/provider/calendar/?request="+expiry.ID).Scan(&providerNotice, &customerNotice, &providerQueue, &customerQueue); e != nil || providerNotice != 1 || customerNotice != 1 || providerQueue != 0 || customerQueue != 1 {
		t.Fatal("ordinary expiry notice/queue scope", providerNotice, customerNotice, providerQueue, customerQueue, e)
	}
	paid := submitApproval(t, s, customer, w, "14:00", "")
	offered = respondApproval(t, s, "provider", owner, paid.ID, "offer", paid.Version, 0)
	held := respondApproval(t, s, "customer", customer, paid.ID, "accept", offered.Version, 1)
	requireRequest(t, s, "customer", customer, paid.ID, "payment_pending")
	first, e := s.CustomerBooking(ctx, customer, held.BookingID)
	if e != nil || first.Status != "held" || first.Quote.DueNow != "500000" || first.HoldExpiresAt == nil || first.HoldExpiresAt.Sub(time.Now()) > 5*time.Minute {
		t.Fatal(first, e)
	}
	if _, e = s.ConfirmBooking(ctx, customer, identity.NewID("key"), held.BookingID, "failure"); e != nil {
		t.Fatal(e)
	}
	retryable := requireRequest(t, s, "customer", customer, paid.ID, "payment_failed_retryable")
	replacement := respondApproval(t, s, "provider", owner, paid.ID, "offer", retryable.Version, 1)
	replaced := requireRequest(t, s, "customer", customer, paid.ID, "offered")
	if replaced.BookingID != "" || replaced.Revision != 2 {
		t.Fatal(replaced)
	}
	next := respondApproval(t, s, "customer", customer, paid.ID, "accept", replacement.Version, 2)
	if next.BookingID == "" || next.BookingID == held.BookingID {
		t.Fatal(next)
	}
	if _, e = s.ConfirmBooking(ctx, customer, identity.NewID("key"), held.BookingID, "success"); !errors.Is(e, ErrExpired) {
		t.Fatalf("prior hold revived: %v", e)
	}
	if _, e = s.ConfirmBooking(ctx, customer, identity.NewID("key"), next.BookingID, "success"); e != nil {
		t.Fatal(e)
	}
	final := requireRequest(t, s, "customer", customer, paid.ID, "confirmed")
	if final.BookingID != next.BookingID {
		t.Fatal(final)
	}
	var confirmed int
	prefix := fmt.Sprintf("booking-request:%s:", paid.ID)
	if e = s.DB.QueryRow(ctx, `SELECT count(*) FROM appointments WHERE quote_key LIKE $1||'%' AND status='confirmed'`, prefix).Scan(&confirmed); e != nil || confirmed != 1 {
		t.Fatal(confirmed, e)
	}
}

func TestBookingApprovalLiveScheduleAndCurrentServiceSettings(t *testing.T) {
	s, owner := fixture(t)
	w := approvalWorkspace(t, s, owner, 0)
	customer := bookingCustomer(t, s)
	ctx := context.Background()
	r := submitApproval(t, s, customer, w, "13:00", "")
	offer := respondApproval(t, s, "provider", owner, r.ID, "offer", r.Version, 0)
	w.Document.Services[0].Duration += 5
	if _, e := s.Save(ctx, owner, identity.NewID("key"), w.Version, Save{Document: w.Document, Published: true}); e != nil {
		t.Fatal(e)
	}
	_, e := s.RespondBookingRequest(ctx, "customer", customer, "", r.ID, identity.NewID("key"), BookingRequestAction{Action: "accept", Version: offer.Version, Revision: 1})
	if !errors.Is(e, ErrQuote) {
		t.Fatalf("changed service terms accepted: %v", e)
	}
	requireRequest(t, s, "customer", customer, r.ID, "offered")
}
