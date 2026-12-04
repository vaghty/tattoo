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
	"vaghty.com/barbers/migrations"
)

func TestWordBoundariesAndPersianNormalization(t *testing.T) {
	key, ok := RuleKey("كَلِمَة ناپسند")
	if !ok {
		t.Fatal("valid phrase rejected")
	}
	for _, input := range []string{"این كَلِمَة ناپسند!", "این کلمة‌ناپسند", "ک ل م ة ناپسند", "این کلمة\u202e ناپسند"} {
		if !blocked(input, map[string]bool{key: true}) {
			t.Errorf("variant not blocked: %q", input)
		}
	}
	short, _ := RuleKey("بد")
	if blocked("بدن و بداهه", map[string]bool{short: true}) {
		t.Fatal("legitimate longer word matched")
	}
	yeh, _ := RuleKey("فیلتر")
	if !blocked("فِيلتر", map[string]bool{yeh: true}) {
		t.Fatal("Arabic/Persian yeh")
	}
}

func TestReviewLifecycleOnPostgres(t *testing.T) {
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
	if e = migrations.Apply(ctx, db); e != nil {
		t.Fatal(e)
	}
	s := Store{DB: db}
	actor := func(table string) int64 {
		t.Helper()
		id := identity.NewID("p")
		var n int64
		if e := db.QueryRow(ctx, fmt.Sprintf("INSERT INTO %s(public_id,phone_key,phone_cipher,name) VALUES($1,$2,$2,'') RETURNING id", table), id, []byte(id)).Scan(&n); e != nil {
			t.Fatal(e)
		}
		return n
	}
	owner, stranger, one, two := actor("providers"), actor("providers"), actor("customers"), actor("customers")
	biz := identity.NewID("b")
	var handle string
	if e = db.QueryRow(ctx, `INSERT INTO businesses(id,owner_id,document,published) VALUES($1,$2,'{}',true) RETURNING username`, biz, owner).Scan(&handle); e != nil {
		t.Fatal(e)
	}
	other := identity.NewID("b")
	var strangerHandle string
	if e = db.QueryRow(ctx, `INSERT INTO businesses(id,owner_id,document,published) VALUES($1,$2,'{}',true) RETURNING username`, other, stranger).Scan(&strangerHandle); e != nil {
		t.Fatal(e)
	}
	c := identity.NewID("client")
	if _, e = db.Exec(ctx, `INSERT INTO shop_clients(id,business_id,name,phone_key,phone_cipher) VALUES($1,$2,'Appt',$3,$3)`, c, biz, []byte(c)); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(ctx, `INSERT INTO appointments(id,business_id,client_id,customer_id,service_id,service_name,price_rial,starts_at,ends_at,status,completed_at)
   VALUES($1,$2,$3,$4,'svc','test',0,clock_timestamp()-interval '2 hours',clock_timestamp()-interval '1 hour','completed',clock_timestamp())`,
		identity.NewID("appt"), biz, c, two); e != nil {
		t.Fatal(e)
	}
	empty, e := s.Mine(ctx, handle, one)
	if e != nil || empty.Version != 1 || empty.Review != nil {
		t.Fatal(empty, e)
	}
	save := func(who, version int64, rating int, comment string) (int64, error) {
		p, e := s.Change(ctx, handle, identity.NewID("cmd"), who, version, &Input{Rating: rating, Comment: comment})
		r := struct{ Version int64 }{}
		if e == nil {
			e = json.Unmarshal(p.Body, &r)
		}
		return r.Version, e
	}
	if _, e = save(one, 1, 0, "bad star"); !errors.Is(e, ErrInvalid) {
		t.Fatal(e)
	}
	if _, e = save(one, 1, 6, "bad star"); !errors.Is(e, ErrInvalid) {
		t.Fatal(e)
	}
	key := identity.NewID("cmd")
	input := &Input{Rating: 1, Comment: "  یادداشت مشتری   "}
	first, e := s.Change(ctx, handle, key, one, 1, input)
	if e != nil {
		t.Fatal(e)
	}
	replay, e := s.Change(ctx, handle, key, one, 1, input)
	if e != nil || strings.ReplaceAll(string(replay.Body), " ", "") != strings.ReplaceAll(string(first.Body), " ", "") {
		t.Fatal(replay, e)
	}
	if _, e = save(one, 1, 4, "won't duplicate"); !errors.Is(e, ErrConflict) {
		t.Fatal(e)
	}
	if v, e := save(two, 1, 5, ""); e != nil || v != 2 {
		t.Fatal(v, e)
	}
	page, e := s.List(ctx, handle, 0, "")
	if e != nil || page.Count != 2 || page.Average != 3 || len(page.Items) != 2 {
		t.Fatal(page, e)
	}
	for _, item := range page.Items {
		if item.Version != 0 || item.State != "" || item.VerifiedBooking != (item.Rating == 5) {
			t.Fatal("public projection", item)
		}
	}
	own, e := s.Mine(ctx, handle, one)
	if e != nil || own.Review == nil || own.Review.Comment != "یادداشت مشتری" || own.Review.VerifiedBooking {
		t.Fatal(own, e)
	}
	id := own.Review.ID
	hideKey := identity.NewID("cmd")
	if _, e = s.HideComment(ctx, id, hideKey, stranger, 2, "Cross tenant denial"); !errors.Is(e, ErrMissing) {
		t.Fatal(e)
	}
	if _, e = s.HideComment(ctx, id, hideKey, owner, 1, "Stale moderation denial"); !errors.Is(e, ErrConflict) {
		t.Fatal(e)
	}
	if _, e = s.HideComment(ctx, id, hideKey, owner, 2, "Contains harmful text"); e != nil {
		t.Fatal(e)
	}
	if _, e = s.HideComment(ctx, id, hideKey, owner, 2, "Contains harmful text"); e != nil {
		t.Fatal("idempotent moderation replay", e)
	}
	page, e = s.List(ctx, handle, 0, "")
	if e != nil || page.Average != 3 || page.Count != 2 {
		t.Fatal("moderation changed stars", page, e)
	}
	for _, item := range page.Items {
		if item.ID == id && (!item.CommentHidden || item.Comment != "") {
			t.Fatal("hidden text leaked", item)
		}
	}
	if _, e = save(one, 3, 2, "نسخه تازه"); e != nil {
		t.Fatal(e)
	}
	page, e = s.List(ctx, handle, 0, "")
	if e != nil || page.Average != 3.5 {
		t.Fatal(page, e)
	}
	for _, item := range page.Items {
		if item.ID == id && (!item.CommentHidden || item.Comment != "") {
			t.Fatal("author republished hidden text", item)
		}
	}

	uniqueRule := "کلمه آزمایشی " + strings.ToLower(strings.TrimPrefix(identity.NewID("x"), "x_"))
	match, _ := RuleKey(uniqueRule)
	if _, e = db.Exec(ctx, `INSERT INTO review_blocklist(id,phrase,match_key,enabled) VALUES($1,$2,$3,true)`, identity.NewID("rule"), uniqueRule, match); e != nil {
		t.Fatal(e)
	}
	if _, e = save(one, 4, 2, strings.ReplaceAll(uniqueRule, "ک", "ك")); !errors.Is(e, ErrBlocked) {
		t.Fatal("blocked edit", e)
	}
	if _, e = save(actor("customers"), 1, 4, uniqueRule); !errors.Is(e, ErrBlocked) {
		t.Fatal("blocked create", e)
	}
	if _, e = s.Change(ctx, strangerHandle, identity.NewID("cmd"), one, 1, &Input{Rating: 1, Comment: uniqueRule}); !errors.Is(e, ErrBlocked) {
		t.Fatal("blocklist not global", e)
	}
	for range 14 {
		if _, e = save(actor("customers"), 1, 1, ""); e != nil {
			t.Fatal(e)
		}
	}
	page, e = s.List(ctx, handle, 0, "")
	if e != nil || page.Count != 16 || len(page.Items) != 12 || page.Average != 1.3125 || page.NextCursor == "" {
		t.Fatal("full aggregate", page, e)
	}
	tail, e := s.List(ctx, handle, 0, page.NextCursor)
	if e != nil || tail.Count != page.Count || tail.Average != page.Average || len(tail.Items) != 4 || tail.NextCursor != "" {
		t.Fatal("cursor", tail, e)
	}
	if _, e = s.List(ctx, strangerHandle, 0, page.NextCursor); !errors.Is(e, ErrInvalid) {
		t.Fatal("foreign cursor", e)
	}
	if _, e = db.Exec(ctx, `UPDATE businesses SET published=false WHERE id=$1`, biz); e != nil {
		t.Fatal(e)
	}
	if _, e = s.List(ctx, handle, 0, ""); !errors.Is(e, ErrMissing) {
		t.Fatal("unpublished public review", e)
	}
	if _, e = save(one, 4, 2, "can't update unpublished"); !errors.Is(e, ErrMissing) {
		t.Fatal(e)
	}
	if _, e = s.Change(ctx, handle, identity.NewID("cmd"), one, 4, nil); e != nil {
		t.Fatal("own unpublished withdrawal", e)
	}
	after, e := s.Mine(ctx, handle, one)
	if e != nil || after.Version != 5 || after.Review != nil {
		t.Fatal(after, e)
	}
	if _, e = s.Mine(ctx, handle, actor("customers")); !errors.Is(e, ErrMissing) {
		t.Fatal("unknown unpublished", e)
	}
	var auditCount int
	if e = db.QueryRow(ctx, `SELECT count(*) FROM business_review_audit WHERE review_id=$1 AND action='hide_comment'`, id).Scan(&auditCount); e != nil || auditCount != 1 {
		t.Fatal("audit replay", auditCount, e)
	}
	if _, e = db.Exec(ctx, `DELETE FROM business_review_audit WHERE review_id=$1`, id); e == nil {
		t.Fatal("mutable moderation audit")
	}

	if _, e = db.Exec(ctx, `UPDATE businesses SET published=true WHERE id=$1`, biz); e != nil {
		t.Fatal(e)
	}
	race := actor("customers")
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for range 2 {
		wg.Add(1)
		go func() { defer wg.Done(); _, e := save(race, 1, 3, "هم‌زمان"); errs <- e }()
	}
	wg.Wait()
	close(errs)
	ok, conflict := 0, 0
	for e := range errs {
		if e == nil {
			ok++
		} else if errors.Is(e, ErrConflict) {
			conflict++
		} else {
			t.Fatal(e)
		}
	}
	if ok != 1 || conflict != 1 {
		t.Fatal("lost create invariant", ok, conflict)
	}
	rate := actor("customers")
	for i := 1; i <= 12; i++ {
		if _, e = save(rate, int64(i), 3, "rate"); e != nil {
			t.Fatal("premature rate limit", i, e)
		}
	}
	if _, e = save(rate, 13, 3, "rate"); !errors.Is(e, ErrRate) {
		t.Fatal("missing actor rate limit", e)
	}
}
