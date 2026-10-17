package main

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"vaghty.com/barbers/internal/shop"
)

const publicMetadataTestShell = `<!doctype html><html lang="fa"><head><meta charset="utf-8"/><meta name="viewport" content="width=device-width"/><title>generic-title</title><title data-next="true">generic-duplicate-title</title><meta name="description" content="generic-description"/><META NAME='DESCRIPTION' CONTENT='generic-duplicate-description'/><link rel="canonical" href="https://wrong-origin.test/"/><link REL='canonical' href='https://wrong-origin.test/duplicate'/><meta name="robots" content="noindex"/><meta property="og:title" content="generic-social"/><meta property='og:description' content='generic-social-description'/><meta name="twitter:card" content="generic-twitter"/><link rel="stylesheet" href="/profile.css"/><script src="/profile.js" async=""></script></head><body>public-profile-shell<script>const preserved = "<title>body-script</title>";</script></body></html>`

func publicMetadataProfile() shop.Workspace {
	return shop.Workspace{
		Username:  "public_shop",
		Published: true,
		Document: shop.Document{
			Name:         `آرایشگاه "نمونه" </title><script>injected</script> $1`,
			Neighborhood: "ونک\tتهران",
			Bio:          `زیبایی & 'آرامش' "><img src=x onerror=alert(1)>`,
			OwnerName:    "private-owner",
			Address:      "private-street",
			Services:     []shop.Service{{Name: "private-service"}},
		},
	}
}

func TestPublicProfileHTMLMetadata(t *testing.T) {
	body, err := publicProfileHTML([]byte(publicMetadataTestShell), "https://app.test", publicMetadataProfile())
	if err != nil {
		t.Fatal(err)
	}
	markup := string(body)
	wantTitle := `آرایشگاه &#34;نمونه&#34; &lt;/title&gt;&lt;script&gt;injected&lt;/script&gt; $1 | وقتی`
	wantDescription := `آرایشگاه &#34;نمونه&#34; &lt;/title&gt;&lt;script&gt;injected&lt;/script&gt; $1 ونک تهران زیبایی &amp; &#39;آرامش&#39; &#34;&gt;&lt;img src=x onerror=alert(1)&gt;`
	for _, tag := range []string{
		`<title>` + wantTitle + `</title>`,
		`<meta name="description" content="` + wantDescription + `"/>`,
		`<link rel="canonical" href="https://app.test/business/@public_shop"/>`,
		`<meta name="robots" content="index,follow"/>`,
		`<meta property="og:type" content="website"/>`,
		`<meta property="og:title" content="` + wantTitle + `"/>`,
		`<meta property="og:description" content="` + wantDescription + `"/>`,
		`<meta property="og:url" content="https://app.test/business/@public_shop"/>`,
		`<meta property="og:image" content="https://app.test/icon-512.png"/>`,
		`<meta name="twitter:card" content="summary"/>`,
	} {
		if strings.Count(markup, tag) != 1 {
			t.Errorf("expected one metadata tag %s, got %s", tag, markup)
		}
	}
	for _, forbidden := range []string{"generic-", "wrong-origin", "noindex", "private-owner", "private-street", "private-service", "<script>injected", "<img src=x", `content="آرایشگاه "نمونه"`} {
		if strings.Contains(markup, forbidden) {
			t.Errorf("public metadata contains %q", forbidden)
		}
	}
	for _, retained := range []string{`<!doctype html><html lang="fa"><head>`, `<meta charset="utf-8"/>`, `<meta name="viewport" content="width=device-width"/>`, `<link rel="stylesheet" href="/profile.css"/>`, `<script src="/profile.js" async=""></script>`} {
		if !strings.Contains(markup, retained) {
			t.Errorf("trusted shell content lost: %s", retained)
		}
	}
	bodyStart := strings.Index(publicMetadataTestShell, "</head>")
	if !strings.HasSuffix(markup, publicMetadataTestShell[bodyStart:]) {
		t.Fatal("transformation changed the exported body or its scripts")
	}
}

