package shop

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"testing"
	"time"

	"vaghty.com/barbers/internal/identity"
)

func bookingCustomer(t *testing.T, s Store) int64 {
	t.Helper()
	ctx := context.Background()
	phone := fmt.Sprintf("+989%09d", time.Now().UnixNano()%1000000000)
	challenge, err := s.Identity.Request(ctx, "customer", phone, phone)
	if err != nil {
		t.Fatal(err)
	}
	session, err := s.Identity.Verify(ctx, "customer", challenge.ID, "123456")
	if err != nil {
		t.Fatal(err)
	}
	profile, err := s.Identity.Profile(ctx, session)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Identity.Update(ctx, session, "مشتری آزمون", profile.Version); err != nil {
		t.Fatal(err)
	}
	return session.Principal
}

func bookingInput(t *testing.T, w Workspace, start string) QuoteInput {
	t.Helper()
	ids := []string{}
	for _, service := range w.Document.Services {
		ids = append(ids, service.ID)
	}
	data, _ := json.Marshal(map[string]any{"service_ids": ids, "date": time.Now().In(Tehran).AddDate(0, 0, 1).Format("2006-01-02"), "start": start})
	var input QuoteInput
	if err := json.Unmarshal(data, &input); err != nil {
		t.Fatal(err)
	}
	return input
}

func checkoutInput(t *testing.T, username string, input QuoteInput, quote any) CheckoutInput {
	t.Helper()
	data, _ := json.Marshal(quote)
	var q map[string]any
	if err := json.Unmarshal(data, &q); err != nil {
		t.Fatal(err)
	}
	data, _ = json.Marshal(map[string]any{"username": username, "quote": input, "quote_token": q["token"]})
	var result CheckoutInput
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func TestCustomerQuoteAndAtomicBooking(t *testing.T) {
	s, provider := fixture(t)
	s.MockPayments = true
	customer := bookingCustomer(t, s)
	other := bookingCustomer(t, s)
	ctx := context.Background()
	doc := document()
	doc.Services[0].Deposit = 20
	doc.Services = append(doc.Services, Service{Name: "اصلاح", Price: "1500000", Duration: 20, Deposit: 10})
	result, err := s.Save(ctx, provider, identity.NewID("key"), 1, Save{Document: doc, Published: true})
	w := decode[Workspace](t, result, err)
	in := bookingInput(t, w, "10:00")
	quote, err := s.Quote(ctx, w.Username, in)
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ := json.Marshal(quote)
	var amounts map[string]any
	json.Unmarshal(encoded, &amounts)
	if amounts["duration_minutes"] != float64(50) || amounts["total_rial"] != "4000000" || amounts["deposit_rial"] != "650000" || amounts["guarantee_rial"] != "0" || amounts["due_now_rial"] != "650000" || amounts["remaining_rial"] != "3350000" {
		t.Fatalf("incorrect aggregate quote: %s", encoded)
	}
	checkout := checkoutInput(t, w.Username, in, quote)
	var wg sync.WaitGroup
	var mu sync.Mutex
	successes := 0
	var booking map[string]any
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, e := s.CreateBooking(ctx, customer, identity.NewID("key"), checkout)
			mu.Lock()
			defer mu.Unlock()
			if e == nil {
				successes++
				var response map[string]any
				if e = json.Unmarshal(r.Body, &response); e != nil {
					t.Error(e)
				}
				if booking != nil && booking["id"] != response["id"] {
					t.Error("replayed quote created another booking")
				}
				booking = response
			}
		}()
	}
	wg.Wait()
	if successes != 6 {
		t.Fatalf("expected six same-quote replays; got %d", successes)
	}
	id := booking["id"].(string)
	if _, err = s.CustomerBooking(ctx, other, id); err == nil {
		t.Fatal("foreign customer read booking")
	}
	if _, err = s.ConfirmBooking(ctx, other, identity.NewID("key"), id, "success"); err == nil {
		t.Fatal("foreign customer confirmed booking")
	}
	r, err := s.ConfirmBooking(ctx, customer, identity.NewID("key"), id, "success")
	confirmed := decode[map[string]any](t, r, err)
	if confirmed["status"] != "confirmed" || confirmed["payment_status"] != "simulated_succeeded" {
		t.Fatal(confirmed)
	}
	cal, err := s.Calendar(ctx, provider, amounts["date"].(string))
	if err != nil || len(cal.Appointments) != 1 || cal.Appointments[0].End.Sub(cal.Appointments[0].Start) != 50*time.Minute {
		t.Fatal(cal, err)
	}
	stats, err := s.Stats(ctx, provider, amounts["date"].(string))
	if err != nil || stats.Income != "0" {
		t.Fatal("mock payment became real income", stats, err)
	}
}

