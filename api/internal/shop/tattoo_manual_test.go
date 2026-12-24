package shop

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/subscription"
)

func TestTattooManualInputAndLegacyCommandBytes(t *testing.T) {
	good := Book{Kind: tattooManualKind, Duration: 65, Date: "2028-03-20", Start: "09:05", ClientID: "cli_fixture"}
	start, end, err := tattooManualTime(good)
	if err != nil || end.Sub(start) != 65*time.Minute || start.In(Tehran).Format("2006-01-02 15:04") != "2028-03-20 09:05" {
		t.Fatal(start, end, err)
	}
	for name, mutate := range map[string]func(*Book){
		"missing-kind":       func(b *Book) { b.Kind = "" },
		"wrong-kind":         func(b *Book) { b.Kind = "salon" },
		"missing-client":     func(b *Book) { b.ClientID = "" },
		"ambiguous-client":   func(b *Book) { b.NewClient = &BookingContact{Name: "test"} },
		"fabricated-service": func(b *Book) { b.ServiceID = "fake" },
		"end-override":       func(b *Book) { b.End = "10:35" },
		"zero-duration":      func(b *Book) { b.Duration = 0 },
		"overlong":           func(b *Book) { b.Duration = 485 },
		"negative-duration":  func(b *Book) { b.Duration = -5 },
		"off-grid-duration":  func(b *Book) { b.Duration = 61 },
		"bad-date":           func(b *Book) { b.Date = "2028-02-31" },
		"bad-clock":          func(b *Book) { b.Start = "24:00" },
		"off-grid-start":     func(b *Book) { b.Start = "09:02" },
		"noncanonical-clock": func(b *Book) { b.Start = "+9:05" },
	} {
		t.Run(name, func(t *testing.T) {
			in := good
			mutate(&in)
			if _, _, err := tattooManualTime(in); !errors.Is(err, ErrInvalid) {
				t.Fatal(err)
			}
		})
	}
	for _, duration := range []int{5, 480} {
		in := good
		in.Duration = duration
		in.ClientID = ""
		in.NewClient = &BookingContact{Name: "test"}
		if _, _, err := tattooManualTime(in); err != nil {
			t.Fatal(duration, err)
		}
	}
	// Existing idempotency receipts hash the marshaled request bytes. The two
	// added omitempty fields must not change the bytes for existing commands.
	legacy := Book{ClientID: "cli_fixture", ServiceID: "svc_fixture", Date: "2028-03-20", Start: "09:00"}
	raw, err := json.Marshal(legacy)
	if err != nil || string(raw) != `{"client_id":"cli_fixture","service_id":"svc_fixture","date":"2028-03-20","start":"09:00"}` {
		t.Fatal(string(raw), err)
	}
}

func studioManualFixture(t *testing.T) (Store, int64, Workspace) {
	t.Helper()
	isolateEnrollment(t)
	s, owner := fixture(t)
	assertEnrollmentSchema(t, s)
	s.SchedulingOnly = true
	d := document()
	d.Services = nil
	r, err := s.Save(t.Context(), owner, "manual-studio-draft", 1, Save{Document: d})
	w := decode[Workspace](t, r, err)
	if _, err = s.DB.Exec(t.Context(), `UPDATE businesses SET business_type='tattoo' WHERE id=$1`, w.ID); err != nil {
		t.Fatal(err)
	}
	w, err = s.Get(t.Context(), owner)
	if err != nil || w.BusinessType != "tattoo" || len(w.Document.Services) != 0 {
		t.Fatal(w, err)
	}
	return s, owner, w
}

func settleManualFixtureTerm(t *testing.T, s Store, owner int64) {
	t.Helper()
	ctx := t.Context()
	if _, err := s.DB.Exec(ctx, "UPDATE subscription_controls SET sales_enabled=true,active_catalogue_version=$1,policy_version=$2 WHERE singleton", subscription.ProCatalogueVersion, subscription.ProPolicyVersion); err != nil {
		t.Fatal(err)
	}
	sim := money.Simulator{DB: s.DB}
	m := &money.Store{DB: s.DB, Gateway: sim, PaymentsEnabled: true, ProSalesEnabled: true}
	m.RestrictToSubscriptions()
	r, err := m.PurchaseSubscription(ctx, owner, "manual-pro-order", "pro-1m-v1")
	purchase := decode[struct {
		ID string `json:"payment_id"`
	}](t, r, err)
	if err = m.Process(ctx, "payment", purchase.ID); err != nil {
		t.Fatal(err)
	}
	if err = sim.Control(ctx, purchase.ID, "settled"); err != nil {
		t.Fatal(err)
	}
	if err = m.Process(ctx, "payment", purchase.ID); err != nil {
		t.Fatal(err)
	}
}