func TestPublicProfileHTMLTextBounds(t *testing.T) {
	profile := publicMetadataProfile()
	profile.Document = shop.Document{Name: strings.Repeat("آ", 125), Neighborhood: strings.Repeat("ب", 125), Bio: strings.Repeat("پ", 300)}
	body, err := publicProfileHTML([]byte(publicMetadataTestShell), "https://app.test:8443", profile)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(body, []byte(`<title>`+strings.Repeat("آ", 120)+` | وقتی</title>`)) || !bytes.Contains(body, []byte(`<meta name="description" content="`+strings.Repeat("آ", 120)+" "+strings.Repeat("ب", 119)+`"/>`)) {
		t.Fatal("metadata was not bounded in Unicode characters")
	}
	if !bytes.Contains(body, []byte(`href="https://app.test:8443/business/@public_shop"`)) {
		t.Fatal("configured origin port was lost")
	}
	profile.Document = shop.Document{Name: " \tنام\nآرایشگاه\u2003", Neighborhood: "ونک\tتهران", Bio: "خدمات\nزیبایی"}
	body, err = publicProfileHTML([]byte(publicMetadataTestShell), "https://app.test", profile)
	if err != nil || !bytes.Contains(body, []byte(`<meta name="description" content="نام آرایشگاه ونک تهران خدمات زیبایی"/>`)) {
		t.Fatalf("public whitespace was not normalized: %s %v", body, err)
	}
	profile.Document = shop.Document{Name: " \t\n"}
	body, err = publicProfileHTML([]byte(publicMetadataTestShell), "http://localhost:8080", profile)
	if err != nil || !bytes.Contains(body, []byte(`<title>صفحهٔ آرایشگاه | وقتی</title>`)) {
		t.Fatalf("blank public name has no fallback: %s %v", body, err)
	}
}

func TestPublicProfileHTMLRejectsInvalidOrigin(t *testing.T) {
	for _, origin := range []string{"", "//app.test", "ftp://app.test", "https://", "https://user:password@app.test", "https://app.test/", "https://app.test/path", "https://app.test?private=query", "https://app.test#private", "https://app.test?", "https://app.test#", "https://app.test?#"} {
		t.Run(origin, func(t *testing.T) {
			if body, err := publicProfileHTML([]byte(publicMetadataTestShell), origin, publicMetadataProfile()); err == nil || body != nil {
				t.Fatalf("non-origin accepted: %q: %s", origin, body)
			}
		})
	}
}

func TestPublicProfileHTMLRejectsUnavailableShell(t *testing.T) {
	for name, shell := range map[string][]byte{
		"empty":        nil,
		"missing head": []byte("<html><body>no head</body></html>"),
		"unclosed":     []byte("<html><head><title>unfinished</title>"),
		"reversed":     []byte("</head><html><head></html>"),
		"oversized":    []byte("<head></head>" + strings.Repeat("x", maxPublicShellBytes)),
	} {
		t.Run(name, func(t *testing.T) {
			if body, err := publicProfileHTML(shell, "https://app.test", publicMetadataProfile()); err == nil || body != nil {
				t.Fatal("unavailable shell produced public metadata")
			}
		})
	}
	profile := publicMetadataProfile()
	profile.Published = false
	if body, err := publicProfileHTML([]byte(publicMetadataTestShell), "https://app.test", profile); err == nil || body != nil {
		t.Fatal("unpublished workspace produced public metadata")
	}
}

