package main

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/httpapi"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/publicsite"
	"vaghty.com/barbers/internal/shop"
	"vaghty.com/barbers/internal/sms"
	"vaghty.com/barbers/migrations"
)

func TestDiscoveryMetadataRobotsAndTenantAreHostScoped(t *testing.T) {
	mux := http.NewServeMux()
	registerDiscoveryMetadata(mux, &httpapi.Auth{Origin: "https://vaghty.test", Shop: &shop.Store{}})
	get := func(path string, site publicsite.Site, method string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "https://untrusted.test"+path, nil)
		r = r.WithContext(publicsite.With(r.Context(), site))
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	w := get("/robots.txt?phone=private", publicsite.Site{}, "GET")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Sitemap: https://vaghty.test/sitemap.xml") || strings.Contains(w.Body.String(), "untrusted") || strings.Contains(w.Body.String(), "private") {
		t.Fatal(w.Code, w.Body.String())
	}
	site := publicsite.Site{Tenant: true, Published: true, RequestOrigin: "https://ali.vaghty.test", TenantOrigin: "https://ali.vaghty.test", ProfileURL: "https://ali.vaghty.test/"}
	w = get("/sitemap.xml?phone=private", site, "GET")
	var out sitemapURLs
	if err := xml.Unmarshal(w.Body.Bytes(), &out); err != nil || w.Code != 200 || len(out.URLs) != 1 || out.URLs[0].Location != site.ProfileURL {
		t.Fatal(out, w.Code, err)
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("cached publication state")
	}
	head := get("/sitemap.xml", site, "HEAD")
	if head.Code != 200 || head.Body.Len() != 0 || head.Header().Get("Content-Length") != w.Header().Get("Content-Length") {
		t.Fatal("invalid HEAD", head)
	}
	site.RequestOrigin = "https://old.vaghty.test"
	w = get("/sitemap.xml?return=https://evil.test", site, "GET")
	if w.Code != 307 || w.Header().Get("Location") != "https://ali.vaghty.test/sitemap.xml" {
		t.Fatal("alias canonical", w.Code, w.Header())
	}
	site.TenantOrigin = ""
	site.ProfileURL = "https://vaghty.test/business/@legacy_name"
	w = get("/sitemap.xml", site, "GET")
	if w.Code != 404 {
		t.Fatal("unbranded sitemap", w.Code, w.Header())
	}
	w = get("/robots.txt", site, "GET")
	if w.Body.String() != "User-agent: *\nDisallow: /\n" {
		t.Fatal("unbranded robots", w.Body.String())
	}
	site.Published = false
	if w = get("/sitemap.xml", site, "GET"); w.Code != 404 {
		t.Fatal("unpublished sitemap", w.Code)
	}
	if w = get("/robots.txt", site, "GET"); w.Code != 200 || w.Body.String() != "User-agent: *\nDisallow: /\n" {
		t.Fatal("unpublished robots", w.Body.String())
	}
	for _, query := range []string{"", "?page=0", "?page=101", "?page=1&page=2", "?page=1&phone=private", "?page=oops"} {
		if w = get("/sitemap-profiles.xml"+query, publicsite.Site{}, "GET"); w.Code != 400 {
			t.Fatal(query, w.Code)
		}
	}
	w = get("/sitemap-pages.xml", publicsite.Site{}, "GET")
	if strings.Contains(w.Body.String(), "/privacy/") || strings.Contains(w.Body.String(), "/terms/") || strings.Contains(w.Body.String(), "/wallet/") || !strings.Contains(w.Body.String(), "/landing/") {
		t.Fatal("private/draft routes in sitemap", w.Body.String())
	}
}

func TestDiscoverySitemapPublishedProfilesAndTenantCanonicals(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("real PostgreSQL needs TEST_DATABASE_URL")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = migrations.Apply(ctx, db); err != nil {
		t.Fatal(err)
	}
	ident, err := identity.New(db, bytes.Repeat([]byte{88}, 32), sms.TestSender{})
	if err != nil {
		t.Fatal(err)
	}
	ident.UseTestCode("123456")
	phone := fmt.Sprintf("+989%09d", time.Now().UnixNano()%1000000000)
	challenge, err := ident.Request(ctx, "provider", phone, phone)
	if err != nil {
		t.Fatal(err)
	}
	owner, err := ident.Verify(ctx, "provider", challenge.ID, "123456")
	if err != nil {
		t.Fatal(err)
	}
	id := identity.NewID("biz")
	var username string
	if err = db.QueryRow(ctx, `INSERT INTO businesses(id,owner_id,document,published) VALUES($1,$2,'{"name":"private-sitemap-name"}',true) RETURNING username`, id, owner.Principal).Scan(&username); err != nil {
		t.Fatal(err)
	}
	a := &httpapi.Auth{Origin: "https://vaghty.test", Service: ident, Shop: &shop.Store{DB: db, Identity: ident}}
	get := func(mux http.Handler, path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", "https://vaghty.test"+path, nil))
		return w
	}
	allProfiles := func(mux http.Handler) string {
		t.Helper()
		w := get(mux, "/sitemap.xml")
		var index sitemapIndex
		if err := xml.Unmarshal(w.Body.Bytes(), &index); err != nil || w.Code != 200 {
			t.Fatal(w.Code, err)
		}
		var text strings.Builder
		for _, entry := range index.Sitemaps {
			if strings.Contains(entry.Location, "sitemap-profiles") {
				w = get(mux, strings.TrimPrefix(entry.Location, a.Origin))
				if w.Code != 200 {
					t.Fatal(w.Code, w.Body.String())
				}
				text.Write(w.Body.Bytes())
			}
		}
		return text.String()
	}
	mux := http.NewServeMux()
	registerDiscoveryMetadata(mux, a)
	if body := allProfiles(mux); !strings.Contains(body, "/business/@"+username) || strings.Contains(body, "private-sitemap-name") {
		t.Fatal("published public identifiers only", body)
	}
	a.Sites, err = publicsite.New(a.Origin, "vaghty.test")
	if err != nil {
		t.Fatal(err)
	}
	if body := allProfiles(mux); !strings.Contains(body, "/business/@"+username) {
		t.Fatal("Basic must remain in apex XML after tenant feature enablement", body)
	}
	now := time.Now()
	tenantProGrant(t, ctx, db, id, now.Add(-time.Hour), now.Add(time.Hour))
	// Canonical tenant URLs belong in that host's own sitemap, never mixed in apex XML.
	if body := allProfiles(mux); strings.Contains(body, "/business/@"+username) || strings.Contains(body, username+".vaghty.test") {
		t.Fatal("cross-host sitemap", body)
	}
	handler := routes(func(context.Context) error { return nil }, t.TempDir(), a)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("GET", "https://"+username+".vaghty.test/sitemap.xml", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), "https://"+username+".vaghty.test/") {
		t.Fatal("tenant sitemap", w.Code, w.Body.String())
	}
	if _, err = db.Exec(ctx, `UPDATE businesses SET published=false WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	a.Sites = nil
	if body := allProfiles(mux); strings.Contains(body, username) {
		t.Fatal("unpublished identity in sitemap")
	}
}