func TestTattooManualSchedulingAndHistory(t *testing.T) {
	s, owner, w := studioManualFixture(t)
	ctx := t.Context()
	date := time.Now().In(Tehran).AddDate(0, 0, 2).Format("2006-01-02")
	in := Book{Kind: tattooManualKind, Duration: 45, Date: date, Start: "10:00", NewClient: &BookingContact{Name: "مشتری آزمون", Phone: "09121112233"}}
	do := func(key string, book Book) (postgres.Result, error) { return s.Book(ctx, owner, key, book) }
	if _, err := do("unpaid-manual", in); !errors.Is(err, ErrBookingUnavailable) {
		t.Fatal("unpaid booking", err)
	}
	settleManualFixtureTerm(t, s, owner)
	// Private paid calendar works before public profile publication; no public form or catalogue is invented.
	res, err := do("typed-manual", in)
	a := decode[Appointment](t, res, err)
	if a.Kind != tattooManualKind || a.ServiceID != "" || a.ServiceName != tattooManualLabel || a.Services == nil || len(a.Services) != 0 || a.Price != "" || a.PaymentMode != "none" || a.CustomerBooking || a.Version != 1 || a.Start.Location() != time.UTC || a.End.Sub(a.Start) != 45*time.Minute {
		t.Fatal(a)
	}
	replay, err := do("typed-manual", in)
	if err != nil {
		t.Fatal(err)
	}
	replayed := decode[Appointment](t, replay, nil)
	if replayed.ID != a.ID || replayed.Kind != a.Kind || replayed.Version != a.Version || !replayed.Start.Equal(a.Start) || !replayed.End.Equal(a.End) {
		t.Fatal("replay differs", err, string(replay.Body), string(res.Body))
	}
	changed := in
	changed.Duration = 50
	if _, err = do("typed-manual", changed); !errors.Is(err, postgres.ErrKeyReused) {
		t.Fatal("key reuse", err)
	}
	// Conflicting creation rolls back a new contact and outbox writes atomically.
	changed.NewClient = &BookingContact{Name: "Orphan fixture", Phone: "09121112234"}
	if _, err = do("rollback-conflict", changed); !errors.Is(err, ErrConflict) {
		t.Fatal("booking overlap", err)
	}
	contacts, err := s.Clients(ctx, owner, "")
	if err != nil || len(contacts.Items) != 1 {
		t.Fatal("orphan contact", contacts, err)
	}
	adjacent := Book{Kind: tattooManualKind, Duration: 15, Date: date, Start: "10:45", ClientID: a.ClientID}
	r, err := do("adjacent-manual", adjacent)
	neighbor := decode[Appointment](t, r, err)
	if !neighbor.Start.Equal(a.End) {
		t.Fatal("touching boundary", neighbor)
	}
	closed := adjacent
	closed.Start = "12:00"
	if _, err = do("closed-manual", closed); !errors.Is(err, ErrConflict) {
		t.Fatal("outside working hours", err)
	}
	invalidMove := Move{Date: date, Start: "11:01"}
	if _, err = s.Move(ctx, owner, "invalid-move", a.ID, a.Version, invalidMove); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	if _, err = s.Move(ctx, owner, "typed-move", a.ID, a.Version, Move{Date: date, Start: "11:00"}); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Move(ctx, owner, "stale-move", a.ID, a.Version, Move{Date: date, Start: "13:00"}); !errors.Is(err, ErrStale) {
		t.Fatal(err)
	}
	getTyped := func(items []Appointment) Appointment {
		t.Helper()
		for _, item := range items {
			if item.ID == a.ID {
				if item.Kind != tattooManualKind || item.ServiceID != "" || item.Price != "" || len(item.Services) != 0 || item.End.Sub(item.Start) != 45*time.Minute || item.Version != 2 {
					t.Fatal(item)
				}
				return item
			}
		}
		t.Fatal("typed appointment absent")
		return Appointment{}
	}
	cal, err := s.Calendar(ctx, owner, date)
	if err != nil {
		t.Fatal(err)
	}
	getTyped(cal.Appointments)
	rangeCal, err := s.Schedule(ctx, owner, "", date, date)
	if err != nil {
		t.Fatal(err)
	}
	getTyped(rangeCal.Days[0].Appointments)
	home, err := s.Home(ctx, owner, date)
	if err != nil {
		t.Fatal(err)
	}
	getTyped(home.Calendar.Appointments)
	hist, err := s.AppointmentHistory(ctx, owner, AppointmentHistoryFilter{Query: tattooManualLabel})
	if err != nil || len(hist.Items) != 2 {
		t.Fatal(hist, err)
	}
	clientHist, err := s.ClientAppointments(ctx, owner, a.ClientID, "")
	if err != nil || len(clientHist.Items) != 2 {
		t.Fatal(clientHist, err)
	}
	for _, item := range append(hist.Items, clientHist.Items...) {
		if item.Kind != tattooManualKind || item.Collected != "0" {
			t.Fatal(item)
		}
	}
	// A second paid studio cannot reference another studio's contact, move, or read its appointment.
	other, otherOwner := fixture(t)
	assertEnrollmentSchema(t, other)
	other.SchedulingOnly = true
	doc := document()
	doc.Services = nil
	res, err = other.Save(ctx, otherOwner, "other-studio", 1, Save{Document: doc})
	otherWS := decode[Workspace](t, res, err)
	if _, err = s.DB.Exec(ctx, `UPDATE businesses SET business_type='tattoo' WHERE id=$1`, otherWS.ID); err != nil {
		t.Fatal(err)
	}
	settleManualFixtureTerm(t, other, otherOwner)
	if _, err = other.Book(ctx, otherOwner, "foreign-client", adjacent); !errors.Is(err, ErrMissing) {
		t.Fatal("foreign contact", err)
	}
	if _, err = other.Move(ctx, otherOwner, "foreign-move", a.ID, 2, Move{Date: date, Start: "13:00"}); !errors.Is(err, ErrStale) {
		t.Fatal(err)
	}
	otherHistory, err := other.AppointmentHistory(ctx, otherOwner, AppointmentHistoryFilter{})
	if err != nil || len(otherHistory.Items) != 0 {
		t.Fatal(otherHistory, err)
	}
	// Database rejects direct mutation of the typed identity, duration and payment fields.
	for _, update := range []string{"appointment_kind=''", "service_id='fabricated'", "ends_at=ends_at+interval '5 minutes'", "online_rial=1,price_rial=100"} {
		_, err = s.DB.Exec(ctx, "UPDATE appointments SET "+update+" WHERE id=$1", a.ID)
		var pe *pgconn.PgError
		if !errors.As(err, &pe) || pe.Code != "23514" {
			t.Fatalf("snapshot mutation %s: %v", update, err)
		}
	}
	if _, err = s.Cancel(ctx, owner, "typed-cancel", a.ID, 2); err != nil {
		t.Fatal(err)
	}
	var events, paymentEvents, charges int
	if err = s.DB.QueryRow(ctx, `SELECT (SELECT count(*) FROM shop_events WHERE business_id=$1 AND resource_id=$2 AND kind IN ('appointment.created','appointment.moved','appointment.cancelled')), (SELECT count(*) FROM sms_notification_events WHERE appointment_id=$2 AND kind='payment'), (SELECT count(*) FROM money_payments WHERE purpose<>'subscription')`, w.ID, a.ID).Scan(&events, &paymentEvents, &charges); err != nil || events != 3 || paymentEvents != 0 || charges != 0 {
		t.Fatal(events, paymentEvents, charges, err)
	}
	var smsEvents int
	if err = s.DB.QueryRow(ctx, `SELECT count(*) FROM sms_notification_events WHERE appointment_id=$1 AND kind IN ('confirmed','rescheduled','cancelled')`, a.ID).Scan(&smsEvents); err != nil || smsEvents != 3 {
		t.Fatal(smsEvents, err)
	}
	// Revocation after the original request also denies replay of a cached result.
	if _, err = s.DB.Exec(ctx, `UPDATE subscription_grants SET state='revoked', reversal_reference='manual-fixture-reversal', reversal_reason='synthetic access interruption' WHERE business_id=$1 AND source_kind='paid' AND state='active'`, w.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = do("typed-manual", in); !errors.Is(err, ErrBookingUnavailable) {
		t.Fatal("replay after revocation", err)
	}
	if _, err = do("revoked-new", adjacent); !errors.Is(err, ErrBookingUnavailable) {
		t.Fatal("new after revocation", err)
	}
}

func TestTattooManualAndNegotiatedCapacityRace(t *testing.T) {
	s, owner, w := studioManualFixture(t)
	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
	defer cancel()
	settleManualFixtureTerm(t, s, owner)
	w.Document.Studio = &StudioForm{Confirmed: true, Questions: []StudioQuestion{{ID: "size", Label: "اندازه", Kind: "short", Required: true}}}
	r, err := s.Save(ctx, owner, "manual-publish", w.Version, Save{Document: w.Document, Published: true})
	w = decode[Workspace](t, r, err)
	client := client(t, s, owner)
	customer := bookingCustomer(t, s)
	var b bytes.Buffer
	if err = png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	req := CustomBookingRequestInput{Username: w.Username, Note: "آزمون", Brief: fmt.Sprintf(`{"version":%d,"answers":{"size":"آزمون"}}`, w.Document.Studio.Version), Attachments: []CustomAttachmentInput{{Data: b.Bytes(), MIME: "image/png"}}}
	r, err = s.CreateCustomBookingRequest(ctx, customer, "capacity-studio-request", req)
	q := decode[BookingRequestCommand](t, r, err)
	date := time.Now().In(Tehran).AddDate(0, 0, 2).Format("2006-01-02")
	offer := offerCustom(t, s, owner, q, BookingRequestAction{Duration: 45, Date: date, Start: "10:00"})
	var count int
	if err = s.DB.QueryRow(ctx, `SELECT count(*) FROM appointments WHERE business_id=$1`, w.ID).Scan(&count); err != nil || count != 0 {
		t.Fatal("request reserved capacity", count, err)
	}
	in := Book{Kind: tattooManualKind, Date: date, Start: "10:00", Duration: 45, ClientID: client.ID}
	barrier := make(chan struct{})
	results := make(chan error, 2)
	go func() { <-barrier; _, err := s.Book(ctx, owner, "race-manual-book", in); results <- err }()
	go func() {
		<-barrier
		_, err := s.RespondBookingRequest(ctx, "customer", customer, "", offer.ID, "race-studio-accept", BookingRequestAction{Action: "accept", Version: offer.Version, Revision: 1})
		results <- err
	}()
	close(barrier)
	wins, conflicts := 0, 0
	for range 2 {
		err := <-results
		if err == nil {
			wins++
		} else if errors.Is(err, ErrConflict) {
			conflicts++
		} else {
			t.Fatal("unexpected result", err)
		}
	}
	if err = s.DB.QueryRow(ctx, `SELECT count(*) FROM appointments WHERE business_id=$1 AND status='confirmed'`, w.ID).Scan(&count); err != nil || count != 1 || wins != 1 || conflicts != 1 {
		t.Fatal(count, wins, conflicts, err)
	}
	public, err := s.Schedule(ctx, 0, w.Username, date, date)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(public)
	if strings.Contains(string(raw), client.ID) || strings.Contains(string(raw), "appointment_kind") || strings.Contains(string(raw), tattooManualKind) || strings.Contains(string(raw), "client_name") {
		t.Fatal("public booking leak", string(raw))
	}
	// A touching half-open appointment commits regardless of the race winner.
	in.Start = "10:45"
	in.Duration = 15
	if _, err = s.Book(ctx, owner, "race-adjacent", in); err != nil {
		t.Fatal("adjacent", err)
	}
}

func TestTattooManualEntitlementSerialization(t *testing.T) {
	for _, revocationFirst := range []bool{true, false} {
		name := "booking-first"
		if revocationFirst {
			name = "revocation-first"
		}
		t.Run(name, func(t *testing.T) {
			s, owner, w := studioManualFixture(t)
			ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
			defer cancel()
			settleManualFixtureTerm(t, s, owner)
			c := client(t, s, owner)
			date := time.Now().In(Tehran).AddDate(0, 0, 2).Format("2006-01-02")
			in := Book{Kind: tattooManualKind, Date: date, Start: "10:00", Duration: 45, ClientID: c.ID}
			revokeSQL := `UPDATE subscription_grants SET state='revoked', reversal_reference='manual-race-reversal', reversal_reason='synthetic access interruption' WHERE business_id=$1 AND source_kind='paid' AND state='active'`
			first, err := s.DB.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer first.Rollback(context.Background())
			booked := make(chan error, 1)
			revoked := make(chan error, 1)
			waitFor := func(query string) {
				t.Helper()
				for {
					var waiting bool
					if err := s.DB.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE datname=current_database() AND wait_event_type='Lock' AND query LIKE $1)`, query).Scan(&waiting); err != nil {
						t.Fatal(err)
					}
					if waiting {
						return
					}
					select {
					case <-ctx.Done():
						t.Fatal("lock wait not observed", ctx.Err())
					case <-time.After(15 * time.Millisecond):
					}
				}
			}
			if revocationFirst {
				if _, err = first.Exec(ctx, revokeSQL, w.ID); err != nil {
					t.Fatal(err)
				}
				go func() { _, err := s.Book(ctx, owner, "race-manual", in); booked <- err }()
				waitFor("SELECT pg_advisory_xact_lock(hashtextextended%")
				if err = first.Commit(ctx); err != nil {
					t.Fatal(err)
				}
				if err = <-booked; !errors.Is(err, ErrBookingUnavailable) {
					t.Fatal("booked after revocation", err)
				}
			} else {
				// Ordinary table lock holds the event insert after the typed appointment
				// write. A concurrent revocation must wait for the command's owner lock.
				if _, err = first.Exec(ctx, `LOCK TABLE shop_events IN ACCESS EXCLUSIVE MODE`); err != nil {
					t.Fatal(err)
				}
				go func() { _, err := s.Book(ctx, owner, "race-manual", in); booked <- err }()
				waitFor("INSERT INTO shop_events%")
				go func() { _, err := s.DB.Exec(ctx, revokeSQL, w.ID); revoked <- err }()
				waitFor("UPDATE subscription_grants SET state='revoked'%")
				if err = first.Commit(ctx); err != nil {
					t.Fatal(err)
				}
				if err = <-booked; err != nil {
					t.Fatal("booking blocked by later revocation", err)
				}
				if err = <-revoked; err != nil {
					t.Fatal("revocation failed", err)
				}
			}
			var appointments, notices, receipts int
			if err = s.DB.QueryRow(ctx, `SELECT (SELECT count(*) FROM appointments WHERE business_id=$1), (SELECT count(*) FROM sms_notification_events WHERE business_id=$1), (SELECT count(*) FROM command_results WHERE actor_id=$2 AND operation='appointment.create' AND logical_key='race-manual')`, w.ID, fmt.Sprint(owner)).Scan(&appointments, &notices, &receipts); err != nil {
				t.Fatal(err)
			}
			expected := 1
			if revocationFirst {
				expected = 0
			}
			if appointments != expected || notices != expected || receipts != expected {
				t.Fatal(appointments, notices, receipts, expected)
			}
			if _, err = s.Book(ctx, owner, "race-manual", in); !errors.Is(err, ErrBookingUnavailable) {
				t.Fatal("cache replay after revocation", err)
			}
			if expected == 1 {
				// Existing cancellation/support remains possible on the owned record; the
				// deferred admission gate excludes cancellation rather than stranding it.
				var id string
				if err = s.DB.QueryRow(ctx, `SELECT id FROM appointments WHERE business_id=$1`, w.ID).Scan(&id); err != nil {
					t.Fatal(err)
				}
				if _, err = s.Cancel(ctx, owner, "cancel-after-revocation", id, 1); err != nil {
					t.Fatal("existing cancellation blocked", err)
				}
			}
		})
	}
}
