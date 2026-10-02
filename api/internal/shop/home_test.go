package shop

import (
	"context"
	"testing"
	"time"
	"vaghty.com/barbers/internal/identity"
)

func TestHomeSnapshotMetricsAndIsolation(t *testing.T) {
	s, actor := fixture(t)
	_, other := fixture(t)
	w := saveWorkspace(t, s, actor, true)
	c := client(t, s, actor)
	ctx := context.Background()
	date := time.Now().In(Tehran).AddDate(0, 0, 1).Format("2006-01-02")
	ids := []string{}
	for _, start := range []string{"09:00", "10:00", "11:00", "13:00"} {
		r, e := s.Book(ctx, actor, identity.NewID("key"), Book{ClientID: c.ID, ServiceID: w.Document.Services[0].ID, Date: date, Start: start})
		ids = append(ids, decode[Appointment](t, r, e).ID)
	}
	// Independent money receipt/completion timestamps exercise late payment-day semantics.
	_, e := s.DB.Exec(ctx, `UPDATE appointments SET status='completed',collected_rial=1000000,completed_at=$2::date + interval '12 hours' WHERE id=$1`, ids[0], date)
	if e != nil {
		t.Fatal(e)
	}
	_, e = s.DB.Exec(ctx, `UPDATE appointments SET status='in_progress' WHERE id=$1`, ids[1])
	if e != nil {
		t.Fatal(e)
	}
	_, e = s.DB.Exec(ctx, `UPDATE appointments SET status='cancelled' WHERE id=$1`, ids[2])
	if e != nil {
		t.Fatal(e)
	}
	h, e := s.Home(ctx, actor, date)
	if e != nil {
		t.Fatal(e)
	}
	if h.Summary.Total != 3 || h.Summary.Remaining != 2 || h.Summary.Completed != 1 || h.Summary.Cancelled != 1 || h.Summary.WorkingMinutes != 720 || h.Summary.BookedMinutes != 90 || h.Summary.FreeMinutes != 630 {
		t.Fatalf("summary: %+v", h.Summary)
	}
	if h.Summary.Scheduled != "7500000" || h.Summary.Outstanding != "1500000" || h.Stats.Income != "1000000" || h.Stats.Clients != 1 || h.Stats.InProgress != 1 {
		t.Fatalf("money or clients: %+v %+v", h.Summary, h.Stats)
	}
	if len(h.Calendar.Appointments) != 4 || len(h.Week) != 7 || h.Week[6].Date != date || h.Week[6].Income != "1000000" || h.Week[0].Appointments != 0 || h.Revision == "" {
		t.Fatalf("snapshot: %+v", h)
	}
	again, e := s.Home(ctx, actor, date)
	if e != nil || again.Revision != h.Revision {
		t.Fatalf("stable content revision: %v", e)
	}
	private, e := s.Home(ctx, other, date)
	if e != nil || private.Summary.Total != 0 || private.Stats.Income != "0" || len(private.Calendar.Appointments) != 0 {
		t.Fatalf("cross-tenant leak: %+v %v", private, e)
	}
	if _, e = s.Home(ctx, actor, "invalid"); e != ErrInvalid {
		t.Fatalf("date validation: %v", e)
	}
}

func TestHomeHoldCapacityWithoutInflatedBookings(t *testing.T) {
	s, actor := fixture(t)
	s.MockPayments = true
	w := saveWorkspace(t, s, actor, true)
	customer := bookingCustomer(t, s)
	ctx := context.Background()
	in := bookingInput(t, w, "10:00")
	q, e := s.Quote(ctx, w.Username, in)
	if e != nil {
		t.Fatal(e)
	}
	result, e := s.CreateBooking(ctx, customer, identity.NewID("key"), checkoutInput(t, w.Username, in, q))
	held := decode[CustomerBooking](t, result, e)
	h, e := s.Home(ctx, actor, in.Date)
	if e != nil {
		t.Fatal(e)
	}
	if h.Summary.Total != 0 || h.Summary.BookedMinutes != 30 || h.Summary.FreeMinutes != 690 || len(h.Calendar.Appointments) != 0 || h.Stats.Income != "0" {
		t.Fatalf("hold misrepresented: %+v", h)
	}
	_, e = s.DB.Exec(ctx, `UPDATE appointments SET hold_expires_at=clock_timestamp()-interval '1 minute' WHERE id=$1`, held.ID)
	if e != nil {
		t.Fatal(e)
	}
	h, e = s.Home(ctx, actor, in.Date)
	if e != nil {
		t.Fatal(e)
	}
	if h.Summary.Total != 0 || h.Summary.Cancelled != 0 || h.Summary.BookedMinutes != 0 || h.Summary.FreeMinutes != 720 {
		t.Fatalf("expired hold leaked: %+v", h)
	}
}
