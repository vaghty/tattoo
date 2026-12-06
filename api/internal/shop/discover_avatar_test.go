package shop

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/png"
	"strings"
	"testing"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/media"
)

func TestDiscoverReturnsOnlyPublishedBusinessAvatars(t *testing.T) {
	s, owner := fixture(t)
	_, draftOwner := fixture(t)
	_, noAvatarOwner := fixture(t)
	ctx := context.Background()
	scope := identity.NewID("dir")
	doc := document()
	doc.Neighborhood = "تهران، " + scope
	save := func(actor, version int64, doc Document, published bool) Workspace {
		t.Helper()
		r, err := s.Save(ctx, actor, identity.NewID("key"), version, Save{Document: doc, Published: published})
		return decode[Workspace](t, r, err)
	}
	withAvatar := save(owner, 1, doc, true)
	draft := save(draftOwner, 1, doc, false)
	noAvatar := save(noAvatarOwner, 1, doc, true)

	var imageBytes bytes.Buffer
	if err := png.Encode(&imageBytes, image.NewRGBA(image.Rect(0, 0, 3, 2))); err != nil {
		t.Fatal(err)
	}
	mediaStore := media.Store{DB: s.DB}
	upload := func(actor int64) media.Asset {
		t.Helper()
		r, err := mediaStore.Upload(ctx, actor, identity.NewID("key"), imageBytes.Bytes())
		return decode[media.Asset](t, r, err)
	}
	publishedAvatar, draftAvatar, privateUpload := upload(owner), upload(draftOwner), upload(noAvatarOwner)
	for _, assignment := range []struct {
		actor int64
		id    string
	}{{owner, publishedAvatar.ID}, {draftOwner, draftAvatar.ID}} {
		if _, err := mediaStore.Avatar(ctx, assignment.actor, identity.NewID("key"), assignment.id, 1); err != nil {
			t.Fatal(err)
		}
	}
	// The no-avatar business's ordinary upload is not a public directory image.
	get := func() map[string]DiscoveryEntry {
		t.Helper()
		rows, err := s.Discover(ctx, "تهران "+strings.ToLower(scope), "")
		if err != nil {
			t.Fatal(err)
		}
		found := make(map[string]DiscoveryEntry, len(rows))
		for _, row := range rows {
			found[row.ID] = row
		}
		return found
	}
	got := get()
	if len(got) != 2 || got[withAvatar.ID].AvatarMediaID != publishedAvatar.ID || got[noAvatar.ID].ID != noAvatar.ID || got[noAvatar.ID].AvatarMediaID != "" || got[draft.ID].ID != "" {
		t.Fatal("directory did not return precisely the two eligible profiles and the selected public avatar")
	}
	entryJSON, err := json.Marshal(got[noAvatar.ID])
	if err != nil || bytes.Contains(entryJSON, []byte("avatar_media_id")) {
		t.Fatalf("no-avatar entry must omit the optional field: %v", err)
	}
	if file, err := mediaStore.File(ctx, 0, publishedAvatar.ID); err != nil || file.MIME != "image/png" {
		t.Fatalf("public profile avatar unavailable: %v", err)
	}
	for _, id := range []string{draftAvatar.ID, privateUpload.ID} {
		if _, err := mediaStore.File(ctx, 0, id); !errors.Is(err, media.ErrMissing) {
			t.Fatalf("media outside public avatar selection returned unexpected result: %v", err)
		}
	}

	// Clearing a selected image removes its field without removing the card.
	if _, err := mediaStore.Avatar(ctx, owner, identity.NewID("key"), "", 2); err != nil {
		t.Fatal(err)
	}
	if got = get(); got[withAvatar.ID].ID != withAvatar.ID || got[withAvatar.ID].AvatarMediaID != "" {
		t.Fatal("cleared avatar persisted in directory")
	}
	if _, err := mediaStore.File(ctx, 0, publishedAvatar.ID); !errors.Is(err, media.ErrMissing) {
		t.Fatalf("old avatar still public despite removal: %v", err)
	}

	if _, err := mediaStore.Avatar(ctx, owner, identity.NewID("key"), publishedAvatar.ID, 3); err != nil {
		t.Fatal(err)
	}
	save(owner, withAvatar.Version, withAvatar.Document, false)
	got = get()
	if len(got) != 1 || got[noAvatar.ID].ID != noAvatar.ID {
		t.Fatal("unpublishing did not remove the directory card and selected avatar")
	}
	if _, err := mediaStore.File(ctx, 0, publishedAvatar.ID); !errors.Is(err, media.ErrMissing) {
		t.Fatalf("old avatar still public despite unpublication: %v", err)
	}
}
