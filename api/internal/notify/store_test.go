package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/sms"
	"vaghty.com/barbers/migrations"
)

func fixture(t *testing.T) (*Store, string, int64) {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("isolated PostgreSQL required")
	}
	db, e := pgxpool.New(context.Background(), dsn)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(db.Close)
	ctx := context.Background()
	if e = migrations.Apply(ctx, db); e != nil {
		t.Fatal(e)
	}
	ident, e := identity.New(db, bytes.Repeat([]byte{42}, 32), sms.TestSender{})
	if e != nil {
		t.Fatal(e)
	}
	_, pc, e := ident.ProtectContact("09123456001")
	if e != nil {
		t.Fatal(e)
	}
	var provider int64
	nonce := identity.NewID("p")
	if e = db.QueryRow(ctx, `INSERT INTO providers(public_id,phone_key,phone_cipher) VALUES($1,$2,$3) RETURNING id`, nonce, []byte(nonce), pc).Scan(&provider); e != nil {
		t.Fatal(e)
	}
	biz := identity.NewID("b")
	if _, e = db.Exec(ctx, `INSERT INTO businesses(id,owner_id,document) VALUES($1,$2,'{"name":"آرایشگاه"}')`, biz, provider); e != nil {
		t.Fatal(e)
	}
	key, cc, e := ident.ProtectContact("09123456002")
	if e != nil {
		t.Fatal(e)
	}
	client := identity.NewID("c")
	if _, e = db.Exec(ctx, `INSERT INTO shop_clients(id,business_id,name,phone_key,phone_cipher) VALUES($1,$2,'مشتری',$3,$4)`, client, biz, key, cc); e != nil {
		t.Fatal(e)
	}
	id := identity.NewID("a")
	if _, e = db.Exec(ctx, `INSERT INTO appointments(id,business_id,client_id,service_id,service_name,price_rial,starts_at,ends_at,status) VALUES($1,$2,$3,'s','کوتاهی',1000000,clock_timestamp()+interval '2 days',clock_timestamp()+interval '2 days 30 minutes','confirmed')`, id, biz, client); e != nil {
		t.Fatal(e)
	}
	return &Store{Money: &money.Store{DB: db}, Identity: ident}, id, provider
}
func TestPersianDates(t *testing.T) {
	for _, x := range []struct{ g, w string }{{"2026-10-21T09:00:00+03:30", "1405/07/29 ساعت 09:00"}, {"2024-03-20T12:00:00+03:30", "1403/01/01 ساعت 12:00"}} {
		d, _ := time.Parse(time.RFC3339, x.g)
		if got := date(d); got != x.w {
			t.Fatal(got, x.w)
		}
	}
}
func TestPaymentSharesReciprocalContactsAndEncryptsBodies(t *testing.T) {
	s, id, provider := fixture(t)
	ctx := context.Background()
	_, public, e := s.Identity.ProtectContact("09123456003")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.Money.DB.Exec(ctx, `INSERT INTO sms_contacts(provider_id,phone_cipher) VALUES($1,$2)`, provider, public); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Money.DB.Exec(ctx, `UPDATE appointments SET online_rial=300000,payment_mode='wallet',payment_status='paid',version=version+1 WHERE id=$1`, id); e != nil {
		t.Fatal(e)
	}
	rows, e := s.Money.DB.Query(ctx, `SELECT id FROM sms_notification_events WHERE appointment_id=$1 ORDER BY id`, id)
	if e != nil {
		t.Fatal(e)
	}
	ids := []int64{}
	for rows.Next() {
		var eid int64
		_ = rows.Scan(&eid)
		ids = append(ids, eid)
	}
	rows.Close()
	for _, eid := range ids {
		if e = s.Expand(ctx, eid); e != nil {
			t.Fatal(e)
		}
		if e = s.Expand(ctx, eid); e != nil {
			t.Fatal(e)
		}
	}
	rows, e = s.Money.DB.Query(ctx, `SELECT n.event_id,n.role,n.body_cipher,e.kind FROM sms_notices n JOIN sms_notification_events e ON e.id=n.event_id WHERE e.appointment_id=$1`, id)
	if e != nil {
		t.Fatal(e)
	}
	defer rows.Close()
	payments := 0
	for rows.Next() {
		var eid int64
		var role, kind string
		var body []byte
		if e = rows.Scan(&eid, &role, &body, &kind); e != nil {
			t.Fatal(e)
		}
		text, e := s.Identity.ReadSMS(fmt.Sprintf("event:%d:%s", eid, role), body)
		if e != nil {
			t.Fatal(e)
		}
		if bytes.Contains(body, []byte("09123456")) {
			t.Fatal("plaintext contact in body")
		}
		if kind == "payment" {
			payments++
			want := "+989123456003"
			if role == "provider" {
				want = "+989123456002"
			}
			if !strings.Contains(text, want) || strings.Contains(text, "+989123456001") {
				t.Fatal("incorrect contact release", role)
			}
		}
	}
	if payments != 2 {
		t.Fatal("both payment roles required", payments)
	}
}
func TestCancellationSuppressesObsoleteConfirmation(t *testing.T) {
	s, id, _ := fixture(t)
	ctx := context.Background()
	if _, e := s.Money.DB.Exec(ctx, `UPDATE appointments SET status='cancelled',version=version+1 WHERE id=$1`, id); e != nil {
		t.Fatal(e)
	}
	rows, e := s.Money.DB.Query(ctx, `SELECT id FROM sms_notification_events WHERE appointment_id=$1`, id)
	if e != nil {
		t.Fatal(e)
	}
	ids := []int64{}
	for rows.Next() {
		var id int64
		_ = rows.Scan(&id)
		ids = append(ids, id)
	}
	rows.Close()
	for _, i := range ids {
		if e = s.Expand(ctx, i); e != nil {
			t.Fatal(e)
		}
	}
	var count int
	if e = s.Money.DB.QueryRow(ctx, `SELECT count(*) FROM sms_notices n JOIN sms_notification_events e ON e.id=n.event_id WHERE e.appointment_id=$1`, id).Scan(&count); e != nil || count != 2 {
		t.Fatal(count, e)
	}
}

