package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
	"vaghty.com/barbers/internal/httpapi"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/shop"
	"vaghty.com/barbers/internal/sms"
	"vaghty.com/barbers/migrations"
)

func TestPublicUsernameStaticShell(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("real Postgres needs TEST_DATABASE_URL")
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
	service, err := identity.New(db, bytes.Repeat([]byte{57}, 32), sms.TestSender{})
	if err != nil {
		t.Fatal(err)
	}
	service.UseTestCode("123456")
	phone := fmt.Sprintf("+989%09d", time.Now().UnixNano()%1000000000)
	challenge, err := service.Request(ctx, "provider", phone, phone)
	if err != nil {
		t.Fatal(err)
	}
	session, err := service.Verify(ctx, "provider", challenge.ID, "123456")
	if err != nil {
		t.Fatal(err)
	}
	id := identity.NewID("biz")
	var username string
	var version int64
	document, err := json.Marshal(shop.Document{Name: `آرایشگاه "نمونه" </title><script>private-script</script>`, Neighborhood: "محله عمومی", Bio: `خدمات & زیبایی`, OwnerName: "private-owner", Address: "private-street"})
	if err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow(ctx, `INSERT INTO businesses(id,owner_id,document,published) VALUES($1,$2,$3,true) RETURNING username,version`, id, session.Principal, document).Scan(&username, &version); err != nil {
		t.Fatal(err)
	}
	alias := "old_" + username[7:]
	if _, err = db.Exec(ctx, `INSERT INTO business_usernames(username,business_id) VALUES($1,$2)`, alias, id); err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	if err = os.Mkdir(filepath.Join(directory, "business"), 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(directory, "business", "index.html"), []byte(`<html><head><title>generic-title</title><meta name="description" content="generic-description"/><link rel="canonical" href="https://wrong-origin.test/"/><meta property="og:title" content="generic-social"/></head><body>public-profile-shell<script>static-export-script</script></body></html>`), 0600); err != nil {
		t.Fatal(err)
	}
	var stale bytes.Buffer
	compressor := gzip.NewWriter(&stale)
	if _, err = compressor.Write([]byte("stale-precompressed-generic-shell")); err != nil {
		t.Fatal(err)
	}
	if err = compressor.Close(); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(directory, "business", "index.html.gz"), stale.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	store := &shop.Store{DB: db, Identity: service}
	handler := routes(func(context.Context) error { return nil }, directory, &httpapi.Auth{Service: service, Shop: store, Origin: "https://app.test"})
	for _, tc := range []struct {
		path   string
		status int
	}{{"/business/@" + username, 200}, {"/business/%40" + username, 200}, {"/business/@" + username + "/", 307}, {"/business/@" + alias, 307}, {"/business/@" + alias + "?return=https://untrusted-host.test/private-query", 307}, {"/business/@" + username + "/?private-query=secret", 307}, {"/business/@unknown_handle", 404}, {"/business/@" + username + "/private", 404}, {"/v1/unknown", 404}} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
		if w.Code != tc.status {
			t.Errorf("%s: %d %s", tc.path, w.Code, w.Body.String())
		}
		if tc.status == 200 {
			body := w.Body.String()
			if !strings.Contains(body, "public-profile-shell") || !strings.Contains(body, "static-export-script") || !strings.Contains(body, `https://app.test/business/@`+username) || !strings.Contains(body, "آرایشگاه") || strings.Contains(body, "generic-") || strings.Contains(body, "wrong-origin") {
				t.Error("profile metadata missing or shell changed", body)
			}
			if strings.Contains(body, "<script>private-script") || strings.Contains(body, "private-owner") || strings.Contains(body, "private-street") || !strings.Contains(body, "&lt;/title&gt;") {
				t.Error("unescaped or unselected public metadata", body)
			}
			if w.Header().Get("Cache-Control") != "no-store" {
				t.Error("profile cacheable")
			}
		}
		if tc.status == 307 && w.Header().Get("Location") != "/business/@"+username {
			t.Fatal("incorrect canonical redirect")
		}
		if strings.HasPrefix(tc.path, "/business/@") && w.Header().Get("Cache-Control") != "no-store" {
			t.Error("public route response cacheable", tc.path)
		}
	}
	for _, encoding := range []string{"identity", "gzip", "br, gzip;q=0.8", "gzip;q=0"} {
		var getLength string
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			r := httptest.NewRequest(method, "https://untrusted-host.test/business/@"+username+"?private-query=secret", nil)
			r.Header.Set("Accept-Encoding", encoding)
			r.Header.Set("X-Forwarded-Host", "forwarded-host.test")
			r.Header.Set("Forwarded", "host=forwarded-host.test;proto=http")
			r.Header.Set("If-None-Match", `"stale-generic"`)
			r.Header.Set("If-Modified-Since", "Wed, 21 Oct 2099 07:28:00 GMT")
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Vary") != "Accept-Encoding" || w.Header().Get("Content-Type") != "text/html; charset=utf-8" || w.Header().Get("ETag") != "" || w.Header().Get("Last-Modified") != "" {
				t.Fatalf("bad dynamic public HTTP response %s/%s: %d %v", method, encoding, w.Code, w.Header())
			}
			wantEncoding := ""
			if encoding == "gzip" || encoding == "br, gzip;q=0.8" {
				wantEncoding = "gzip"
			}
			if w.Header().Get("Content-Encoding") != wantEncoding {
				t.Fatalf("incorrect negotiated encoding %q: %v", encoding, w.Header())
			}
			if method == http.MethodHead {
				if w.Body.Len() != 0 || w.Header().Get("Content-Length") != getLength {
					t.Fatal("HEAD body or length differs from GET")
				}
				continue
			}
			getLength = w.Header().Get("Content-Length")
			if getLength != strconv.Itoa(w.Body.Len()) {
				t.Fatal("Content-Length does not match HTTP representation")
			}
			body := publicMetadataResponseBody(t, w)
			if !strings.Contains(body, `<link rel="canonical" href="https://app.test/business/@`+username+`"/>`) || !strings.Contains(body, "محله عمومی") || !strings.Contains(body, "&lt;/title&gt;") || !strings.Contains(body, "static-export-script") {
				t.Fatal("raw HTTP profile lost public metadata or trusted shell", body)
			}
			for _, forbidden := range []string{"untrusted-host", "forwarded-host", "private-query", "secret", "stale-precompressed", "generic-", "wrong-origin", "private-owner", "private-street", "<script>private-script"} {
				if strings.Contains(body, forbidden) {
					t.Errorf("HTTP profile exposes request/private/stale content %q", forbidden)
				}
			}
		}
	}
	if _, err = db.Exec(ctx, `UPDATE businesses SET published=false WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{username, alias} {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest(method, "/business/@"+name+"?private-query=secret", nil))
			if w.Code != http.StatusNotFound || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Location") != "" || strings.Contains(w.Body.String(), "آرایشگاه") {
				t.Fatal("unpublished route exposed or redirected", w.Code, w.Header())
			}
		}
	}
	if _, err = db.Exec(ctx, `UPDATE businesses SET published=true,document=jsonb_set(document,'{name}','"نام عمومی تازه"') WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/business/@"+username, nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "نام عمومی تازه | وقتی") || strings.Contains(w.Body.String(), "private-script") {
		t.Fatal("republication returned stale profile metadata", w.Code, w.Body.String())
	}
	renamed := "new_" + username[7:]
	if _, err = store.RenameUsername(ctx, session.Principal, identity.NewID("rename"), version, renamed); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{username, alias} {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			w = httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest(method, "/business/@"+name+"?private-query=secret", nil))
			if w.Code != http.StatusTemporaryRedirect || w.Header().Get("Location") != "/business/@"+renamed || w.Header().Get("Cache-Control") != "no-store" || strings.Contains(w.Body.String(), "private-query") {
				t.Fatal("renamed alias lost safe canonical attribution", w.Code, w.Header())
			}
		}
	}
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/business/@"+renamed, nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `href="https://app.test/business/@`+renamed+`"`) || strings.Contains(w.Body.String(), `href="https://app.test/business/@`+username+`"`) {
		t.Fatal("renamed canonical metadata is stale", w.Code, w.Body.String())
	}
	if _, err = db.Exec(ctx, `UPDATE businesses SET published=false WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{username, alias, renamed} {
		w = httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/business/@"+name, nil))
		if w.Code != http.StatusNotFound || w.Header().Get("Location") != "" {
			t.Fatal("renamed/unpublished alias exposed", name, w.Code, w.Header())
		}
	}
}
