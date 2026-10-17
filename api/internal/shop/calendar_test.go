package shop

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
	"vaghty.com/barbers/internal/identity"
)

func TestCalendarSpansStates(t *testing.T) {
	d, _ := parseDate("2026-10-03")
	appointments := []Appointment{{Start: d.Add(10 * time.Hour), End: d.Add(10*time.Hour + 30*time.Minute), Status: "held"}, {Start: d.Add(11 * time.Hour), End: d.Add(12 * time.Hour), Status: "confirmed"}}
	spans := calendarSpans(document(), d, appointments, d.Add(-24*time.Hour))
	expected := []CalendarSpan{{"00:00", "09:00", "closed"}, {"09:00", "10:00", "free"}, {"10:00", "10:30", "locked"}, {"10:30", "11:00", "free"}, {"11:00", "12:00", "booked"}, {"12:00", "13:00", "closed"}, {"13:00", "22:00", "free"}, {"22:00", "24:00", "closed"}}
	a, _ := json.Marshal(spans)
	b, _ := json.Marshal(expected)
	if string(a) != string(b) {
		t.Fatalf("%s != %s", a, b)
	}
}
func TestCalendarRangeAndAtomicWalkIn(t *testing.T) {
	s, actor := fixture(t)
	ctx := context.Background()
	w := saveWorkspace(t, s, actor, true)
	date := time.Now().In(Tehran).AddDate(0, 0, 1).Format("2006-01-02")
	in := Book{Date: date, Start: "10:00", End: "10:45", ServiceID: w.Document.Services[0].ID, NewClient: &BookingContact{Name: "Private Customer", Phone: "09121112233"}}
	key := identity.NewID("key")
	r, e := s.Book(ctx, actor, key, in)
	a := decode[Appointment](t, r, e)
	if a.End.Sub(a.Start) != 45*time.Minute {
		t.Fatal("custom timeframe ignored")
	}
	r, e = s.Book(ctx, actor, key, in)
	replay := decode[Appointment](t, r, e)
	if replay.ID != a.ID {
		t.Fatal("duplicate booking")
	}
	in.NewClient = &BookingContact{Name: "Rolled back", Phone: "09121112234"}
	if _, e = s.Book(ctx, actor, identity.NewID("key"), in); !errors.Is(e, ErrConflict) {
		t.Fatal(e)
	}
	clients, e := s.Clients(ctx, actor, "")
	if e != nil || len(clients.Items) != 1 {
		t.Fatalf("orphan contact: %+v %v", clients, e)
	}
	public, e := s.Schedule(ctx, 0, w.Username, date, date)
	if e != nil {
		t.Fatal(e)
	}
	b, _ := json.Marshal(public)
	for _, secret := range []string{a.ID, a.ClientID, "Private Customer", "client_name", "appointments", "service_name"} {
		if strings.Contains(string(b), secret) {
			t.Fatalf("public leak: %s", secret)
		}
	}
	private, e := s.Schedule(ctx, actor, "", date, date)
	if e != nil || len(private.Days[0].Appointments) != 1 {
		t.Fatalf("private calendar: %+v %v", private, e)
	}
	// A dated closure cannot strand the booking, but can remove an adjacent free range.
	doc := w.Document
	doc.Exceptions = []Exception{{Date: date, Intervals: []Interval{{"11:00", "22:00"}}}}
	if _, e = s.Save(ctx, actor, identity.NewID("key"), w.Version, Save{Document: doc, Published: true}); !errors.Is(e, ErrConflict) {
		t.Fatal("closure allowed over booking", e)
	}
	doc.Exceptions = []Exception{{Date: date, Intervals: []Interval{{"09:00", "12:00"}, {"14:00", "22:00"}}}}
	r, e = s.Save(ctx, actor, identity.NewID("key"), w.Version, Save{Document: doc, Published: true})
	w = decode[Workspace](t, r, e)
	public, e = s.Schedule(ctx, 0, w.Username, date, date)
	if e != nil {
		t.Fatal(e)
	}
	found := false
	for _, span := range public.Days[0].Spans {
		if span.State == "closed" && span.Start == "12:00" && span.End == "14:00" {
			found = true
		}
	}
	if !found {
		t.Fatal(public)
	}
	if _, e = s.Schedule(ctx, 0, w.Username, date, time.Now().In(Tehran).AddDate(0, 0, 50).Format("2006-01-02")); !errors.Is(e, ErrInvalid) {
		t.Fatal("unbounded range", e)
	}
	_, other := fixture(t)
	if _, e = s.Schedule(ctx, other, "", date, date); !errors.Is(e, ErrMissing) {
		t.Fatal("owner scope", e)
	}
	r, e = s.Save(ctx, actor, identity.NewID("key"), w.Version, Save{Document: w.Document, Published: false})
	_ = decode[Workspace](t, r, e)
	if _, e = s.Schedule(ctx, 0, w.Username, date, date); !errors.Is(e, ErrMissing) {
		t.Fatal("unpublished leak", e)
	}
}

