package reviews

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/migrations"
)

func TestDiscussionIndependentAndScopedOnPostgres(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("real PostgreSQL requires TEST_DATABASE_URL")
	}
	if !strings.Contains(dsn, "barbers_test") {
		t.Fatal("isolated test database required")
	}
	ctx := context.Background()
	db, e := pgxpool.New(ctx, dsn)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e := migrations.Apply(ctx, db); e != nil {
		t.Fatal(e)
	}
	s := Store{DB: db}
	actor := func(realm, table string) ReplyActor {
		t.Helper()
		id := identity.NewID("p")
		var n int64
		if e := db.QueryRow(ctx, fmt.Sprintf("INSERT INTO %s(public_id,phone_key,phone_cipher,name) VALUES($1,$2,$2,'') RETURNING id", table), id, []byte(id)).Scan(&n); e != nil {
			t.Fatal(e)
		}
		return ReplyActor{Realm: realm, ID: n}
	}
	owner, other, one, two, spam := actor("provider", "providers"), actor("provider", "providers"), actor("customer", "customers"), actor("customer", "customers"), actor("customer", "customers")
	business := func(who ReplyActor) (id, handle string) {
		t.Helper()
		id = identity.NewID("b")
		if e := db.QueryRow(ctx, `INSERT INTO businesses(id,owner_id,document,published) VALUES($1,$2,'{}',true) RETURNING username`, id, who.ID).Scan(&handle); e != nil {
			t.Fatal(e)
		}
		return
	}
	biz, handle := business(owner)
	_, second := business(other)
	client := identity.NewID("client")
	if _, e := db.Exec(ctx, `INSERT INTO shop_clients(id,business_id,name,phone_key,phone_cipher) VALUES($1,$2,'Appointment test',$3,$3)`, client, biz, []byte(client)); e != nil {
		t.Fatal(e)
	}
	if _, e := db.Exec(ctx, `INSERT INTO appointments(id,business_id,client_id,customer_id,service_id,service_name,price_rial,starts_at,ends_at,status,completed_at)
   VALUES($1,$2,$3,$4,'svc','test',0,clock_timestamp()-interval '2 hours',clock_timestamp()-interval '1 hour','completed',clock_timestamp())`,
		identity.NewID("apt"), biz, client, two.ID); e != nil {
		t.Fatal(e)
	}

	value := func(raw postgres.Result, e error) ReplyResult {
		t.Helper()
		var result ReplyResult
		if e != nil {
			t.Fatal(e)
		}
		if raw.Status != 200 {
			t.Fatal(raw)
		}
		if e := json.Unmarshal(raw.Body, &result); e != nil || result.ID == "" || result.Version < 1 {
			t.Fatal(result, e)
		}
		return result
	}
	root := func(h string, a ReplyActor, body string) ReplyResult {
		t.Helper()
		return value(s.ChangeComment(ctx, h, "", "create", identity.NewID("cmd"), a, 0, body, ""))
	}
	answer := func(h string, a ReplyActor, r ReplyResult, text, parent string) ReplyResult {
		t.Helper()
		return value(s.ChangeReply(ctx, h, r.ID, "", "create", identity.NewID("cmd"), a, 0, ReplyInput{Comment: text, ReplyToID: parent}, ""))
	}
	want := func(e, errorWant error) {
		t.Helper()
		if !errors.Is(e, errorWant) {
			t.Fatalf("got %v, want %v", e, errorWant)
		}
	}
	a, b := root(handle, one, "کامنت بدون امتیاز"), root(handle, one, "کامنت دوم مستقل")
	visit := root(handle, two, "مشتری دارای نوبت")
	out, e := s.Comments(ctx, handle, "", ReplyActor{})
	if e != nil || out.Count != 3 || len(out.Items) != 3 {
		t.Fatal(out, e)
	}
	for _, it := range out.Items {
		if it.VerifiedBooking != (it.ID == visit.ID) || it.Version != 0 || it.Mine {
			t.Fatal(it)
		}
	}
	rating, e := s.List(ctx, handle, 0, "")
	if e != nil || rating.Count != 0 {
		t.Fatal(rating, e)
	}
	if _, e := s.Change(ctx, handle, identity.NewID("cmd"), one.ID, 1, &Input{Rating: 5}); e != nil {
		t.Fatal(e)
	}
	reply := answer(handle, two, a, "پاسخ مشتری", "")
	official := answer("", owner, a, "<b>پاسخ رسمی</b>", reply.ID)
	_, e = s.Thread(ctx, second, a.ID, "", ReplyActor{})
	want(e, ErrMissing)
	_, e = s.Thread(ctx, "", a.ID, "", other)
	want(e, ErrMissing)
	_, e = s.ChangeReply(ctx, "", a.ID, "", "create", identity.NewID("cmd"), other, 0, ReplyInput{Comment: "wrong owner"}, "")
	want(e, ErrMissing)
	_, e = s.ChangeReply(ctx, handle, b.ID, "", "create", identity.NewID("cmd"), one, 0, ReplyInput{Comment: "wrong thread", ReplyToID: reply.ID}, "")
	want(e, ErrMissing)
	_, e = s.ChangeReply(ctx, handle, a.ID, reply.ID, "edit", identity.NewID("cmd"), one, 1, ReplyInput{Comment: "wrong author"}, "")
	want(e, ErrMissing)
	_, e = s.ChangeComment(ctx, handle, a.ID, "delete", identity.NewID("cmd"), two, 1, "", "")
	want(e, ErrMissing)

	phrase := "واژه‌غیرمجاز" + strings.ToLower(identity.NewID("w")[2:])
	ruleKey, ok := RuleKey(phrase)
	if !ok {
		t.Fatal(phrase)
	}
	if _, e := db.Exec(ctx, `INSERT INTO review_blocklist(id,phrase,match_key,enabled) VALUES($1,$2,$3,true)`, identity.NewID("rbl"), phrase, ruleKey); e != nil {
		t.Fatal(e)
	}
	variant := strings.ReplaceAll(phrase, "غی", "غِي")
	_, e = s.ChangeComment(ctx, handle, "", "create", identity.NewID("cmd"), one, 0, variant, "")
	want(e, ErrBlocked)
	_, e = s.ChangeComment(ctx, handle, a.ID, "edit", identity.NewID("cmd"), one, 1, variant, "")
	want(e, ErrBlocked)
	_, e = s.ChangeReply(ctx, handle, a.ID, "", "create", identity.NewID("cmd"), two, 0, ReplyInput{Comment: variant}, "")
	want(e, ErrBlocked)
	_, e = s.ChangeReply(ctx, "", a.ID, official.ID, "edit", identity.NewID("cmd"), owner, 1, ReplyInput{Comment: variant}, "")
	want(e, ErrBlocked)

	shared := identity.NewID("cmd")
	var wg sync.WaitGroup
	type replyResult struct {
		raw postgres.Result
		e   error
	}
	replayed := make(chan replyResult, 5)
	for range 5 {
		wg.Go(func() {
			raw, e := s.ChangeReply(ctx, handle, a.ID, "", "create", shared, one, 0, ReplyInput{Comment: "پاسخ تکراری", ReplyToID: official.ID}, "")
			replayed <- replyResult{raw, e}
		})
	}
	wg.Wait()
	close(replayed)
	var replay ReplyResult
	for result := range replayed {
		x := value(result.raw, result.e)
		if replay.ID != "" && replay != x {
			t.Fatal(replay, x)
		}
		replay = x
	}
	_, e = s.ChangeReply(ctx, handle, a.ID, "", "create", shared, one, 0, ReplyInput{Comment: "متن متفاوت"}, "")
	want(e, postgres.ErrKeyReused)
	before, e := s.Thread(ctx, handle, a.ID, "", ReplyActor{})
	if e != nil || before.Count != 3 || len(before.Items) != 3 || before.Items[1].Role != "provider" || before.Items[1].ReplyToRole != "customer" || before.Items[1].Comment != "<b>پاسخ رسمی</b>" {
		t.Fatal(before, e)
	}
	for _, item := range before.Items {
		if item.Mine || item.Version != 0 {
			t.Fatal(item)
		}
	}

	changed := value(s.ChangeReply(ctx, "", a.ID, reply.ID, "hide", identity.NewID("cmd"), owner, 1, ReplyInput{}, "دلیل ثبت شده برای پنهان‌سازی"))
	if changed.Version != 2 {
		t.Fatal(changed)
	}
	_, e = s.ChangeReply(ctx, "", a.ID, reply.ID, "hide", identity.NewID("cmd"), owner, 1, ReplyInput{}, "دلیل ثبت شده برای پنهان‌سازی")
	want(e, ErrConflict)
	_, e = s.ChangeReply(ctx, handle, a.ID, "", "create", identity.NewID("cmd"), one, 0, ReplyInput{Comment: "روی متن پنهان", ReplyToID: reply.ID}, "")
	want(e, ErrConflict)
	deleted := value(s.ChangeReply(ctx, "", a.ID, official.ID, "delete", identity.NewID("cmd"), owner, 1, ReplyInput{}, ""))
	if deleted.Version != 2 {
		t.Fatal(deleted)
	}
	for range threadPageSize {
		answer(handle, spam, a, "متن صفحه بندی", "")
	}
	first, e := s.Thread(ctx, handle, a.ID, "", ReplyActor{})
	if e != nil || first.Count != threadPageSize+1 || len(first.Items) != threadPageSize || first.NextCursor == "" {
		t.Fatal(first, e)
	}
	last, e := s.Thread(ctx, handle, a.ID, first.NextCursor, ReplyActor{})
	if e != nil || len(last.Items) != 3 || last.NextCursor != "" || last.Items[1].ID != official.ID || last.Items[1].State != "deleted" || last.Items[1].Comment != "" || last.Items[2].State != "hidden" || last.Items[2].Comment != "" {
		t.Fatal(last, e)
	}
	_, e = s.Thread(ctx, handle, b.ID, first.NextCursor, ReplyActor{})
	want(e, ErrInvalid)

	if hide := value(s.ChangeComment(ctx, "", a.ID, "hide", identity.NewID("cmd"), owner, 1, "", "دلیل معتبر پنهان کردن کامنت")); hide.Version != 2 {
		t.Fatal(hide)
	}
	_, e = s.Thread(ctx, handle, a.ID, "", ReplyActor{})
	want(e, ErrMissing)
	_, e = s.ChangeReply(ctx, handle, a.ID, "", "create", shared, one, 0, ReplyInput{Comment: "پاسخ تکراری", ReplyToID: official.ID}, "")
	want(e, ErrMissing)
	out, e = s.Comments(ctx, handle, "", ReplyActor{})
	if e != nil || out.Count != 2 || len(out.Items) != 2 {
		t.Fatal(out, e)
	}
	out, e = s.Comments(ctx, handle, "", one)
	if e != nil || out.Count != 2 || len(out.Items) != 3 || out.Items[2].State != "hidden" || !out.Items[2].Mine {
		t.Fatal(out, e)
	}
	rating, e = s.List(ctx, handle, 0, "")
	if e != nil || rating.Count != 1 || rating.Average != 5 {
		t.Fatal(rating, e)
	}
	var audits int
	if e := db.QueryRow(ctx, `SELECT count(*) FROM business_review_discussion_audit WHERE comment_id=$1 AND action='hide' AND length(reason)>0`, a.ID).Scan(&audits); e != nil || audits != 2 {
		t.Fatal(audits, e)
	}
	if _, e := db.Exec(ctx, `UPDATE business_review_discussion_audit SET reason='rewritten' WHERE comment_id=$1`, a.ID); e == nil {
		t.Fatal("audit changed")
	}

	// All mutations (roots and replies) share one per-principal rate budget.
	for i := threadPageSize; i < 24; i++ {
		root(second, spam, "متن شمارش شده")
	}
	_, e = s.ChangeComment(ctx, second, "", "create", identity.NewID("cmd"), spam, 0, "خارج محدودیت", "")
	want(e, ErrRate)
	if _, e := db.Exec(ctx, `UPDATE businesses SET published=false WHERE id=$1`, biz); e != nil {
		t.Fatal(e)
	}
	_, e = s.ChangeComment(ctx, handle, b.ID, "edit", identity.NewID("cmd"), one, 1, "متن بعد از لغو انتشار", "")
	want(e, ErrMissing)
	if removed := value(s.ChangeComment(ctx, handle, b.ID, "delete", identity.NewID("cmd"), one, 1, "", "")); removed.Version != 2 {
		t.Fatal(removed)
	}
}