func TestCustomerFailedPaymentReleasesCapacity(t *testing.T) {
	s, provider := fixture(t)
	s.MockPayments = true
	customer := bookingCustomer(t, s)
	ctx := context.Background()
	doc := document()
	doc.Services[0].Deposit = 20
	r, err := s.Save(ctx, provider, identity.NewID("key"), 1, Save{Document: doc, Published: true})
	w := decode[Workspace](t, r, err)
	in := bookingInput(t, w, "10:00")
	q, err := s.Quote(ctx, w.Username, in)
	if err != nil {
		t.Fatal(err)
	}
	r, err = s.CreateBooking(ctx, customer, identity.NewID("key"), checkoutInput(t, w.Username, in, q))
	booking := decode[map[string]any](t, r, err)
	r, err = s.ConfirmBooking(ctx, customer, identity.NewID("key"), booking["id"].(string), "failure")
	failed := decode[map[string]any](t, r, err)
	if failed["status"] != "pending" || failed["payment_status"] != "failed" {
		t.Fatal(failed)
	}
	q, err = s.Quote(ctx, w.Username, in)
	if err != nil {
		t.Fatal("failed payment retained slot", err)
	}
	r, err = s.CreateBooking(ctx, customer, identity.NewID("key"), checkoutInput(t, w.Username, in, q))
	_ = decode[map[string]any](t, r, err)
}

