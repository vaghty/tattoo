package shop

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/offers"
)

func completedVisits(t *testing.T, s Store, w Workspace, client string, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		at := time.Now().In(Tehran).AddDate(0, 0, -i-2)
		services, _ := json.Marshal(w.Document.Services)
		_, e := s.DB.Exec(context.Background(), `INSERT INTO appointments(id,business_id,client_id,service_id,service_name,price_rial,starts_at,ends_at,services,status,completed_at,collected_rial) VALUES($1,$2,$3,$4,'خدمت',2500000,$5,$6,$7,'completed',$6,2500000)`, identity.NewID("apt"), w.ID, client, w.Document.Services[0].ID, at, at.Add(30*time.Minute), services)
		if e != nil {
			t.Fatal(e)
		}
	}
}
func TestOfferEveryThirdVisitReservationAndRepeatablePersonal(t *testing.T) {
	s, actor := fixture(t)
	ctx := context.Background()
	w := saveWorkspace(t, s, actor, true)
	customer := bookingCustomer(t, s)
	client := offerClient(t, s, w.ID, customer)
	completedVisits(t, s, w, client, 2)
	saveOffer(t, s, actor, offerPreset(t, "every_nth"))
	in := bookingInput(t, w, "10:00")
	q, e := s.QuoteForCustomer(ctx, w.Username, in, customer)
	if e != nil || q.Discount != "375000" {
		t.Fatal(q, e)
	}
	r, e := s.CreateBooking(ctx, customer, identity.NewID("key"), checkoutInput(t, w.Username, in, q))
	b := decode[CustomerBooking](t, r, e)
	in.Start = "11:00"
	q, e = s.QuoteForCustomer(ctx, w.Username, in, customer)
	if e != nil || q.AppliedOffer != nil {
		t.Fatal("third-visit reward reserved twice", q, e)
	}
	r, e = s.ConfirmBooking(ctx, customer, identity.NewID("key"), b.ID, "failure")
	_ = decode[CustomerBooking](t, r, e)
	q, e = s.QuoteForCustomer(ctx, w.Username, in, customer)
	if e != nil || q.AppliedOffer == nil {
		t.Fatal("failed checkout lost third visit", q, e)
	}
	// A private assignment can explicitly allow several visits.
	d := offerPreset(t, "personal")
	d.PerCustomerLimit = 3
	d.Discount.Value = "30"
	o := saveOffer(t, s, actor, d, client)
	for _, start := range []string{"10:00", "11:00", "13:00"} {
		in.Start = start
		q, e = s.QuoteForCustomer(ctx, w.Username, in, customer)
		if e != nil || q.AppliedOffer == nil || q.AppliedOffer.OfferID != o.ID {
			t.Fatal(q, e)
		}
		r, e = s.CreateBooking(ctx, customer, identity.NewID("key"), checkoutInput(t, w.Username, in, q))
		book := decode[CustomerBooking](t, r, e)
		r, e = s.ConfirmBooking(ctx, customer, identity.NewID("key"), book.ID, "success")
		_ = decode[CustomerBooking](t, r, e)
	}
	in.Start = "14:00"
	q, e = s.QuoteForCustomer(ctx, w.Username, in, customer)
	if e != nil || q.AppliedOffer != nil && q.AppliedOffer.OfferID == o.ID {
		t.Fatal("repeatable personal limit ignored", q, e)
	}
}
func TestOfferBirthdayConsentPrivacyAndContactChanges(t *testing.T) {
	s, actor := fixture(t)
	ctx := context.Background()
	w := saveWorkspace(t, s, actor, true)
	customer := bookingCustomer(t, s)
	client := offerClient(t, s, w.ID, customer)
	os := offers.Store{DB: s.DB, Identity: s.Identity}
	saveOffer(t, s, actor, offerPreset(t, "birthday"))
	in := bookingInput(t, w, "10:00")
	q, e := s.QuoteForCustomer(ctx, w.Username, in, customer)
	if e != nil || q.AppliedOffer != nil {
		t.Fatal("missing birthday qualified", q, e)
	}
	birthday := time.Now().In(Tehran).AddDate(-25, 0, 0).Format("2006-01-02")
	if _, e = os.SavePreferences(ctx, customer, identity.NewID("key"), offers.Preferences{Birthday: birthday, Notifications: false}); e != nil {
		t.Fatal(e)
	}
	q, e = s.QuoteForCustomer(ctx, w.Username, in, customer)
	if e != nil || q.Discount != "750000" {
		t.Fatal(q, e)
	}
	area, e := os.Customer(ctx, customer, w.Username, "")
	if e != nil || len(area.Items) == 0 || len(area.Notifications) != 0 {
		t.Fatal(area, e)
	}
	d := offerPreset(t, "personal")
	personal := saveOffer(t, s, actor, d, client)
	other := bookingCustomer(t, s)
	p, e := s.Identity.Profile(ctx, identity.Session{Realm: "customer", Principal: other})
	if e != nil {
		t.Fatal(e)
	}
	var c Client
	if e = s.DB.QueryRow(ctx, `SELECT id,name,version FROM shop_clients WHERE business_id=$1 AND id=$2`, w.ID, client).Scan(&c.ID, &c.Name, &c.Version); e != nil {
		t.Fatal(e)
	}
	c.Phone = p.Phone
	if _, e = s.SaveClient(ctx, actor, identity.NewID("key"), c); e != nil {
		t.Fatal(e)
	}
	in.OfferID = personal.ID
	if _, e = s.QuoteForCustomer(ctx, w.Username, in, other); !errors.Is(e, offers.ErrChanged) {
		t.Fatal("editing CRM phone transferred private entitlement", e)
	}
	if _, e = os.SavePreferences(ctx, customer, identity.NewID("key"), offers.Preferences{Birthday: "2000-02-30"}); !errors.Is(e, offers.ErrInvalid) {
		t.Fatal("invalid birthday", e)
	}
}
func TestOfferPaidCallbackAfterCampaignPauseCreditsWalletAndReleases(t *testing.T) {
	s, actor := fixture(t)
	s.RealPayments = true
	ctx := context.Background()
	doc := document()
	doc.Services[0].Deposit = 20
	r, e := s.Save(ctx, actor, identity.NewID("key"), 1, Save{doc, true})
	w := decode[Workspace](t, r, e)
	customer := bookingCustomer(t, s)
	o := saveOffer(t, s, actor, offerPreset(t, "first_visit"))
	in := bookingInput(t, w, "10:00")
	q, e := s.QuoteForCustomer(ctx, w.Username, in, customer)
	if e != nil || q.DueNow != "250000" {
		t.Fatal(q, e)
	}
	r, e = s.CreateBooking(ctx, customer, identity.NewID("key"), checkoutInput(t, w.Username, in, q))
	b := decode[CustomerBooking](t, r, e)
	sim := money.Simulator{DB: s.DB}
	finance := &money.Store{DB: s.DB, Gateway: sim, Key: bytes.Repeat([]byte{5}, 32), PaymentsEnabled: true, RefundsEnabled: true, Origin: "https://example.test"}
	r, e = finance.Fund(ctx, customer, identity.NewID("key"), b.ID, money.FundInput{Wallet: "0", Topup: q.DueNow})
	funding := decode[money.Funding](t, r, e)
	if e = finance.Process(ctx, "payment", funding.PaymentID); e != nil {
		t.Fatal(e)
	}
	if _, e = (offers.Store{DB: s.DB, Identity: s.Identity}).Action(ctx, actor, identity.NewID("key"), o.ID, "pause", o.Version); e != nil {
		t.Fatal(e)
	}
	if e = sim.Control(ctx, funding.PaymentID, "settled"); e != nil {
		t.Fatal(e)
	}
	for range 2 {
		if e = finance.Process(ctx, "payment", funding.PaymentID); e != nil {
			t.Fatal(e)
		}
	}
	receipt, e := s.CustomerBooking(ctx, customer, b.ID)
	if e != nil || receipt.Status != "cancelled" || receipt.Quote.Total != "1250000" {
		t.Fatal(receipt, e)
	}
	wallet, e := finance.Wallet(ctx, "customer", customer)
	if e != nil || wallet.Available != "250000" || wallet.Held != "0" {
		t.Fatal("capture lost or spent on invalid promotion", wallet, e)
	}
	var state string
	if e = s.DB.QueryRow(ctx, `SELECT state FROM offer_redemptions WHERE booking_id=$1`, b.ID).Scan(&state); e != nil || state != "released" {
		t.Fatal(state, e)
	}
}
