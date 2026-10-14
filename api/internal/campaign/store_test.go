package campaign

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"strings"
	"testing"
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
	calls   int
	unknown bool
}

func (f *fakeSender) Send(context.Context, int64, string, string) (Delivery, error) {
	f.calls++
	if f.unknown {
		return Delivery{}, money.ErrUnavailable
	}
	return Delivery{ID: 123, State: "accepted"}, nil
}
func (f *fakeSender) Status(context.Context, int64, int64) (Delivery, error) {
	return Delivery{ID: 123, State: "delivered"}, nil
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