func TestConfirmationAndPaymentCombineOnceInSameTransaction(t *testing.T) {
	s, id, _ := fixture(t)
	ctx := context.Background()
	if _, e := s.Money.DB.Exec(ctx, `DELETE FROM sms_notification_events WHERE appointment_id=$1`, id); e != nil {
		t.Fatal(e)
	}
	// A real checkout starts held; exercise the same committed transition shape.
	tx, e := s.Money.DB.Begin(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = tx.Exec(ctx, `UPDATE appointments SET status='held',hold_expires_at=clock_timestamp()+interval '5 minutes',payment_mode='wallet',online_rial=250000 WHERE id=$1`, id); e != nil {
		t.Fatal(e)
	}
	if _, e = tx.Exec(ctx, `UPDATE appointments SET status='confirmed',hold_expires_at=NULL,version=version+1 WHERE id=$1`, id); e != nil {
		t.Fatal(e)
	}
	if e = tx.Commit(ctx); e != nil {
		t.Fatal(e)
	}
	rows, e := s.Money.DB.Query(ctx, `SELECT id FROM sms_notification_events WHERE appointment_id=$1 ORDER BY id`, id)
	if e != nil {
		t.Fatal(e)
	}
	ids := []int64{}
	for rows.Next() {
		var v int64
		_ = rows.Scan(&v)
		ids = append(ids, v)
	}
	rows.Close()
	for _, v := range ids {
		if e = s.Expand(ctx, v); e != nil {
			t.Fatal(e)
		}
	}
	var count int
	if e = s.Money.DB.QueryRow(ctx, `SELECT count(*) FROM sms_notices n JOIN sms_notification_events e ON e.id=n.event_id WHERE e.appointment_id=$1`, id).Scan(&count); e != nil || count != 2 {
		t.Fatal(count, e)
	}
}

type mockHTTP func(*http.Request) (*http.Response, error)

func (f mockHTTP) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestRescheduleBatchSuppressesOldUnsentConfirmation(t *testing.T) {
	s, id, _ := fixture(t)
	ctx := context.Background()
	if _, e := s.Money.DB.Exec(ctx, `UPDATE appointments SET starts_at=starts_at+interval '1 hour',ends_at=ends_at+interval '1 hour',version=version+1 WHERE id=$1`, id); e != nil {
		t.Fatal(e)
	}
	rows, e := s.Money.DB.Query(ctx, `SELECT id FROM sms_notification_events WHERE appointment_id=$1 ORDER BY id`, id)
	if e != nil {
		t.Fatal(e)
	}
	eventIDs := []int64{}
	for rows.Next() {
		var v int64
		_ = rows.Scan(&v)
		eventIDs = append(eventIDs, v)
	}
	rows.Close()
	for _, v := range eventIDs {
		if e = s.Expand(ctx, v); e != nil {
			t.Fatal(e)
		}
	}
	ids := []int64{}
	rows, e = s.Money.DB.Query(ctx, `SELECT n.id FROM sms_notices n JOIN sms_notification_events e ON e.id=n.event_id WHERE e.appointment_id=$1`, id)
	if e != nil {
		t.Fatal(e)
	}
	for rows.Next() {
		var v int64
		_ = rows.Scan(&v)
		ids = append(ids, v)
	}
	rows.Close()
	calls := 0
	s.Enabled = true
	s.Transport = sms.Transport{Key: "notify-fixture", Purpose: "transactional", HTTP: &http.Client{Transport: mockHTTP(func(r *http.Request) (*http.Response, error) {
		calls++
		if !strings.HasSuffix(r.URL.Path, "/sms/send.json") {
			t.Fatal("unexpected transactional endpoint")
		}
		_ = r.ParseForm()
		if !strings.Contains(r.Form.Get("message"), "زمان نوبت تغییر کرد") {
			t.Fatal("stale confirmation reached vendor")
		}
		phones := strings.Split(r.Form.Get("receptor"), ",")
		locals := strings.Split(r.Form.Get("localid"), ",")
		if len(phones) != 1 || len(locals) != 1 {
			t.Fatal("vendor fixture received mismatched recipients and identities")
		}
		entries := []map[string]any{}
		for i, phone := range phones {
			local, _ := strconv.ParseInt(locals[i], 10, 64)
			entries = append(entries, map[string]any{"messageid": local + 3000000, "receptor": phone, "status": 1, "cost": 300})
		}
		body, _ := json.Marshal(map[string]any{"return": map[string]any{"status": 200}, "entries": entries})
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(body))}, nil
	})}}
	if e = s.Batch(ctx, ids); e != nil {
		t.Fatal(e)
	}
	var suppressed, accepted int
	if e = s.Money.DB.QueryRow(ctx, `SELECT count(*) FILTER(WHERE n.state='suppressed'),count(*) FILTER(WHERE n.state='accepted') FROM sms_notices n JOIN sms_notification_events e ON e.id=n.event_id WHERE e.appointment_id=$1`, id).Scan(&suppressed, &accepted); e != nil || suppressed != 2 || accepted != 2 || calls != 2 {
		t.Fatal(suppressed, accepted, calls, e)
	}
}