func TestServePublicProfileRepresentations(t *testing.T) {
	file := filepath.Join(t.TempDir(), "index.html")
	if err := os.WriteFile(file, []byte(publicMetadataTestShell), 0600); err != nil {
		t.Fatal(err)
	}
	var stale bytes.Buffer
	writer := gzip.NewWriter(&stale)
	if _, err := writer.Write([]byte("stale-precompressed-generic-shell")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file+".gz", stale.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		encoding string
		gzip     bool
	}{{"", false}, {"identity", false}, {"br", false}, {"gzip;q=0", false}, {"gzip;q=invalid", false}, {"gzip", true}, {"br, gzip;q=0.6", true}} {
		t.Run(tc.encoding, func(t *testing.T) {
			var getHeader http.Header
			for _, method := range []string{http.MethodGet, http.MethodHead} {
				r := httptest.NewRequest(method, "https://untrusted-host.test/business/@public_shop?private=query", nil)
				r.Header.Set("Accept-Encoding", tc.encoding)
				r.Header.Set("If-None-Match", `"stale-generic-shell"`)
				r.Header.Set("If-Modified-Since", "Wed, 21 Oct 2099 07:28:00 GMT")
				r.Header.Set("Range", "bytes=0-10")
				w := httptest.NewRecorder()
				servePublicProfile(w, r, file, "https://app.test", publicMetadataProfile())
				if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Vary") != "Accept-Encoding" || w.Header().Get("Content-Type") != "text/html; charset=utf-8" {
					t.Fatalf("bad public representation: %d %v", w.Code, w.Header())
				}
				for _, validator := range []string{"ETag", "Last-Modified", "Content-Range", "Accept-Ranges"} {
					if w.Header().Get(validator) != "" {
						t.Errorf("dynamic profile has static validator/range header %s", validator)
					}
				}
				wantEncoding := ""
				if tc.gzip {
					wantEncoding = "gzip"
				}
				if w.Header().Get("Content-Encoding") != wantEncoding {
					t.Fatalf("encoding %q: got %q", tc.encoding, w.Header().Get("Content-Encoding"))
				}
				if method == http.MethodHead {
					if w.Body.Len() != 0 {
						t.Fatal("HEAD returned a response body")
					}
					for _, header := range []string{"Cache-Control", "Vary", "Content-Type", "Content-Encoding", "Content-Length"} {
						if w.Header().Get(header) != getHeader.Get(header) {
							t.Errorf("HEAD changed %s from GET", header)
						}
					}
					continue
				}
				getHeader = w.Header().Clone()
				if w.Header().Get("Content-Length") != strconv.Itoa(w.Body.Len()) {
					t.Fatal("Content-Length does not describe the encoded body")
				}
				body := publicMetadataResponseBody(t, w)
				if !strings.Contains(body, `<link rel="canonical" href="https://app.test/business/@public_shop"/>`) || !strings.Contains(body, "public-profile-shell") || strings.Contains(body, "stale-precompressed") || strings.Contains(body, "untrusted-host") || strings.Contains(body, "private=query") {
					t.Fatalf("wrong transformed representation: %s", body)
				}
			}
		})
	}
}

func TestServePublicProfileUnavailable(t *testing.T) {
	for _, name := range []string{"missing", "malformed", "oversized", "invalid origin", "unpublished"} {
		t.Run(name, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "private-export-shell.html")
			shell, origin, profile := publicMetadataTestShell, "https://app.test", publicMetadataProfile()
			switch name {
			case "malformed":
				shell = "<html><body>private-shell-without-head</body></html>"
			case "oversized":
				shell += strings.Repeat("x", maxPublicShellBytes)
			case "invalid origin":
				origin = "https://app.test?"
			case "unpublished":
				profile.Published = false
			}
			if name != "missing" {
				if err := os.WriteFile(file, []byte(shell), 0600); err != nil {
					t.Fatal(err)
				}
			}
			r := httptest.NewRequest(http.MethodGet, "/business/@public_shop", nil)
			r.Header.Set("Accept-Encoding", "gzip")
			w := httptest.NewRecorder()
			servePublicProfile(w, r, file, origin, profile)
			if w.Code != http.StatusServiceUnavailable || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Content-Encoding") != "" {
				t.Fatalf("unavailable profile did not fail closed: %d %v", w.Code, w.Header())
			}
			for _, secret := range []string{file, "private-shell", "public_shop", "private-owner", "آرایشگاه", "<html", "https://app.test"} {
				if strings.Contains(w.Body.String(), secret) {
					t.Errorf("error response exposes %q", secret)
				}
			}
		})
	}
}

func publicMetadataResponseBody(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	if w.Header().Get("Content-Encoding") != "gzip" {
		return w.Body.String()
	}
	reader, err := gzip.NewReader(bytes.NewReader(w.Body.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if err := reader.Close(); err != nil {
		t.Fatal(err)
	}
	return string(body)
}
