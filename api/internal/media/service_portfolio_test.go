package media

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/migrations"
)

func TestServicePortfolioProjectionOwnershipAndConcurrentUpdates(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("needs TEST_DATABASE_URL")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = migrations.Apply(ctx, db); err != nil {
		t.Fatal(err)
	}
	store := Store{DB: db}
	owner := func() (int64, string) {
		id, biz := identity.NewID("prv"), identity.NewID("biz")
		var a int64
		if e := db.QueryRow(ctx, `INSERT INTO providers(public_id,phone_key,phone_cipher) VALUES($1,$2,$2) RETURNING id`, id, []byte(id)).Scan(&a); e != nil {
			t.Fatal(e)
		}
		if _, e := db.Exec(ctx, `INSERT INTO businesses(id,owner_id,document) VALUES($1,$2,'{"services":[{"id":"hair","archived":false},{"id":"beard","archived":false},{"id":"inactive","archived":true}]}')`, biz, a); e != nil {
			t.Fatal(e)
		}
		return a, biz
	}
	a, biz := owner()
	other, _ := owner()
	create := func(actor int64, kind string, serviceIDs ...string) Content {
		t.Helper()
		upload, e := store.Upload(ctx, actor, identity.NewID("up"), fixtureImage())
		if e != nil {
			t.Fatal(e)
		}
		var asset Asset
		if e = json.Unmarshal(upload.Body, &asset); e != nil {
			t.Fatal(e)
		}
		created, e := store.Create(ctx, actor, identity.NewID("new"), Create{MediaID: asset.ID, Kind: kind, Caption: "نمونه", ServiceIDs: serviceIDs})
		if e != nil {
			t.Fatal(e)
		}
		var post Content
		if e = json.Unmarshal(created.Body, &post); e != nil {
			t.Fatal(e)
		}
		return post
	}
	public := func() Feed {
		t.Helper()
		feed, e := store.Feed(ctx, 0, biz)
		if e != nil {
			t.Fatal(e)
		}
		return feed
	}
	gallery := func(service string) ServicePortfolio {
		t.Helper()
		g, e := store.ServicePortfolio(ctx, a, service)
		if e != nil {
			t.Fatal(e)
		}
		return g
	}
	publicGallery := func(feed Feed, service string) ServicePortfolio {
		for _, g := range feed.ServicePortfolios {
			if g.ServiceID == service {
				return g
			}
		}
		return ServicePortfolio{}
	}
	ownerPost := func(id string) Content {
		t.Helper()
		feed, e := store.Feed(ctx, a, "")
		if e != nil {
			t.Fatal(e)
		}
		for _, post := range feed.Items {
			if post.ID == id {
				return post
			}
		}
		t.Fatalf("post %s not found", id)
		return Content{}
	}
	patch := func(actor int64, key, id string, v int64, ids []string, cover string) error {
		_, e := store.SetServicePortfolio(ctx, actor, "portfolio-"+key, id, v, ServicePortfolioEdit{PostIDs: ids, CoverPostID: cover})
		return e
	}

	if empty := gallery("hair"); empty.Version != 1 || empty.PostIDs == nil || len(empty.PostIDs) != 0 {
		t.Fatal(empty)
	}
	first := create(a, "post", "hair", "beard")
	second := create(a, "post", "hair")
	third := create(a, "post")
	story := create(a, "story")
	foreign := create(other, "post")
	if _, e := store.Feed(ctx, 0, biz); !errors.Is(e, ErrMissing) {
		t.Fatal("unpublished public feed", e)
	}
	if _, e := store.File(ctx, 0, first.MediaID); !errors.Is(e, ErrMissing) {
		t.Fatal("unpublished media", e)
	}
	if _, e := store.Create(ctx, a, "story-associated", Create{MediaID: story.MediaID, Kind: "story", ServiceIDs: []string{"hair"}}); !errors.Is(e, ErrPortfolioSelection) {
		t.Fatal("story association", e)
	}
	if e := patch(a, "foreign", "hair", gallery("hair").Version, []string{foreign.ID}, ""); !errors.Is(e, ErrMissing) {
		t.Fatal("foreign attachment", e)
	}
	if e := patch(a, "story", "hair", gallery("hair").Version, []string{story.ID}, ""); !errors.Is(e, ErrMissing) {
		t.Fatal("story attachment", e)
	}
	if e := patch(a, "archived", "inactive", 1, []string{first.ID}, ""); !errors.Is(e, ErrPortfolioSelection) {
		t.Fatal("archived service accepts new links", e)
	}
	if e := patch(a, "missing", "no-service", 1, []string{first.ID}, ""); !errors.Is(e, ErrMissing) {
		t.Fatal("nonexistent service", e)
	}
	if _, e := db.Exec(ctx, `INSERT INTO service_portfolio_posts(business_id,service_id,post_id,position) VALUES($1,'hair',$2,41)`, biz, foreign.ID); e == nil {
		t.Fatal("database accepted foreign post")
	}
	if _, e := db.Exec(ctx, `INSERT INTO service_portfolio_posts(business_id,service_id,post_id,position) VALUES($1,'hair',$2,42)`, biz, story.ID); e == nil {
		t.Fatal("database accepted story")
	}
	if _, e := db.Exec(ctx, `UPDATE businesses SET published=true WHERE id=$1`, biz); e != nil {
		t.Fatal(e)
	}

	before := gallery("hair")
	if g := publicGallery(public(), "hair"); !slices.Equal(g.PostIDs, []string{first.ID, second.ID}) || g.CoverPostID != first.ID || g.Version != 0 {
		t.Fatal("ordered defaults", g)
	}
	if g := publicGallery(public(), "beard"); !slices.Equal(g.PostIDs, []string{first.ID}) || g.CoverPostID != first.ID {
		t.Fatal("independent service", g)
	}
	if e := patch(a, "set-cover", "hair", before.Version, []string{second.ID, first.ID}, first.ID); e != nil {
		t.Fatal("reorder and cover", e)
	}
	if e := patch(a, "set-cover", "hair", before.Version, []string{second.ID, first.ID}, first.ID); e != nil {
		t.Fatal("recorded replay", e)
	}
	if e := patch(a, "stale-cover", "hair", before.Version, []string{first.ID, second.ID}, second.ID); !errors.Is(e, ErrStale) {
		t.Fatal("stale version", e)
	}
	if g := publicGallery(public(), "hair"); !slices.Equal(g.PostIDs, []string{second.ID, first.ID}) || g.CoverPostID != first.ID {
		t.Fatal("cover independent of sort", g)
	}

	// A changed service set is a post edit, not a byte upload. An older
	// gallery editor must not overwrite those new memberships.
	before = gallery("hair")
	extra := []string{"hair", "beard"}
	if _, e := store.Edit(ctx, a, "attach-third", third.ID, third.Version, Edit{Caption: "تازه", ServiceIDs: &extra}, false); e != nil {
		t.Fatal(e)
	}
	if e := patch(a, "stale-membership", "hair", before.Version, []string{first.ID}, ""); !errors.Is(e, ErrStale) {
		t.Fatal("stale after post edit", e)
	}
	if p := ownerPost(third.ID); p.MediaID != third.MediaID || !slices.Equal(p.ServiceIDs, []string{"beard", "hair"}) {
		t.Fatal("private post memberships", p)
	}

	before = gallery("hair")
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for i, cover := range []string{first.ID, second.ID} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- patch(a, identity.NewID("race")+string(rune('a'+i)), "hair", before.Version, before.PostIDs, cover)
		}()
	}
	wg.Wait()
	close(results)
	// One payload may be identical; choose another round with non-identical
	// updates so exactly one CAS change can win.
	for e := range results {
		if e != nil && !errors.Is(e, ErrStale) {
			t.Fatal(e)
		}
	}
	before = gallery("hair")
	results = make(chan error, 2)
	for i, ids := range [][]string{{third.ID, first.ID, second.ID}, {first.ID, third.ID, second.ID}} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- patch(a, identity.NewID("race")+string(rune('a'+i)), "hair", before.Version, ids, first.ID)
		}()
	}
	wg.Wait()
	close(results)
	ok, stale := 0, 0
	for e := range results {
		if e == nil {
			ok++
		} else if errors.Is(e, ErrStale) {
			stale++
		} else {
			t.Fatal(e)
		}
	}
	if ok != 1 || stale != 1 {
		t.Fatalf("concurrent reorder: %d succeeded, %d stale", ok, stale)
	}

	first = ownerPost(first.ID)
	if _, e := store.Edit(ctx, a, "archive-cover", first.ID, first.Version, Edit{Archived: true}, false); e != nil {
		t.Fatal(e)
	}
	feed := public()
	if g := publicGallery(feed, "hair"); len(g.PostIDs) != 2 || g.CoverPostID == first.ID || g.CoverPostID == "" {
		t.Fatal("archive fallback", g)
	}
	for _, p := range feed.Items {
		if p.ID == first.ID || len(p.ServiceIDs) > 0 {
			t.Fatal("public feed exposed private state", p)
		}
	}
	if _, e := store.File(ctx, 0, first.MediaID); !errors.Is(e, ErrMissing) {
		t.Fatal("archived media has public access", e)
	}
	if p := ownerPost(first.ID); len(p.ServiceIDs) != 2 {
		t.Fatal("archive lost relationships", p)
	}
	first = ownerPost(first.ID)
	if _, e := store.Edit(ctx, a, "unarchive-cover", first.ID, first.Version, Edit{}, false); e != nil {
		t.Fatal(e)
	}
	if g := publicGallery(public(), "hair"); g.CoverPostID != first.ID {
		t.Fatal("restore configuration", g)
	}
	before = gallery("hair")
	if e := patch(a, "detach-post", "hair", before.Version, []string{second.ID, first.ID}, first.ID); e != nil {
		t.Fatal(e)
	}
	if p := ownerPost(third.ID); !slices.Equal(p.ServiceIDs, []string{"beard"}) {
		t.Fatal("detach changed another gallery", p)
	}
	if _, e := store.File(ctx, 0, third.MediaID); e != nil {
		t.Fatal("unlink removed original post image", e)
	}
	if _, e := db.Exec(ctx, `UPDATE businesses SET document=jsonb_set(document,'{services,1,archived}','true'::jsonb) WHERE id=$1`, biz); e != nil {
		t.Fatal(e)
	}
	if g := publicGallery(public(), "beard"); len(g.PostIDs) != 0 {
		t.Fatal("archived service exposed gallery", g)
	}
	if _, e := store.File(ctx, 0, third.MediaID); e != nil {
		t.Fatal("archiving service removed global image", e)
	}
	first = ownerPost(first.ID)
	if _, e := store.Edit(ctx, a, "delete-cover", first.ID, first.Version, Edit{}, true); e != nil {
		t.Fatal(e)
	}
	if g := publicGallery(public(), "hair"); !slices.Equal(g.PostIDs, []string{second.ID}) || g.CoverPostID != second.ID {
		t.Fatal("deleted cover fallback", g)
	}
	if _, e := store.File(ctx, 0, first.MediaID); !errors.Is(e, ErrMissing) {
		t.Fatal("deleted image exposed", e)
	}
	if _, e := db.Exec(ctx, `UPDATE businesses SET published=false WHERE id=$1`, biz); e != nil {
		t.Fatal(e)
	}
	if _, e := store.Feed(ctx, 0, biz); !errors.Is(e, ErrMissing) {
		t.Fatal("unpublished after prior visibility", e)
	}
}