func TestCancellationHistoryWithoutWalletFunds(t *testing.T) {
	for _, mode := range []string{"manual", "none", "mock"} {
		t.Run(mode, func(t *testing.T) {
			s, actor := fixture(t)
			s.MockPayments = mode == "mock"
			ctx := context.Background()
			doc := document()
			if mode == "mock" {
				doc.Services[0].Deposit = 20
			}
			r, err := s.Save(ctx, actor, identity.NewID("key"), 1, Save{Document: doc, Published: true})
			w := decode[Workspace](t, r, err)
			date := time.Now().In(Tehran).AddDate(0, 0, 1).Format("2006-01-02")
			var id string
			if mode == "manual" {
				c := client(t, s, actor)
				r, err = s.Book(ctx, actor, identity.NewID("key"), Book{ClientID: c.ID, ServiceID: w.Document.Services[0].ID, Date: date, Start: "10:00"})
				id = decode[Appointment](t, r, err).ID
			} else {
				customer := bookingCustomer(t, s)
				in := bookingInput(t, w, "10:00")
				q, err := s.Quote(ctx, w.Username, in)
				if err != nil {
					t.Fatal(err)
				}
				r, err = s.CreateBooking(ctx, customer, identity.NewID("key"), checkoutInput(t, w.Username, in, q))
				id = decode[CustomerBooking](t, r, err).ID
				r, err = s.ConfirmBooking(ctx, customer, identity.NewID("key"), id, "success")
				_ = decode[CustomerBooking](t, r, err)
			}
			var version int64
			if err = s.DB.QueryRow(ctx, `SELECT version FROM appointments WHERE id=$1`, id).Scan(&version); err != nil {
				t.Fatal(err)
			}
			if _, err = s.Cancel(ctx, actor, identity.NewID("key"), id, version); err != nil {
				t.Fatal(err)
			}
			home, err := s.Home(ctx, actor, date)
			if err != nil || home.Summary.Cancelled != 1 || home.Summary.Total != 0 || home.Summary.FreeMinutes != 720 || home.Summary.BookedMinutes != 0 || home.Stats.Income != "0" || len(home.Calendar.Appointments) != 1 {
				t.Fatalf("non-wallet cancellation changed: %+v %v", home, err)
			}
			day, err := s.Calendar(ctx, actor, date)
			if err != nil || len(day.Appointments) != 1 || day.Appointments[0].Status != "cancelled" || day.Appointments[0].PaymentMode != mode {
				t.Fatalf("non-wallet day history changed: %+v %v", day, err)
			}
			schedule, err := s.Schedule(ctx, actor, "", date, date)
			if err != nil || len(schedule.Days[0].Appointments) != 1 || schedule.Days[0].Appointments[0].Status != "cancelled" {
				t.Fatalf("non-wallet cancellation notice unavailable: %+v %v", schedule, err)
			}
			var funds int
			if err = s.DB.QueryRow(ctx, `SELECT count(*) FROM money_transfers WHERE reference=$1`, id).Scan(&funds); err != nil || funds != 0 {
				t.Fatalf("manual/mock/zero-deposit created wallet funds: %d %v", funds, err)
			}
			if _, err = s.Quote(ctx, w.Username, bookingInput(t, w, "10:00")); err != nil {
				t.Fatalf("cancelled slot is not bookable again: %v", err)
			}
		})
	}
}