func TestBookingDynamicDeliveries(t *testing.T) {
	s, booking, owner := fixture(t)
	ctx := context.Background()
	s.Enabled, s.BookingOnly = true, true
	s.Money.Origin = "https://vaghty.com"
	_, public, err := s.Identity.ProtectContact("09123456003")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Money.DB.Exec(ctx, "INSERT INTO sms_contacts(provider_id,phone_cipher) VALUES($1,$2)", owner, public); err != nil {
		t.Fatal(err)
	}
	var event int64
	if err = s.Money.DB.QueryRow(ctx, "SELECT id FROM sms_notification_events WHERE appointment_id=$1 AND kind='confirmed'", booking).Scan(&event); err != nil {
		t.Fatal(err)
	}
	if err = s.Expand(ctx, event); err != nil {
		t.Fatal(err)
	}
	var ids []int64
	if err = s.Money.DB.QueryRow(ctx, "SELECT array_agg(id) FROM sms_notices WHERE event_id=$1", event).Scan(&ids); err != nil {
		t.Fatal(err)
	}
	seen := map[string]int{}
	s.Transport = sms.Transport{HTTP: &http.Client{Transport: mockHTTP(func(r *http.Request) (*http.Response, error) {
		if !strings.HasSuffix(r.URL.Path, "/sms/send.json") {
			t.Fatal("non-OTP request used wrong endpoint", r.URL.Path)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		receptor := r.Form.Get("receptor")
		role := map[string]string{"09123456002": "customer", "09123456001": "provider"}[receptor]
		body := r.Form.Get("message")
		if role == "" || r.Form.Get("localid") == "" || r.Form.Has("token") || r.Form.Has("template") || r.Form.Has("sender") || !strings.Contains(body, s.Money.Origin+"/booking/?realm="+role+"&id="+booking) || !strings.Contains(body, "ساعت") || strings.Contains(body, "0912") || strings.Contains(body, "+989") || strings.Contains(body, "کوتاهی") {
			t.Fatal("unsafe or incomplete operational SMS", role)
		}
		seen[role]++
		response := fmt.Sprintf(`{"return":{"status":200},"entries":[{"messageid":%d,"status":1,"receptor":%q}]}`, 100+len(seen), receptor)
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(response))}, nil
	})}}
	for i := 0; i < 2; i++ {
		if err = s.Batch(ctx, ids); err != nil {
			t.Fatal(err)
		}
	}
	if seen["provider"] != 1 || seen["customer"] != 1 {
		t.Fatal(seen)
	}
}

