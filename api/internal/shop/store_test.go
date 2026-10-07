package shop

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"sync"
	"testing"
	"time"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/sms"
	"vaghty.com/barbers/migrations"
)

func fixture(t *testing.T) (Store, int64) {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("real PostgreSQL needs TEST_DATABASE_URL")
	}
	ctx := context.Background()
	db, e := pgxpool.New(ctx, url)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(db.Close)
	if e = migrations.Apply(ctx, db); e != nil {
		t.Fatal(e)
	}
	auth, e := identity.New(db, bytes.Repeat([]byte{41}, 32), sms.TestSender{})
	if e != nil {
		t.Fatal(e)
	}
	auth.UseTestCode("123456")
	phone := fmt.Sprintf("+989%09d", time.Now().UnixNano()%1000000000)
	challenge, e := auth.Request(ctx, "provider", phone, phone)
	if e != nil {
		t.Fatal(e)
	}
	session, e := auth.Verify(ctx, "provider", challenge.ID, "123456")
	if e != nil {
		t.Fatal(e)
	}
	return Store{DB: db, Identity: auth}, session.Principal
}
func document() Document {
	d := Document{Name: "آرایشگاه آزمون", OwnerName: "آرایشگر", Address: "خیابان آزمون پلاک یک", Neighborhood: "محله آزمون", Services: []Service{{Name: "کوتاهی", Price: "2500000", Duration: 30, Deposit: 0}}, Week: []Day{}, Exceptions: []Exception{}}
	for i := 0; i < 7; i++ {
		d.Week = append(d.Week, Day{i, []Interval{{"09:00", "12:00"}, {"13:00", "22:00"}}})
	}
	return d
}
func decode[T any](t *testing.T, r postgres.Result, e error) T {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
	var v T
	if e = json.Unmarshal(r.Body, &v); e != nil {
		t.Fatal(e)
	}
	return v
}
func saveWorkspace(t *testing.T, s Store, actor int64, publish bool) Workspace {
	t.Helper()
	r, e := s.Save(context.Background(), actor, identity.NewID("key"), 1, Save{Document: document(), Published: publish})
	return decode[Workspace](t, r, e)
}
func client(t *testing.T, s Store, actor int64) Client {
	t.Helper()
	r, e := s.SaveClient(context.Background(), actor, identity.NewID("key"), Client{Name: "مشتری", Phone: "09123456789"})
	id := decode[map[string]string](t, r, e)["id"]
	list, e := s.Clients(context.Background(), actor, "")
	if e != nil {
		t.Fatal(e)
	}
	for _, c := range list.Items {
		if c.ID == id {
			return c
		}
	}
	t.Fatal("missing contact")
	return Client{}
}
func TestPublishOwnershipVersionAndReplay(t *testing.T) {
	s, a := fixture(t)
	_, b := fixture(t)
	ctx := context.Background()
	key := identity.NewID("key")
	in := Save{Document: document(), Published: true}
	r, e := s.Save(ctx, a, key, 1, in)
	w := decode[Workspace](t, r, e)
	if !w.Published || w.ID == "" || w.Document.Services[0].ID == "" {
		t.Fatal(w)
	}
	r, e = s.Save(ctx, a, key, 1, in)
	same := decode[Workspace](t, r, e)
	if same.ID != w.ID || same.Version != w.Version {
		t.Fatal("replay changed resource")
	}
	in.Document.Name = "تغییر"
	if _, e = s.Save(ctx, a, key, 1, in); !errors.Is(e, postgres.ErrKeyReused) {
		t.Fatal(e)
	}
	if _, e = s.Save(ctx, a, identity.NewID("key"), 1, Save{Document: w.Document}); !errors.Is(e, ErrStale) {
		t.Fatal(e)
	}
	other, e := s.Get(ctx, b)
	if e != nil || other.ID != "" {
		t.Fatal(other, e)
	}
	if _, e = s.Save(ctx, b, identity.NewID("key"), 1, Save{Document: w.Document}); !errors.Is(e, ErrInvalid) {
		t.Fatal("foreign service accepted", e)
	}
	public, e := s.Public(ctx, w.ID)
	if e != nil || public.Document.Name != w.Document.Name {
		t.Fatal(e)
	}
	_, e = s.Save(ctx, a, identity.NewID("key"), w.Version, Save{Document: w.Document, Published: false})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.Public(ctx, w.ID); !errors.Is(e, ErrMissing) {
		t.Fatal(e)
	}
	p, e := s.Identity.Profile(ctx, identity.Session{Realm: "provider", Principal: a})
	if e != nil || len(p.Memberships) != 1 {
		t.Fatal(p, e)
	}
}
func TestContactProtectionAndTenantDenial(t *testing.T) {
	s, a := fixture(t)
	_, b := fixture(t)
	saveWorkspace(t, s, a, false)
	saveWorkspace(t, s, b, false)
	c := client(t, s, a)
	ctx := context.Background()
	var cipher []byte
	if e := s.DB.QueryRow(ctx, `SELECT phone_cipher FROM shop_clients WHERE id=$1`, c.ID).Scan(&cipher); e != nil || bytes.Contains(cipher, []byte("9123456789")) {
		t.Fatal("plaintext", e)
	}
	var response string
	if e := s.DB.QueryRow(ctx, `SELECT response::text FROM command_results WHERE actor_id=$1 AND operation='client.save'`, fmt.Sprint(a)).Scan(&response); e != nil || bytes.Contains([]byte(response), []byte("9123456789")) {
		t.Fatal("response contains contact", e)
	}
	c.Name = "تغییر بیگانه"
	if _, e := s.SaveClient(ctx, b, identity.NewID("key"), c); !errors.Is(e, ErrStale) {
		t.Fatal(e)
	}
	list, e := s.Clients(ctx, b, "")
	if e != nil || len(list.Items) != 0 {
		t.Fatal(list, e)
	}
	if _, e = s.SaveClient(ctx, a, identity.NewID("key"), Client{Name: "تکراری", Phone: c.Phone}); !errors.Is(e, ErrContact) {
		t.Fatal(e)
	}
}
func TestBookingConcurrencySnapshotsAndCalendar(t *testing.T) {
	s, a := fixture(t)
	w := saveWorkspace(t, s, a, true)
	c := client(t, s, a)
	ctx := context.Background()
	date := time.Now().In(Tehran).AddDate(0, 0, 1).Format("2006-01-02")
	in := Book{ClientID: c.ID, ServiceID: w.Document.Services[0].ID, Date: date, Start: "10:00"}
	var wg sync.WaitGroup
	var mu sync.Mutex
	success := 0
	var booking Appointment
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, e := s.Book(ctx, a, identity.NewID("key"), in)
			mu.Lock()
			defer mu.Unlock()
			if e == nil {
				success++
				json.Unmarshal(r.Body, &booking)
			} else if !errors.Is(e, ErrConflict) {
				t.Errorf("unexpected %v", e)
			}
		}()
	}
	wg.Wait()
	if success != 1 {
		t.Fatalf("%d bookings won", success)
	}
	cal, e := s.Calendar(ctx, a, date)
	if e != nil || len(cal.Appointments) != 1 || len(cal.Free) != 3 {
		t.Fatal(cal, e)
	}
	if cal.Free[0] != (Interval{"09:00", "10:00"}) || cal.Free[1] != (Interval{"10:30", "12:00"}) {
		t.Fatal(cal.Free)
	}
	if _, e = s.Book(ctx, a, identity.NewID("key"), Book{ClientID: c.ID, ServiceID: in.ServiceID, Date: date, Start: "11:45"}); !errors.Is(e, ErrConflict) {
		t.Fatal("partial fit accepted", e)
	}
	w.Document.Services[0].Price = "3500000"
	w.Document.Services[0].Duration = 60
	r, e := s.Save(ctx, a, identity.NewID("key"), w.Version, Save{w.Document, true})
	w = decode[Workspace](t, r, e)
	cal, e = s.Calendar(ctx, a, date)
	if e != nil || cal.Appointments[0].Price != "2500000" || cal.Appointments[0].End.Sub(cal.Appointments[0].Start) != 30*time.Minute {
		t.Fatal("snapshot changed", e)
	}
	w.Document.Exceptions = []Exception{{Date: date, Intervals: []Interval{}}}
	if _, e = s.Save(ctx, a, identity.NewID("key"), w.Version, Save{w.Document, true}); !errors.Is(e, ErrConflict) {
		t.Fatal("closure stranded appointment", e)
	}
	if _, e = s.Cancel(ctx, a, identity.NewID("key"), booking.ID, booking.Version); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Save(ctx, a, identity.NewID("key"), w.Version, Save{w.Document, true}); e != nil {
		t.Fatal(e)
	}
	cal, e = s.Calendar(ctx, a, date)
	if e != nil || len(cal.Free) != 0 {
		t.Fatal(cal, e)
	}
	if _, e = s.Book(ctx, a, identity.NewID("key"), in); !errors.Is(e, ErrConflict) {
		t.Fatal(e)
	}
}
func TestManualLifecycleIncomeAndViews(t *testing.T) {
	s, a := fixture(t)
	w := saveWorkspace(t, s, a, true)
	c := client(t, s, a)
	ctx := context.Background()
	tomorrow := time.Now().In(Tehran).AddDate(0, 0, 1).Format("2006-01-02")
	key := identity.NewID("key")
	input := Book{ClientID: c.ID, ServiceID: w.Document.Services[0].ID, Date: tomorrow, Start: "10:00"}
	r, e := s.Book(ctx, a, key, input)
	booking := decode[Appointment](t, r, e)
	r, e = s.Book(ctx, a, key, input)
	if same := decode[Appointment](t, r, e); same.ID != booking.ID {
		t.Fatal("duplicate")
	}
	if _, e = s.Progress(ctx, a, identity.NewID("key"), booking.ID, 1, Progress{"in_progress", "0"}); !errors.Is(e, ErrStale) {
		t.Fatal("future day start", e)
	}
	if _, e = s.Move(ctx, a, identity.NewID("key"), booking.ID, 1, Move{tomorrow, "11:30"}); e != nil {
		t.Fatal(e)
	}
	// Controlled clock fixture: move the appointment to this morning to test recorded completion.
	now := time.Now().In(Tehran)
	start := time.Date(now.Year(), now.Month(), now.Day(), 9, 0, 0, 0, Tehran)
	_, e = s.DB.Exec(ctx, `UPDATE appointments SET starts_at=$2,ends_at=$3 WHERE id=$1`, booking.ID, start, start.Add(30*time.Minute))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.Progress(ctx, a, identity.NewID("key"), booking.ID, 2, Progress{"completed", "999"}); !errors.Is(e, ErrStale) {
		t.Fatal("skipped start", e)
	}
	if _, e = s.Progress(ctx, a, identity.NewID("key"), booking.ID, 2, Progress{"in_progress", "0"}); e != nil {
		t.Fatal(e)
	}
	doneKey := identity.NewID("key")
	if _, e = s.Progress(ctx, a, doneKey, booking.ID, 3, Progress{"completed", "2000000"}); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Progress(ctx, a, doneKey, booking.ID, 3, Progress{"completed", "2000000"}); e != nil {
		t.Fatal(e)
	}
	if e = s.View(ctx, w.ID, "testvisitorone"); e != nil {
		t.Fatal(e)
	}
	s.View(ctx, w.ID, "testvisitorone")
	s.View(ctx, w.ID, "testvisitortwo")
	stats, e := s.Stats(ctx, a, now.Format("2006-01-02"))
	if e != nil || stats.Income != "2000000" || stats.Completed != 1 || stats.Clients != 1 || stats.Views != 2 {
		t.Fatal(stats, e)
	}
}
func TestValidationExceptionAndClippedTime(t *testing.T) {
	d := document()
	if e := validate(d); e != nil {
		t.Fatal(e)
	}
	d.Services[0].Price = "1e3"
	if !errors.Is(validate(d), ErrInvalid) {
		t.Fatal("exponent accepted")
	}
	d = document()
	d.Week[0].Intervals = []Interval{{"09:00", "13:00"}, {"12:00", "18:00"}}
	if !errors.Is(validate(d), ErrInvalid) {
		t.Fatal("overlap accepted")
	}
	d = document()
	day, _ := parseDate("2026-09-28")
	d.Exceptions = []Exception{{"2026-09-28", []Interval{}}}
	if len(effective(d, day)) != 0 {
		t.Fatal("exception precedence")
	}
	now := day.Add(10*time.Hour + 2*time.Minute)
	got := clipFree([]Interval{{"09:00", "12:00"}, {"13:00", "18:00"}}, day, now)
	if len(got) != 2 || got[0].Start != "10:05" {
		t.Fatal(got)
	}
	if len(clipFree(got, day.AddDate(0, 0, -1), now)) != 0 {
		t.Fatal("past day availability")
	}
}

