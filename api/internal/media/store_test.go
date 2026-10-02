package media

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
	"image"
	"image/png"
	"os"
	"testing"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/migrations"
)

func fixtureImage() []byte {
	var b bytes.Buffer
	png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 3, 2)))
	return b.Bytes()
}
func TestNormalize(t *testing.T) {
	for _, raw := range [][]byte{[]byte(`<svg/>`), []byte("GIF89a"), make([]byte, MaxUpload+1), fixtureImage()[:20]} {
		if _, _, _, _, e := Normalize(raw); !errors.Is(e, ErrInvalid) {
			t.Fatal("accepted invalid", e)
		}
	}
	data, mime, w, h, e := Normalize(append(fixtureImage(), []byte("private metadata")...))
	if e != nil || mime != "image/png" || w != 3 || h != 2 || bytes.Contains(data, []byte("private metadata")) {
		t.Fatal("normalization", e)
	}
	var b bytes.Buffer
	png.Encode(&b, image.NewGray(image.Rect(0, 0, 4097, 1)))
	if _, _, _, _, e = Normalize(b.Bytes()); !errors.Is(e, ErrInvalid) {
		t.Fatal("oversize")
	}
}
func TestOwnershipPublicationExpiryAndRecovery(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("needs TEST_DATABASE_URL")
	}
	ctx := context.Background()
	db, e := pgxpool.New(ctx, url)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = migrations.Apply(ctx, db); e != nil {
		t.Fatal(e)
	}
	s := Store{DB: db}
	owner := func() (int64, string) {
		id := identity.NewID("prv")
		var actor int64
		e := db.QueryRow(ctx, `INSERT INTO providers(public_id,phone_key,phone_cipher) VALUES($1,$2,$2) RETURNING id`, id, []byte(id)).Scan(&actor)
		if e != nil {
			t.Fatal(e)
		}
		biz := identity.NewID("biz")
		if _, e = db.Exec(ctx, `INSERT INTO businesses(id,owner_id,document) VALUES($1,$2,'{}')`, biz, actor); e != nil {
			t.Fatal(e)
		}
		return actor, biz
	}
	a, biz := owner()
	other, _ := owner()
	raw := fixtureImage()
	result, e := s.Upload(ctx, a, "upload-one", raw)
	if e != nil {
		t.Fatal(e)
	}
	var asset Asset
	json.Unmarshal(result.Body, &asset)
	again, e := s.Upload(ctx, a, "upload-one", raw)
	var recovered Asset
	json.Unmarshal(again.Body, &recovered)
	if e != nil || recovered != asset {
		t.Fatal("recovery", e)
	}
	if _, _, e = s.Image(ctx, other, asset.ID); !errors.Is(e, ErrMissing) {
		t.Fatal("cross tenant image", e)
	}
	if _, e = s.Create(ctx, other, "cross-create", Create{MediaID: asset.ID, Kind: "post"}); !errors.Is(e, ErrMissing) {
		t.Fatal("cross tenant content", e)
	}
	result, e = s.Create(ctx, a, "create-post", Create{MediaID: asset.ID, Kind: "post", Caption: "test"})
	if e != nil {
		t.Fatal(e)
	}
	var post Content
	json.Unmarshal(result.Body, &post)
	if _, _, e = s.Image(ctx, 0, asset.ID); !errors.Is(e, ErrMissing) {
		t.Fatal("draft image", e)
	}
	if _, e = s.Feed(ctx, 0, biz); !errors.Is(e, ErrMissing) {
		t.Fatal("draft feed", e)
	}
	if _, e = db.Exec(ctx, `UPDATE businesses SET published=true WHERE id=$1`, biz); e != nil {
		t.Fatal(e)
	}
	if _, _, e = s.Image(ctx, 0, asset.ID); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Edit(ctx, a, "stale-edit", post.ID, 2, Edit{}, false); !errors.Is(e, ErrStale) {
		t.Fatal("stale", e)
	}
	if _, e = s.Edit(ctx, other, "foreign-edit", post.ID, 1, Edit{}, true); !errors.Is(e, ErrMissing) {
		t.Fatal("foreign delete", e)
	}
	if _, e = s.Edit(ctx, a, "archive-post", post.ID, 1, Edit{Archived: true}, false); e != nil {
		t.Fatal(e)
	}
	if _, _, e = s.Image(ctx, 0, asset.ID); !errors.Is(e, ErrMissing) {
		t.Fatal("archived", e)
	}
	result, e = s.Create(ctx, a, "create-story", Create{MediaID: asset.ID, Kind: "story"})
	if e != nil {
		t.Fatal(e)
	}
	var story Content
	json.Unmarshal(result.Body, &story)
	if story.Expires == nil || story.Expires.Sub(story.Created).Hours() < 23.99 {
		t.Fatal("expiry")
	}
	if _, e = db.Exec(ctx, `UPDATE shop_content SET expires_at=clock_timestamp()-interval '1 second' WHERE id=$1`, story.ID); e != nil {
		t.Fatal(e)
	}
	feed, e := s.Feed(ctx, 0, biz)
	if e != nil || len(feed.Items) != 0 {
		t.Fatal("expired feed", e)
	}
	if _, _, e = s.Image(ctx, 0, asset.ID); !errors.Is(e, ErrMissing) {
		t.Fatal("expired image", e)
	}
	if _, e = s.Avatar(ctx, other, "foreign-avatar", asset.ID, 1); !errors.Is(e, ErrMissing) {
		t.Fatal("foreign avatar", e)
	}
	if _, e = s.Avatar(ctx, a, "set-avatar", asset.ID, 1); e != nil {
		t.Fatal(e)
	}
	if _, _, e = s.Image(ctx, 0, asset.ID); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Avatar(ctx, a, "clear-avatar", "", 2); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Edit(ctx, a, "delete-post", post.ID, 2, Edit{}, true); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Edit(ctx, a, "delete-story", story.ID, 1, Edit{}, true); e != nil {
		t.Fatal(e)
	}
	feed, e = s.Feed(ctx, a, "")
	if e != nil || len(feed.Items) != 0 {
		t.Fatal("deleted feed", e)
	}
}

func TestDecodeCapacity(t *testing.T) {
	decodeSlots <- struct{}{}
	decodeSlots <- struct{}{}
	defer func() { <-decodeSlots; <-decodeSlots }()
	if _, e := (Store{}).Upload(context.Background(), 1, "valid-key", fixtureImage()); e == nil {
		t.Fatal("unbounded decode concurrency")
	}
}
