package httpapi

import (
	"bytes"
	"fmt"
	"image/png"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"

	"vaghty.com/barbers/internal/media"
)

func TestObjectBackedPhotoPublicationLifecycle(t *testing.T) {
	// This optional integration test is only for a disposable database and
	// S3-compatible fixture, never a deployment's endpoint or credentials.
	for _, name := range []string{"TEST_DATABASE_URL", "MEDIA_S3_ENDPOINT"} {
		raw := os.Getenv(name)
		if raw == "" {
			t.Skip("requires disposable PostgreSQL and S3-compatible fixtures")
		}
		endpoint, err := url.Parse(raw)
		if err != nil || (endpoint.Hostname() != "localhost" && !net.ParseIP(endpoint.Hostname()).IsLoopback()) {
			t.Fatalf("%s must be a loopback fixture URL", name)
		}
	}
	objects, _, err := media.ObjectsFromEnv()
	if err != nil || objects == nil {
		t.Fatalf("configure isolated object fixture: %v", err)
	}

	f := newProviderOwnershipFixture(t, objects)
	owner := &f.owners[0]
	asset := f.upload(t, owner)
	post := f.createContent(t, owner, asset, "post", "Synthetic photo publication control")
	public := "/v1/public/media/" + asset.ID
	private := "/v1/provider/media/" + asset.ID
	feed := "/v1/public/content?id=" + owner.workspace.ID

	// Confirm that the object and an active reference still exist throughout.
	// Otherwise denial could be caused by detaching the post, not unpublishing.
	assertSameLinkedObject := func(t *testing.T, wantKey string) string {
		t.Helper()
		var key string
		var version int64
		var objectOnly bool
		err := f.db.QueryRow(f.ctx, `
			SELECT COALESCE(m.object_key,''), m.data IS NULL, c.version
			FROM shop_media m
			JOIN shop_content c ON c.business_id=m.business_id AND c.media_id=m.id
			WHERE m.id=$1 AND c.id=$2 AND m.business_id=$3 AND c.kind='post' AND NOT c.archived`,
			asset.ID, post.ID, owner.workspace.ID).Scan(&key, &objectOnly, &version)
		if err != nil || key == "" || !objectOnly || version != post.Version || (wantKey != "" && key != wantKey) {
			t.Fatalf("publication changed the linked object or post: %v", err)
		}
		return key
	}
	key := assertSameLinkedObject(t, "")

	get := func(method, path, byteRange string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, nil).WithContext(f.ctx)
		if byteRange != "" {
			r.Header.Set("Range", byteRange)
		}
		w := httptest.NewRecorder()
		f.handler.ServeHTTP(w, r)
		return w
	}

	control := get(http.MethodGet, public, "")
	if control.Code != http.StatusOK {
		t.Fatalf("public photo was not available before unpublishing: %d", control.Code)
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(control.Body.Bytes()))
	if err != nil || cfg.Width != asset.Width || cfg.Height != asset.Height {
		t.Fatalf("initial response did not contain the normal photo: %v", err)
	}
	normalized := bytes.Clone(control.Body.Bytes())
	const byteRange = "bytes=0-7"

	assertVisible := func(t *testing.T) {
		t.Helper()
		w := get(http.MethodGet, public, "")
		if w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), normalized) ||
			w.Header().Get("Content-Type") != "image/png" || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("public photo data or response policy changed: %d", w.Code)
		}
		w = get(http.MethodHead, public, "")
		if w.Code != http.StatusOK || w.Body.Len() != 0 ||
			w.Header().Get("Content-Length") != strconv.Itoa(len(normalized)) || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("public photo HEAD failed: %d", w.Code)
		}
		w = get(http.MethodGet, public, byteRange)
		if w.Code != http.StatusPartialContent || !bytes.Equal(w.Body.Bytes(), normalized[:8]) ||
			w.Header().Get("Content-Range") != fmt.Sprintf("bytes 0-7/%d", len(normalized)) ||
			w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("ordinary public photo range failed: %d", w.Code)
		}
	}
	assertOwner := func(t *testing.T) {
		t.Helper()
		w, _ := f.request(t, owner, http.MethodGet, private, nil, 0)
		if w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), normalized) || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("owner access to the unchanged photo failed: %d", w.Code)
		}
	}

	t.Run("published photo", func(t *testing.T) {
		assertVisible(t)
		assertOwner(t)
	})

	f.setPublished(t, owner, false) // The normal workspace command commits before returning.
	if owner.workspace.Published {
		t.Fatal("unpublish did not commit")
	}
	assertSameLinkedObject(t, key)

	t.Run("unpublished photo", func(t *testing.T) {
		assertSecurityFailure(t, get(http.MethodGet, feed, ""), http.StatusNotFound, "media.not_found")
		for _, tc := range []struct{ method, byteRange string }{
			{http.MethodGet, ""},
			{http.MethodHead, ""},
			{http.MethodGet, byteRange},
		} {
			w := get(tc.method, public, tc.byteRange)
			if tc.method != http.MethodHead {
				assertSecurityFailure(t, w, http.StatusNotFound, "media.not_found")
			}
			if w.Code != http.StatusNotFound || w.Header().Get("Cache-Control") != "no-store" ||
				w.Header().Get("Content-Range") != "" || strings.HasPrefix(w.Header().Get("Content-Type"), "image/") ||
				bytes.HasPrefix(w.Body.Bytes(), normalized[:8]) {
				t.Errorf("fresh %s (%s) returned a public photo representation: %d", tc.method, tc.byteRange, w.Code)
			}
		}
		assertOwner(t)
	})

	f.setPublished(t, owner, true)
	if !owner.workspace.Published {
		t.Fatal("republish did not commit")
	}
	assertSameLinkedObject(t, key)

	t.Run("republished unchanged photo", func(t *testing.T) {
		assertVisible(t)
		assertOwner(t)
	})
	f.assertNoExternalEffects(t)
}