func TestArchiveKeepsHistoryAndProfileNamesStayConsistent(t *testing.T) {
	s, a := fixture(t)
	w := saveWorkspace(t, s, a, true)
	c := client(t, s, a)
	ctx := context.Background()
	date := time.Now().In(Tehran).AddDate(0, 0, 1).Format("2006-01-02")
	r, e := s.Book(ctx, a, identity.NewID("key"), Book{ClientID: c.ID, ServiceID: w.Document.Services[0].ID, Date: date, Start: "10:00"})
	_ = decode[Appointment](t, r, e)
	if _, e = s.ArchiveClient(ctx, a, identity.NewID("key"), c.ID, c.Version); e != nil {
		t.Fatal(e)
	}
	list, e := s.Clients(ctx, a, "")
	if e != nil || len(list.Items) != 1 || !list.Items[0].Archived {
		t.Fatal(list, e)
	}
	if _, e = s.Book(ctx, a, identity.NewID("key"), Book{ClientID: c.ID, ServiceID: w.Document.Services[0].ID, Date: date, Start: "11:00"}); !errors.Is(e, ErrMissing) {
		t.Fatal("archived client booked", e)
	}
	cal, e := s.Calendar(ctx, a, date)
	if e != nil || len(cal.Appointments) != 1 {
		t.Fatal("archive removed history", e)
	}
	c = list.Items[0]
	c.Archived = false
	if _, e = s.SaveClient(ctx, a, identity.NewID("key"), c); e != nil {
		t.Fatal(e)
	}
	p, e := s.Identity.Profile(ctx, identity.Session{Realm: "provider", Principal: a})
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Identity.Update(ctx, identity.Session{Realm: "provider", Principal: a}, "نام تازه", p.Version); e != nil {
		t.Fatal(e)
	}
	w, e = s.Get(ctx, a)
	if e != nil || w.Document.OwnerName != "نام تازه" {
		t.Fatal("profile name drift", e)
	}
}