func TestReminderWindows(t *testing.T) {
	s, booking, _ := fixture(t)
	ctx := context.Background()
	var event int64
	db := s.Money.DB
	if err := db.QueryRow(ctx, "SELECT id FROM sms_notification_events WHERE appointment_id=$1 AND kind='confirmed'", booking).Scan(&event); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := s.Expand(ctx, event); err != nil {
			t.Fatal(err)
		}
	}
	var n int
	if err := db.QueryRow(ctx, "SELECT count(*) FROM sms_notification_events WHERE appointment_id=$1 AND kind='reminder' AND due_at>now() AND state='pending'", booking).Scan(&n); err != nil || n != 2 {
		t.Fatal(n, err)
	}
	if _, err := db.Exec(ctx, "UPDATE appointments SET status='cancelled',version=version+1 WHERE id=$1", booking); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, "SELECT count(*) FROM sms_notification_events WHERE appointment_id=$1 AND kind='reminder' AND state='pending'", booking).Scan(&n); err != nil || n != 0 {
		t.Fatal(n, err)
	}
}

func TestConfirmationLossUsesInquiryAndHonorsLateBlock(t *testing.T) {
	s, booking, _ := fixture(t)
	ctx := context.Background()
	db := s.Money.DB
	s.Enabled = true
	var event, customer, provider int64
	if err := db.QueryRow(ctx, "SELECT id FROM sms_notification_events WHERE appointment_id=$1 AND kind='confirmed'", booking).Scan(&event); err != nil {
		t.Fatal(err)
	}
	if err := s.Expand(ctx, event); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, "SELECT max(id) FILTER(WHERE role='customer'),max(id) FILTER(WHERE role='provider') FROM sms_notices WHERE event_id=$1", event).Scan(&customer, &provider); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "INSERT INTO sms_blocks(phone_key,source) SELECT phone_key,'fixture' FROM sms_notices WHERE id=$1", provider); err != nil {
		t.Fatal(err)
	}
	defer db.Exec(ctx, "DELETE FROM sms_blocks WHERE source='fixture' AND phone_key=(SELECT phone_key FROM sms_notices WHERE id=$1)", provider)
	sends, inquiries := 0, 0
	s.Transport = sms.Transport{Purpose: "transactional", HTTP: &http.Client{Transport: mockHTTP(func(r *http.Request) (*http.Response, error) {
		_ = r.ParseForm()
		if r.Form.Get("localid") != strconv.FormatInt(customer, 10) {
			t.Error("wrong recipient or local ID")
		}
		if strings.HasSuffix(r.URL.Path, "/sms/send.json") {
			sends++
			return nil, io.ErrUnexpectedEOF
		}
		if !strings.HasSuffix(r.URL.Path, "/sms/statuslocalmessageid.json") {
			t.Fatal("unexpected inquiry")
		}
		inquiries++
		body := fmt.Sprintf(`{"return":{"status":200},"entries":[{"messageid":%d,"localid":%d,"status":10}]}`, 927456+customer, customer)
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}}
	ids := []int64{customer, provider}
	if err := s.Batch(ctx, ids); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "UPDATE sms_notices SET submitted_at=now()-interval '2 minutes' WHERE id=$1", customer); err != nil {
		t.Fatal(err)
	}
	if err := s.Recover(ctx, ids); err != nil {
		t.Fatal(err)
	}
	if err := s.Batch(ctx, ids); err != nil {
		t.Fatal(err)
	}
	var a, b string
	if err := db.QueryRow(ctx, "SELECT (SELECT state FROM sms_notices WHERE id=$1),(SELECT state FROM sms_notices WHERE id=$2)", customer, provider).Scan(&a, &b); err != nil || a != "delivered" || b != "suppressed" || sends != 1 || inquiries != 1 {
		t.Fatal(a, b, sends, inquiries, err)
	}
}