func TestCustomerHoldExpiryAndManualCollision(t *testing.T) {
	s, provider := fixture(t)
	s.MockPayments = true
	customer := bookingCustomer(t, s)
	ctx := context.Background()
	doc := document()
	doc.Services[0].Deposit = 20
	r, err := s.Save(ctx, provider, identity.NewID("key"), 1, Save{Document: doc, Published: true})
	w := decode[Workspace](t, r, err)
	in := bookingInput(t, w, "10:00")
	q, err := s.Quote(ctx, w.Username, in)
	if err != nil {
		t.Fatal(err)
	}
	r, err = s.CreateBooking(ctx, customer, identity.NewID("key"), checkoutInput(t, w.Username, in, q))
	booking := decode[map[string]any](t, r, err)
	id := booking["id"].(string)
	rangeBefore, err := s.Schedule(ctx, 0, w.Username, in.Date, in.Date)
	if err != nil {
		t.Fatal(err)
	}
	locked := false
	for _, span := range rangeBefore.Days[0].Spans {
		if span.State == "locked" {
			locked = true
		}
	}
	if !locked {
		t.Fatal("active hold missing from calendar")
	}
	c := client(t, s, provider)
	tomorrow := time.Now().In(Tehran).AddDate(0, 0, 1).Format("2006-01-02")
	if _, err = s.Book(ctx, provider, identity.NewID("key"), Book{ClientID: c.ID, ServiceID: w.Document.Services[0].ID, Date: tomorrow, Start: "10:00"}); err == nil {
		t.Fatal("manual booking displaced customer hold")
	}
	if _, err = s.DB.Exec(ctx, `UPDATE appointments SET hold_expires_at=now()-interval '1 minute' WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	available, err := s.Availability(ctx, w.Username, in.Date, in.ServiceIDs)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, slot := range available.Slots {
		if slot.Start == in.Start {
			found = true
		}
	}
	var status string
	err = s.DB.QueryRow(ctx, `SELECT status FROM appointments WHERE id=$1`, id).Scan(&status)
	if err != nil || !found || status != "held" {
		t.Fatalf("availability should release expired capacity without mutating its row: found=%v status=%s err=%v", found, status, err)
	}
	rangeAfter, err := s.Schedule(ctx, 0, w.Username, in.Date, in.Date)
	if err != nil {
		t.Fatal(err)
	}
	for _, span := range rangeAfter.Days[0].Spans {
		if span.State == "locked" {
			t.Fatal("expired hold still locked")
		}
	}
	if _, err = s.ConfirmBooking(ctx, customer, identity.NewID("key"), id, "success"); err == nil {
		t.Fatal("expired hold confirmed")
	}
	q, err = s.Quote(ctx, w.Username, in)
	if err != nil {
		t.Fatal("expired hold retained capacity", err)
	}
	r, err = s.CreateBooking(ctx, customer, identity.NewID("key"), checkoutInput(t, w.Username, in, q))
	_ = decode[map[string]any](t, r, err)
}

func TestCustomerDistinctQuoteConcurrency(t *testing.T) {
	s, provider := fixture(t)
	s.MockPayments = true
	ctx := context.Background()
	w := saveWorkspace(t, s, provider, true)
	in := bookingInput(t, w, "10:00")
	customers := make([]int64, 6)
	inputs := make([]CheckoutInput, 6)
	for i := range customers {
		customers[i] = bookingCustomer(t, s)
		q, err := s.Quote(ctx, w.Username, in)
		if err != nil {
			t.Fatal(err)
		}
		inputs[i] = checkoutInput(t, w.Username, in, q)
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	successes := 0
	for i := range customers {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := s.CreateBooking(ctx, customers[i], identity.NewID("key"), inputs[i])
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				successes++
			} else if err != ErrConflict {
				t.Errorf("unexpected booking error: %v", err)
			}
		}(i)
	}
	wg.Wait()
	if successes != 1 {
		t.Fatalf("expected one winner, got %d", successes)
	}
}

func TestBookingQuoteMoneyBoundaries(t *testing.T) {
	now := time.Now().In(Tehran)
	w := Workspace{Document: document()}
	w.Document.Services[0].ID = "service"
	input := QuoteInput{ServiceIDs: []string{"service"}, Date: now.AddDate(0, 0, 1).Format("2006-01-02"), Start: "10:00"}
	s := Store{MockPayments: true}
	q, err := s.makeQuote(w, input, now)
	if err != nil || q.Deposit != "0" || q.Guarantee != "0" || q.DueNow != "0" || q.Remaining != "2500000" {
		t.Fatal(q, err)
	}
	w.Document.Services[0].Price = "100000000"
	w.Document.Services[0].Deposit = 100
	q, err = s.makeQuote(w, input, now)
	if err != nil || q.Guarantee != "0" || q.DueNow != "100000000" || q.Remaining != "0" {
		t.Fatal("free booking policy", q, err)
	}
	input.Prepayment = "10"
	if _, err = s.makeQuote(w, input, now); err != ErrInvalid {
		t.Fatal("below-floor deposit accepted", err)
	}
	input.Prepayment = "100000010"
	if _, err = s.makeQuote(w, input, now); err != ErrInvalid {
		t.Fatal("above-total deposit accepted", err)
	}
	input.Prepayment = ""
	input.ServiceIDs = []string{"service", "service"}
	if _, err = s.makeQuote(w, input, now); err != ErrInvalid {
		t.Fatal("duplicate service accepted", err)
	}
}
