package campaign

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/sms"
	"vaghty.com/barbers/migrations"
)

func TestPersianSegmentBoundaries(t *testing.T) {
	for _, tc := range []struct {
		text string
		want int
	}{{"", 0}, {strings.Repeat("م", 70), 1}, {strings.Repeat("م", 71), 2}, {strings.Repeat("م", 134), 2}, {strings.Repeat("م", 135), 3}, {strings.Repeat("😀", 35), 1}, {strings.Repeat("😀", 36), 2}} {
		if got := Segments(tc.text); got != tc.want {
			t.Fatal(got, tc.want)
		}
	}
}

type fakeSender struct {
	mu      sync.Mutex
	calls   int
	unknown bool
	status  string
	lookups [][2]int64
}

func (f *fakeSender) Send(context.Context, int64, string, string) (Delivery, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if f.unknown {
		return Delivery{}, money.ErrUnavailable
	}
	return Delivery{ID: 123, State: "accepted"}, nil
}
func (f *fakeSender) Status(_ context.Context, local, external int64) (Delivery, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lookups = append(f.lookups, [2]int64{local, external})
	state := f.status
	if state == "" {
		state = "delivered"
	}
	return Delivery{ID: 123, State: state}, nil
}
func fixture(t *testing.T) (*Store, int64, string, []string) {
	t.Helper()
	ctx := context.Background()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL required")
	}
	db, e := pgxpool.New(ctx, dsn)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(db.Close)
	if e = migrations.Apply(ctx, db); e != nil {
		t.Fatal(e)
	}
	ident, e := identity.New(db, bytes.Repeat([]byte{8}, 32), sms.TestSender{})
	if e != nil {
		t.Fatal(e)
	}
	var actor int64
	nonce := identity.NewID("actor")
	if e = db.QueryRow(ctx, `INSERT INTO providers(public_id,phone_key,phone_cipher) VALUES($1,$2,$2) RETURNING id`, nonce, []byte(nonce)).Scan(&actor); e != nil {
		t.Fatal(e)
	}
	biz := identity.NewID("biz")
	if _, e = db.Exec(ctx, `INSERT INTO businesses(id,owner_id,document) VALUES($1,$2,'{"name":"آرایشگاه"}')`, biz, actor); e != nil {
		t.Fatal(e)
	}
	ids := []string{}
	for i := 0; i < 2; i++ {
		id := identity.NewID("cli")
		key, cipher, e := ident.ProtectContact(fmt.Sprintf("0912345600%d", i))
		if e != nil {
			t.Fatal(e)
		}
		if _, e = db.Exec(ctx, `INSERT INTO shop_clients(id,business_id,name,phone_key,phone_cipher) VALUES($1,$2,'مشتری',$3,$4)`, id, biz, key, cipher); e != nil {
			t.Fatal(e)
		}
		ids = append(ids, id)
	}
	return &Store{Money: &money.Store{DB: db, Origin: "https://example.test"}, Identity: ident, Sender: &fakeSender{}, Enabled: true}, actor, biz, ids
}
func TestConsentReservationUnsubscribeAndCrashRecovery(t *testing.T) {
	s, actor, _, ids := fixture(t)
	ctx := context.Background()
	if _, e := s.Consent(ctx, actor, identity.NewID("key"), ids[0], true, "اجازه حضوری"); e != nil {
		t.Fatal(e)
	}
	r, e := s.Save(ctx, actor, identity.NewID("key"), "", Draft{Title: "title", Message: "سلام", Clients: ids})
	if e != nil {
		t.Fatal(e)
	}
	var draft struct {
		ID      string `json:"id"`
		Version int64  `json:"version"`
	}
	if e = json.Unmarshal(r.Body, &draft); e != nil {
		t.Fatal(e)
	}
	estimate, e := s.Estimate(ctx, actor, draft.ID)
	if e != nil || estimate.Recipients != 1 || estimate.Excluded != 1 || estimate.Credits < 2 {
		t.Fatal(estimate, e)
	}
	if _, e = s.Send(ctx, actor, identity.NewID("key"), draft.ID, draft.Version, estimate.Token); e != money.ErrFunds {
		t.Fatal(e)
	}
	if _, e = s.Money.DB.Exec(ctx, `INSERT INTO sms_credit_entries(id,provider_id,available_delta,reserved_delta,kind,reference) VALUES($1,$2,100,0,'test','fixture')`, identity.NewID("credit"), actor); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Send(ctx, actor, identity.NewID("key"), draft.ID, draft.Version, estimate.Token); e != nil {
		t.Fatal(e)
	}
	var id int64
	var token string
	if e = s.Money.DB.QueryRow(ctx, `SELECT id,unsubscribe_token FROM sms_recipients WHERE campaign_id=$1`, draft.ID).Scan(&id, &token); e != nil {
		t.Fatal(e)
	}
	sender := s.Sender.(*fakeSender)
	sender.unknown = true
	if e = s.Process(ctx, id); e == nil {
		t.Fatal("expected timeout")
	}
	if e = s.Process(ctx, id); e != nil {
		t.Fatal(e)
	}
	if sender.calls != 1 {
		t.Fatal("resent uncertain SMS")
	}
	if e = s.Unsubscribe(ctx, token); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Consent(ctx, actor, identity.NewID("key"), ids[0], true, "another permission"); e != money.ErrConflict {
		t.Fatal("overrode recipient opt out", e)
	}
	summary, e := s.Summary(ctx, actor)
	if e != nil || summary.Reserved != 0 || summary.Available != 100-int64(estimate.Credits) || summary.Items[0].Delivered != 1 {
		t.Fatal(summary, e)
	}
}
func TestRevokedConsentBeforeDispatchRestoresCredits(t *testing.T) {
	s, actor, _, ids := fixture(t)
	ctx := context.Background()
	if _, e := s.Consent(ctx, actor, identity.NewID("key"), ids[0], true, "اجازه حضوری"); e != nil {
		t.Fatal(e)
	}
	r, e := s.Save(ctx, actor, identity.NewID("key"), "", Draft{Title: "test", Message: "سلام", Clients: ids[:1]})
	if e != nil {
		t.Fatal(e)
	}
	var draft struct {
		ID      string `json:"id"`
		Version int64  `json:"version"`
	}
	json.Unmarshal(r.Body, &draft)
	estimate, e := s.Estimate(ctx, actor, draft.ID)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.Money.DB.Exec(ctx, `INSERT INTO sms_credit_entries(id,provider_id,available_delta,reserved_delta,kind,reference) VALUES($1,$2,100,0,'test','fixture')`, identity.NewID("credit"), actor); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Send(ctx, actor, identity.NewID("key"), draft.ID, draft.Version, estimate.Token); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Consent(ctx, actor, identity.NewID("key"), ids[0], false, ""); e != nil {
		t.Fatal(e)
	}
	var id int64
	if e = s.Money.DB.QueryRow(ctx, `SELECT id FROM sms_recipients WHERE campaign_id=$1`, draft.ID).Scan(&id); e != nil {
		t.Fatal(e)
	}
	if e = s.Process(ctx, id); e != nil {
		t.Fatal(e)
	}
	summary, e := s.Summary(ctx, actor)
	if e != nil || summary.Available != 100 || summary.Reserved != 0 || s.Sender.(*fakeSender).calls != 0 {
		t.Fatal(summary, e)
	}
}