func TestLegacyBodyQuarantineAndRetryBudget(t *testing.T) {
	s, booking, _ := fixture(t)
	ctx := context.Background()
	db := s.Money.DB
	s.Enabled = true
	s.Transport = sms.Transport{Purpose: "transactional", HTTP: &http.Client{Transport: mockHTTP(func(r *http.Request) (*http.Response, error) {
		t.Fatal("quarantined notice reached transport")
		return nil, io.ErrUnexpectedEOF
	})}}
	var event int64
	if err := db.QueryRow(ctx, "SELECT id FROM sms_notification_events WHERE appointment_id=$1 AND kind='confirmed'", booking).Scan(&event); err != nil {
		t.Fatal(err)
	}
	if err := s.Expand(ctx, event); err != nil {
		t.Fatal(err)
	}
	var ids []int64
	if err := db.QueryRow(ctx, "SELECT array_agg(id) FROM sms_notices WHERE event_id=$1 AND renderer_version=2", event).Scan(&ids); err != nil || len(ids) != 2 {
		t.Fatal(err, ids)
	}
	if _, err := db.Exec(ctx, "UPDATE sms_notices SET renderer_version=NULL WHERE id=$1", ids[0]); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "UPDATE sms_notices SET attempts=6 WHERE id=$1", ids[1]); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := s.Batch(ctx, ids); err != nil {
			t.Fatal(err)
		}
	}
	var count int
	if err := db.QueryRow(ctx, "SELECT count(*) FROM sms_notices WHERE event_id=$1 AND state='review' AND submitted_at IS NULL AND body_cipher IS NOT NULL", event).Scan(&count); err != nil || count != 2 {
		t.Fatal(err, count)
	}
}
