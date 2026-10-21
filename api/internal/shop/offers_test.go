package shop

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/offers"
)

func offerPreset(t *testing.T, id string) offers.Definition {
	t.Helper()
	for _, tpl := range offers.Templates() {
		if tpl.ID == id {
			d := tpl.Definition
			d.Status = "active"
			return d
		}
	}
	t.Fatal("unknown template")
	return offers.Definition{}
}
func saveOffer(t *testing.T, s Store, actor int64, d offers.Definition, clients ...string) offers.Offer {
	t.Helper()
	r, e := (offers.Store{DB: s.DB, Identity: s.Identity}).Save(context.Background(), actor, identity.NewID("key"), "", 0, offers.Mutation{Definition: d, ClientIDs: clients})
	return decode[offers.Offer](t, r, e)
}
func offerClient(t *testing.T, s Store, biz string, customer int64) string {
	t.Helper()
	id, e := (offers.Store{DB: s.DB, Identity: s.Identity}).EnsureCustomerClient(context.Background(), s.DB, biz, customer)
	if e != nil {
		t.Fatal(e)
	}
	return id
}
func TestOfferPersonalPrivacyPartialPricingAndLifecycle(t *testing.T) {
	s, provider := fixture(t)
	s.MockPayments = true
	ctx := context.Background()
	doc := document()
	doc.Services[0].Deposit = 20
	doc.Services = append(doc.Services, Service{Name: "ریش", Price: "1500000", Duration: 20, Deposit: 10})
	r, e := s.Save(ctx, provider, identity.NewID("key"), 1, Save{doc, true})
	w := decode[Workspace](t, r, e)
	customer, other := bookingCustomer(t, s), bookingCustomer(t, s)
	client := offerClient(t, s, w.ID, customer)
	d := offerPreset(t, "personal")
	d.ServiceIDs = []string{w.Document.Services[0].ID}
	expiry := time.Now().Add(7 * 24 * time.Hour)
	d.Schedule.ExpiresAt = &expiry
	o := saveOffer(t, s, provider, d, client)
	in := bookingInput(t, w, "10:00")
	q, e := s.QuoteForCustomer(ctx, w.Username, in, customer)
	if e != nil || q.Total != "3250000" || q.Discount != "750000" || q.Deposit != "500000" || q.AppliedOffer == nil || q.AppliedOffer.OfferID != o.ID {
		t.Fatal(q, e)
	}
	oq, e := s.QuoteForCustomer(ctx, w.Username, in, other)
	if e != nil || oq.AppliedOffer != nil {
		t.Fatal("private offer leaked", oq, e)
	}
	in.OfferID = o.ID
	if _, e = s.QuoteForCustomer(ctx, w.Username, in, other); !errors.Is(e, offers.ErrChanged) {
		t.Fatal("forged offer selection", e)
	}
	in.OfferID = ""
	public, e := (offers.Store{DB: s.DB, Identity: s.Identity}).Public(ctx, w.Username)
	if e != nil || len(public.Items) != 0 {
		t.Fatal("private offer public", public, e)
	}
	if _, e = s.CreateBooking(ctx, other, identity.NewID("key"), checkoutInput(t, w.Username, in, q)); !errors.Is(e, ErrQuote) {
		t.Fatal("foreign signed quote accepted", e)
	}
	r, e = s.CreateBooking(ctx, customer, identity.NewID("key"), checkoutInput(t, w.Username, in, q))
	b := decode[CustomerBooking](t, r, e)
	r, e = s.ConfirmBooking(ctx, customer, identity.NewID("key"), b.ID, "failure")
	_ = decode[CustomerBooking](t, r, e)
	q, e = s.QuoteForCustomer(ctx, w.Username, in, customer)
	if e != nil || q.AppliedOffer == nil {
		t.Fatal("payment failure consumed offer", q, e)
	}
	r, e = s.CreateBooking(ctx, customer, identity.NewID("key"), checkoutInput(t, w.Username, in, q))
	b = decode[CustomerBooking](t, r, e)
	r, e = s.ConfirmBooking(ctx, customer, identity.NewID("key"), b.ID, "success")
	b = decode[CustomerBooking](t, r, e)
	updated := d
	updated.Discount.Value = "80"
	r, e = (offers.Store{DB: s.DB, Identity: s.Identity}).Save(ctx, provider, identity.NewID("key"), o.ID, o.Version, offers.Mutation{Definition: updated})
	_ = decode[offers.Offer](t, r, e)
	read, e := s.CustomerBooking(ctx, customer, b.ID)
	if e != nil || read.Quote.Total != "3250000" || read.Quote.AppliedOffer.Definition.Discount.Value != "30" {
		t.Fatal("confirmed snapshot rewritten", read, e)
	}
	date := in.Date
	if _, e = s.Cancel(ctx, provider, identity.NewID("key"), b.ID, 2); e != nil {
		t.Fatal(e)
	}
	in.Start = "11:00"
	q, e = s.QuoteForCustomer(ctx, w.Username, in, customer)
	if e != nil || q.AppliedOffer == nil {
		t.Fatal("cancellation did not restore offer", e)
	}
	var states []string
	rows, e := s.DB.Query(ctx, `SELECT state FROM offer_redemptions WHERE offer_id=$1`, o.ID)
	if e != nil {
		t.Fatal(e)
	}
	for rows.Next() {
		var state string
		rows.Scan(&state)
		states = append(states, state)
	}
	rows.Close()
	if len(states) != 2 || states[0] != "released" || states[1] != "released" {
		t.Fatal(states, date)
	}
}
func TestOfferFirstVisitAndConcurrentLastRedemption(t *testing.T) {
	s, actor := fixture(t)
	ctx := context.Background()
	w := saveWorkspace(t, s, actor, true)
	os := offers.Store{DB: s.DB, Identity: s.Identity}
	d := offerPreset(t, "first_visit")
	d.GlobalLimit = 1
	o := saveOffer(t, s, actor, d)
	customers := []int64{bookingCustomer(t, s), bookingCustomer(t, s)}
	inputs := make([]QuoteInput, 2)
	quotes := make([]BookingQuote, 2)
	for i := range customers {
		inputs[i] = bookingInput(t, w, []string{"10:00", "11:00"}[i])
		var e error
		quotes[i], e = s.QuoteForCustomer(ctx, w.Username, inputs[i], customers[i])
		if e != nil || quotes[i].Discount != "1250000" {
			t.Fatal(quotes[i], e)
		}
	}
	var wg sync.WaitGroup
	wins := 0
	var mu sync.Mutex
	for i := range customers {
		input := checkoutInput(t, w.Username, inputs[i], quotes[i])
		wg.Go(func() {
			_, e := s.CreateBooking(ctx, customers[i], identity.NewID("key"), input)
			mu.Lock()
			defer mu.Unlock()
			if e == nil {
				wins++
			} else if !errors.Is(e, ErrQuote) && !errors.Is(e, offers.ErrChanged) {
				t.Error(e)
			}
		})
	}
	wg.Wait()
	if wins != 1 {
		t.Fatal("global limit exceeded", wins)
	}
	visible, e := os.Public(ctx, w.Username)
	if e != nil || len(visible.Items) != 0 {
		t.Fatal("exhausted badge visible", visible, e)
	}
	performance, e := os.Get(ctx, actor, o.ID)
	if e != nil || performance.Performance.Reservations != 1 || performance.Performance.Completed != 0 {
		t.Fatal(performance, e)
	}
	_, foreign := fixture(t)
	if _, e = os.Get(ctx, foreign, o.ID); !errors.Is(e, offers.ErrMissing) {
		t.Fatal("cross tenant offer read", e)
	}
}
func TestOfferPauseExpirationAndArchivedServiceAtConfirmation(t *testing.T) {
	for _, kind := range []string{"pause", "expiry", "archive_service"} {
		t.Run(kind, func(t *testing.T) {
			s, actor := fixture(t)
			ctx := context.Background()
			w := saveWorkspace(t, s, actor, true)
			customer := bookingCustomer(t, s)
			os := offers.Store{DB: s.DB, Identity: s.Identity}
			o := saveOffer(t, s, actor, offerPreset(t, "first_visit"))
			in := bookingInput(t, w, "10:00")
			q, e := s.QuoteForCustomer(ctx, w.Username, in, customer)
			if e != nil {
				t.Fatal(e)
			}
			r, e := s.CreateBooking(ctx, customer, identity.NewID("key"), checkoutInput(t, w.Username, in, q))
			b := decode[CustomerBooking](t, r, e)
			switch kind {
			case "pause":
				_, e = os.Action(ctx, actor, identity.NewID("key"), o.ID, "pause", o.Version)
			case "expiry":
				d := o.Definition
				expired := time.Now().Add(-time.Second)
				d.Schedule.ExpiresAt = &expired
				_, e = os.Save(ctx, actor, identity.NewID("key"), o.ID, o.Version, offers.Mutation{Definition: d})
			case "archive_service":
				w.Document.Services[0].Archived = true
				_, e = s.Save(ctx, actor, identity.NewID("key"), w.Version, Save{w.Document, true})
			}
			if kind == "archive_service" && errors.Is(e, ErrIncomplete) {
				_, e = s.DB.Exec(ctx, `UPDATE businesses SET document=jsonb_set(document,'{services,0,archived}','true') WHERE id=$1`, w.ID)
			}
			if e != nil {
				t.Fatal(e)
			}
			if _, e = s.ConfirmBooking(ctx, customer, identity.NewID("key"), b.ID, "success"); !errors.Is(e, offers.ErrChanged) {
				t.Fatal("invalid offer confirmed", e)
			}
			if kind != "archive_service" {
				if _, err := s.DB.Exec(ctx, `UPDATE appointments SET status='confirmed',hold_expires_at=NULL WHERE id=$1`, b.ID); !offers.IsChanged(err) {
					t.Fatal("database allowed stale worker confirmation", err)
				}
			}
		})
	}
}
func TestOfferMonthlyRewardCompletionAndYearBoundary(t *testing.T) {
	s, actor := fixture(t)
	ctx := context.Background()
	w := saveWorkspace(t, s, actor, true)
	client := client(t, s, actor)
	d := offerPreset(t, "monthly")
	o := saveOffer(t, s, actor, d)
	// Completions spanning Gregorian New Year belong to one Jalali month.
	reference := time.Date(2027, 1, 2, 10, 0, 0, 0, Tehran)
	for i, at := range []time.Time{time.Date(2026, 12, 31, 9, 0, 0, 0, Tehran), time.Date(2027, 1, 1, 9, 0, 0, 0, Tehran), time.Date(2027, 1, 2, 9, 0, 0, 0, Tehran)} {
		services, _ := json.Marshal(w.Document.Services)
		_, e := s.DB.Exec(ctx, `INSERT INTO appointments(id,business_id,client_id,service_id,service_name,price_rial,starts_at,ends_at,services,status,completed_at,collected_rial) VALUES($1,$2,$3,$4,'خدمت',2500000,$5,$6,$7,'completed',$6,2500000)`, identity.NewID("apt"), w.ID, client.ID, w.Document.Services[0].ID, at, at.Add(30*time.Minute), services)
		if e != nil {
			t.Fatal(e)
		}
		os := offers.Store{DB: s.DB, Identity: s.Identity}
		pricing, f, e := os.Evaluate(ctx, s.DB, offers.Selection{BusinessID: w.ID, Now: reference, Start: reference.Add(24 * time.Hour), End: reference.Add(24*time.Hour + 30*time.Minute), Lines: []offers.Line{{ID: w.Document.Services[0].ID, Price: 2500000}}}, client.ID, 0, "")
		if e != nil || f.MonthCompleted != i+1 {
			t.Fatal(f, e)
		}
		if i < 2 && pricing.Applied != nil {
			t.Fatal("unearned reward available")
		}
		if i == 2 && (pricing.Applied == nil || pricing.Discount != "625000") {
			t.Fatal(pricing, e)
		}
	}
	var assignments int
	if e := s.DB.QueryRow(ctx, `SELECT count(*) FROM offer_assignments WHERE offer_id=$1`, o.ID).Scan(&assignments); e != nil || assignments != 1 {
		t.Fatal("duplicate reward", assignments, e)
	}
}