func queuedCampaign(t *testing.T, s *Store, actor int64, clients []string) (string, []int64, int) {
	t.Helper()
	ctx := context.Background()
	for _, client := range clients {
		if _, err := s.Consent(ctx, actor, identity.NewID("key"), client, true, "اجازه حضوری"); err != nil {
			t.Fatal(err)
		}
	}
	r, err := s.Save(ctx, actor, identity.NewID("key"), "", Draft{Title: "recovery", Message: "سلام", Clients: clients})
	if err != nil {
		t.Fatal(err)
	}
	var draft struct {
		ID      string `json:"id"`
		Version int64  `json:"version"`
	}
	if err = json.Unmarshal(r.Body, &draft); err != nil {
		t.Fatal(err)
	}
	estimate, err := s.Estimate(ctx, actor, draft.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Money.DB.Exec(ctx, `INSERT INTO sms_credit_entries(id,provider_id,available_delta,reserved_delta,kind,reference) VALUES($1,$2,100,0,'test','fixture')`, identity.NewID("credit"), actor); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Send(ctx, actor, identity.NewID("key"), draft.ID, draft.Version, estimate.Token); err != nil {
		t.Fatal(err)
	}
	rows, err := s.Money.DB.Query(ctx, `SELECT id FROM sms_recipients WHERE campaign_id=$1 ORDER BY id`, draft.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	ids := []int64{}
	for rows.Next() {
		var id int64
		if err = rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	if err = rows.Err(); err != nil {
		t.Fatal(err)
	}
	return draft.ID, ids, estimate.Credits
}

func TestAdmissionOffRecoversSubmittedAndAcceptedWithoutResending(t *testing.T) {
	s, actor, _, clients := fixture(t)
	ctx := context.Background()
	campaignID, ids, credits := queuedCampaign(t, s, actor, clients)
	sender := s.Sender.(*fakeSender)
	sender.unknown = true
	if err := s.Process(ctx, ids[0]); err == nil {
		t.Fatal("expected uncertain submission")
	}
	// Restart with admission disabled and retained credentials. Even revocation
	// cannot erase a submission that may already have reached the vendor.
	restarted := *s
	restarted.Enabled = false
	restarted.Money.SMSEnabled = false
	if _, err := restarted.Save(ctx, actor, identity.NewID("key"), "", Draft{}); err != money.ErrUnavailable {
		t.Fatal("disabled draft admitted", err)
	}
	if _, err := restarted.Send(ctx, actor, identity.NewID("key"), campaignID, 1, "unused"); err != money.ErrUnavailable {
		t.Fatal("disabled send admitted", err)
	}
	if _, err := restarted.Money.Purchase(ctx, "provider", actor, identity.NewID("key"), money.PurchaseInput{Amount: "0", Quantity: 10}); err != money.ErrUnavailable {
		t.Fatal("disabled credit purchase admitted", err)
	}
	var token string
	if err := s.Money.DB.QueryRow(ctx, `SELECT unsubscribe_token FROM sms_recipients WHERE id=$1`, ids[0]).Scan(&token); err != nil {
		t.Fatal(err)
	}
	if err := restarted.Unsubscribe(ctx, token); err != nil {
		t.Fatal(err)
	}
	sender.status = "accepted"
	if err := restarted.Process(ctx, ids[0]); err != nil {
		t.Fatal("disabled inquiry", err)
	}
	if err := restarted.Process(ctx, ids[1]); err != nil {
		t.Fatal("queued recipient should remain paused", err)
	}
	sender.status = "undelivered"
	if err := restarted.Process(ctx, ids[0]); err != nil {
		t.Fatal("late delivery inquiry", err)
	}
	if sender.calls != 1 || len(sender.lookups) != 2 || sender.lookups[0] != [2]int64{ids[0], 0} || sender.lookups[1] != [2]int64{ids[0], 123} {
		t.Fatalf("sent=%d lookups=%v", sender.calls, sender.lookups)
	}
	summary, err := restarted.Summary(ctx, actor)
	if err != nil || summary.Enabled || summary.Reserved != int64(credits/2) || summary.Available != 100-int64(credits) || summary.Items[0].Accepted != 1 || summary.Items[0].Failed != 1 || summary.Items[0].Unresolved != 1 {
		t.Fatal(summary, err)
	}
	other, err := restarted.Summary(ctx, actor+1000000)
	if err != nil || len(other.Items) != 0 || other.Available != 0 || other.Reserved != 0 {
		t.Fatal("cross-owner recovery read", other, err)
	}
}

func TestPausedRecipientRechecksConsentAfterReenable(t *testing.T) {
	s, actor, _, clients := fixture(t)
	_, ids, _ := queuedCampaign(t, s, actor, clients[:1])
	ctx := context.Background()
	s.Enabled = false
	if err := s.Process(ctx, ids[0]); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Consent(ctx, actor, identity.NewID("key"), clients[0], false, ""); err != nil {
		t.Fatal(err)
	}
	s.Enabled = true
	if err := s.Process(ctx, ids[0]); err != nil {
		t.Fatal(err)
	}
	summary, err := s.Summary(ctx, actor)
	if err != nil || summary.Available != 100 || summary.Reserved != 0 || s.Sender.(*fakeSender).calls != 0 || summary.Items[0].State != "complete" {
		t.Fatal(summary, err)
	}
}

func TestStaleAcceptedSMSAppearsInMoneyReport(t *testing.T) {
	s, actor, _, clients := fixture(t)
	_, ids, _ := queuedCampaign(t, s, actor, clients[:1])
	ctx := context.Background()
	if err := s.Process(ctx, ids[0]); err != nil {
		t.Fatal(err)
	}
	report := func() int64 {
		t.Helper()
		var body bytes.Buffer
		_ = s.Money.Report(ctx, &body)
		var out struct {
			Stale int64 `json:"stale_sms"`
		}
		if err := json.Unmarshal(body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out.Stale
	}
	before := report()
	if _, err := s.Money.DB.Exec(ctx, `UPDATE sms_recipients SET created_at=clock_timestamp()-interval '1 hour',submitted_at=clock_timestamp()-interval '1 hour',accepted_at=clock_timestamp()-interval '1 hour' WHERE id=$1`, ids[0]); err != nil {
		t.Fatal(err)
	}
	if after := report(); after != before+1 {
		t.Fatalf("stale accepted SMS disappeared from monitoring: before=%d after=%d", before, after)
	}
}

func TestConcurrentDisabledRecoveryPostsCreditsOnce(t *testing.T) {
	s, actor, _, clients := fixture(t)
	_, ids, credits := queuedCampaign(t, s, actor, clients[:1])
	ctx := context.Background()
	sender := s.Sender.(*fakeSender)
	sender.unknown = true
	if err := s.Process(ctx, ids[0]); err == nil {
		t.Fatal("expected uncertain submission")
	}
	s.Enabled = false
	second := *s
	var wg sync.WaitGroup
	errors := make(chan error, 2)
	for _, worker := range []*Store{s, &second} {
		wg.Add(1)
		go func(worker *Store) {
			defer wg.Done()
			errors <- worker.Process(ctx, ids[0])
		}(worker)
	}
	wg.Wait()
	close(errors)
	for err := range errors {
		if err != nil {
			t.Fatal(err)
		}
	}
	summary, err := s.Summary(ctx, actor)
	if err != nil || summary.Available != 100-int64(credits) || summary.Reserved != 0 || summary.Items[0].Delivered != 1 || sender.calls != 1 || len(sender.lookups) != 1 {
		t.Fatal(summary, err, sender.calls, sender.lookups)
	}
}

// A paused queue can be older than the vendor lookup window before its first
// submission. Recovery must measure from submission rather than creation.
func TestLongPausedRecipientInquiresUsingOriginalIdentity(t *testing.T) {
	s, actor, _, clients := fixture(t)
	_, ids, _ := queuedCampaign(t, s, actor, clients[:1])
	ctx := context.Background()
	if _, err := s.Money.DB.Exec(ctx, `UPDATE sms_recipients SET created_at=clock_timestamp()-interval '12 hours' WHERE id=$1`, ids[0]); err != nil {
		t.Fatal(err)
	}
	s.Enabled = false
	if err := s.Process(ctx, ids[0]); err != nil {
		t.Fatal(err)
	}
	s.Enabled = true
	sender := s.Sender.(*fakeSender)
	sender.unknown = true
	if err := s.Process(ctx, ids[0]); err == nil {
		t.Fatal("expected uncertain submission")
	}
	s.Enabled = false
	if err := s.Process(ctx, ids[0]); err != nil {
		t.Fatal(err)
	}
	var submitted time.Time
	var state string
	if err := s.Money.DB.QueryRow(ctx, `SELECT submitted_at,state FROM sms_recipients WHERE id=$1`, ids[0]).Scan(&submitted, &state); err != nil {
		t.Fatal(err)
	}
	if time.Since(submitted) > time.Minute || state != "delivered" || sender.calls != 1 || len(sender.lookups) != 1 || sender.lookups[0] != [2]int64{ids[0], 0} {
		t.Fatal("paused recipient was not recovered", state, submitted, sender.calls, sender.lookups)
	}
}

func TestDisabledWorkerSelectsInquiryWithoutPausedQueue(t *testing.T) {
	s, actor, _, clients := fixture(t)
	_, ids, _ := queuedCampaign(t, s, actor, clients)
	ctx := context.Background()
	sender := s.Sender.(*fakeSender)
	sender.unknown = true
	if err := s.Process(ctx, ids[0]); err == nil {
		t.Fatal("expected uncertain submission")
	}
	s.Enabled = false
	if _, err := s.Money.DB.Exec(ctx, `UPDATE sms_recipients SET updated_at=clock_timestamp()-interval '100 years' WHERE campaign_id=(SELECT campaign_id FROM sms_recipients WHERE id=$1)`, ids[0]); err != nil {
		t.Fatal(err)
	}
	work, err := s.pendingRecipients(ctx)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, id := range work {
		if id == ids[1] {
			t.Fatal("paused queue took an inquiry slot")
		}
		found = found || id == ids[0]
	}
	if !found {
		t.Fatal("disabled worker omitted uncertain submission", work)
	}
}

func TestDisabledUnknownInquiryPreservesCreditsAndLookupDeadline(t *testing.T) {
	s, actor, _, clients := fixture(t)
	_, ids, credits := queuedCampaign(t, s, actor, clients[:1])
	ctx := context.Background()
	sender := s.Sender.(*fakeSender)
	sender.unknown = true
	if err := s.Process(ctx, ids[0]); err == nil {
		t.Fatal("expected uncertain submission")
	}
	s.Enabled = false
	sender.status = "unknown"
	for i := 0; i < 2; i++ {
		if err := s.Process(ctx, ids[0]); err != money.ErrUnavailable {
			t.Fatal("unknown lookup became a terminal result", err)
		}
	}
	if len(sender.lookups) != 2 || sender.lookups[0] != [2]int64{ids[0], 0} || sender.lookups[1] != [2]int64{ids[0], 0} {
		t.Fatal("unknown inquiry changed its lookup identity", sender.lookups)
	}
	if _, err := s.Money.DB.Exec(ctx, `UPDATE sms_recipients SET submitted_at=clock_timestamp()-interval '12 hours' WHERE id=$1`, ids[0]); err != nil {
		t.Fatal(err)
	}
	if err := s.Process(ctx, ids[0]); err != nil {
		t.Fatal(err)
	}
	var state string
	if err := s.Money.DB.QueryRow(ctx, `SELECT state FROM sms_recipients WHERE id=$1`, ids[0]).Scan(&state); err != nil {
		t.Fatal(err)
	}
	summary, err := s.Summary(ctx, actor)
	if err != nil || state != "review" || summary.Items[0].State != "review" || summary.Available != 100-int64(credits) || summary.Reserved != int64(credits) || sender.calls != 1 || len(sender.lookups) != 2 {
		t.Fatal("lookup cutoff lost the reservation or resent SMS", state, summary, err)
	}
}
