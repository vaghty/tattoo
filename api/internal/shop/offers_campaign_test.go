package shop

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/offers"
	"vaghty.com/barbers/internal/postgres"
)

func TestOfferScheduledNotificationsAreBoundedAndIdempotent(t *testing.T) {
	s, actor := fixture(t)
	ctx := context.Background()
	w := saveWorkspace(t, s, actor, true)
	customer, optedOut := bookingCustomer(t, s), bookingCustomer(t, s)
	client := offerClient(t, s, w.ID, customer)
	otherClient := offerClient(t, s, w.ID, optedOut)
	os := offers.Store{DB: s.DB, Identity: s.Identity}
	expires := time.Now().Add(12 * time.Hour)
	for range 5 {
		d := offerPreset(t, "personal")
		d.Schedule.ExpiresAt = &expires
		saveOffer(t, s, actor, d, client, otherClient)
	}
	if _, e := os.SavePreferences(ctx, customer, identity.NewID("key"), offers.Preferences{Notifications: true}); e != nil {
		t.Fatal(e)
	}
	payload, _ := json.Marshal(map[string]string{"business_id": w.ID})
	for range 2 {
		if e := os.Tick(ctx, &postgres.Job{Payload: payload}); e != nil {
			t.Fatal(e)
		}
		var delivered, unwanted int
		if e := s.DB.QueryRow(ctx, `SELECT count(*) FILTER(WHERE client_id=$2),count(*) FILTER(WHERE client_id=$3) FROM offer_notifications WHERE business_id=$1`, w.ID, client, otherClient).Scan(&delivered, &unwanted); e != nil || delivered != 3 || unwanted != 0 {
			t.Fatalf("notification cap/consent/retry: delivered=%d opted-out=%d err=%v", delivered, unwanted, e)
		}
	}
	area, e := os.Customer(ctx, customer, w.Username, "")
	if e != nil || len(area.Notifications) != 3 {
		t.Fatal(area, e)
	}
	// A CRM phone edit must not turn a private reminder into a message to the
	// replacement contact, even if that customer independently opts in.
	replacement := bookingCustomer(t, s)
	if _, e = os.SavePreferences(ctx, replacement, identity.NewID("key"), offers.Preferences{Notifications: true}); e != nil {
		t.Fatal(e)
	}
	profile, e := s.Identity.Profile(ctx, identity.Session{Realm: "customer", Principal: replacement})
	if e != nil {
		t.Fatal(e)
	}
	var contact Client
	if e = s.DB.QueryRow(ctx, `SELECT id,name,version FROM shop_clients WHERE business_id=$1 AND id=$2`, w.ID, otherClient).Scan(&contact.ID, &contact.Name, &contact.Version); e != nil {
		t.Fatal(e)
	}
	contact.Phone = profile.Phone
	if _, e = s.SaveClient(ctx, actor, identity.NewID("key"), contact); e != nil {
		t.Fatal(e)
	}
	if e = os.Tick(ctx, &postgres.Job{Payload: payload}); e != nil {
		t.Fatal(e)
	}
	var transferred int
	if e = s.DB.QueryRow(ctx, `SELECT count(*) FROM offer_notifications WHERE business_id=$1 AND client_id=$2`, w.ID, otherClient).Scan(&transferred); e != nil || transferred != 0 {
		t.Fatal("private reminder followed an edited contact", transferred, e)
	}
}

func TestOfferSegmentsAndCalendarAvailabilityUseActualBusinessData(t *testing.T) {
	s, actor := fixture(t)
	ctx := context.Background()
	w := saveWorkspace(t, s, actor, true)
	customer, other := bookingCustomer(t, s), bookingCustomer(t, s)
	client := offerClient(t, s, w.ID, customer)
	os := offers.Store{DB: s.DB, Identity: s.Identity}
	foreignStore, foreignActor := fixture(t)
	foreign := saveWorkspace(t, foreignStore, foreignActor, true)
	foreignClient := offerClient(t, foreignStore, foreign.ID, other)
	if _, e := os.SaveSegment(ctx, actor, identity.NewID("key"), offers.Segment{Name: "مشتریان منتخب", ClientIDs: []string{foreignClient}}); !errors.Is(e, offers.ErrInvalid) {
		t.Fatal("cross-business segment accepted", e)
	}
	r, e := os.SaveSegment(ctx, actor, identity.NewID("key"), offers.Segment{Name: "مشتریان منتخب", ClientIDs: []string{client}})
	segment := decode[offers.Segment](t, r, e)
	d := offerPreset(t, "segment")
	d.SegmentIDs = []string{segment.ID}
	groupOffer := saveOffer(t, s, actor, d)
	in := bookingInput(t, w, "10:00")
	q, e := s.QuoteForCustomer(ctx, w.Username, in, customer)
	if e != nil || q.AppliedOffer == nil || q.AppliedOffer.OfferID != groupOffer.ID {
		t.Fatal("group customer not eligible", q, e)
	}
	q, e = s.QuoteForCustomer(ctx, w.Username, in, other)
	if e != nil || q.AppliedOffer != nil {
		t.Fatal("unrelated customer used saved group", q, e)
	}
	audience, e := os.Audience(ctx, actor, offers.AudienceQuery{Kind: "new"})
	if e != nil || audience.Total != 2 {
		t.Fatal("audience estimate disagrees with actual customer history", audience, e)
	}
	start, e := time.ParseInLocation("2006-01-02 15:04", in.Date+" "+in.Start, Tehran)
	if e != nil {
		t.Fatal(e)
	}
	end := start.Add(30 * time.Minute)
	d = offerPreset(t, "empty_slot")
	d.Schedule.AppointmentFrom, d.Schedule.AppointmentUntil = &start, &end
	slot := saveOffer(t, s, actor, d)
	checkSlot := func(want bool) {
		t.Helper()
		public, e := os.Public(ctx, w.Username)
		if e != nil {
			t.Fatal(e)
		}
		found := false
		for _, c := range public.Items {
			found = found || c.ID == slot.ID
		}
		if found != want {
			t.Fatalf("slot promotion visibility=%v, want=%v", found, want)
		}
	}
	checkSlot(true)
	in.OfferID = slot.ID
	q, e = s.QuoteForCustomer(ctx, w.Username, in, other)
	if e != nil || q.AppliedOffer == nil || q.AppliedOffer.OfferID != slot.ID {
		t.Fatal(q, e)
	}
	r, e = s.CreateBooking(ctx, other, identity.NewID("key"), checkoutInput(t, w.Username, in, q))
	b := decode[CustomerBooking](t, r, e)
	checkSlot(false)
	r, e = s.ConfirmBooking(ctx, other, identity.NewID("key"), b.ID, "failure")
	_ = decode[CustomerBooking](t, r, e)
	checkSlot(true)
	w.Document.Exceptions = append(w.Document.Exceptions, Exception{Date: in.Date, Intervals: []Interval{}})
	if _, e = s.Save(ctx, actor, identity.NewID("key"), w.Version, Save{Document: w.Document, Published: true}); e != nil {
		t.Fatal(e)
	}
	checkSlot(false)
}
