package main

import (
	"compress/gzip"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPoolBudgetConfiguration(t *testing.T) {
	t.Setenv("DB_POOL_MAX_CONNS", "12")
	c, e := databaseConfig("postgres://test:test@localhost/test", true)
	if e != nil || c.MaxConns != 12 || c.ConnConfig.RuntimeParams["statement_timeout"] != "10000" {
		t.Fatalf("runtime config %v %v", c, e)
	}
	c, e = databaseConfig("postgres://test:test@localhost/test", false)
	if e != nil || c.ConnConfig.RuntimeParams["statement_timeout"] != "" {
		t.Fatal("migration unexpectedly constrained", e)
	}
	t.Setenv("DB_POOL_MAX_CONNS", "0")
	if _, e = databaseConfig("postgres://localhost/test", true); e == nil {
		t.Fatal("invalid budget accepted")
	}
}
func TestStaticGzipAndCaching(t *testing.T) {
	dir := t.TempDir()
	if e := os.MkdirAll(filepath.Join(dir, "_next/static"), 0700); e != nil {
		t.Fatal(e)
	}
	content := strings.Repeat("const appointment = 1;", 100)
	file := filepath.Join(dir, "_next/static/test.js")
	if e := os.WriteFile(file, []byte(content), 0600); e != nil {
		t.Fatal(e)
	}
	f, e := os.Create(file + ".gz")
	if e != nil {
		t.Fatal(e)
	}
	z := gzip.NewWriter(f)
	z.Write([]byte(content))
	z.Close()
	f.Close()
	handler := routes(func(context.Context) error { return nil }, dir)
	for _, encoding := range []string{"gzip", "br, gzip;q=0.8", "gzip;q=0", "identity"} {
		r := httptest.NewRequest("GET", "/_next/static/test.js", nil)
		r.Header.Set("Accept-Encoding", encoding)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != 200 || !strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
			t.Fatalf("bad static response: %d %v", w.Code, w.Header())
		}
		if acceptsGzip(encoding) {
			if w.Header().Get("Content-Encoding") != "gzip" {
				t.Fatal("not compressed")
			}
			g, e := gzip.NewReader(w.Body)
			if e != nil {
				t.Fatal(e)
			}
			raw, _ := io.ReadAll(g)
			if string(raw) != content {
				t.Fatal("bad compressed body")
			}
		} else if w.Body.String() != content {
			t.Fatal("identity body changed")
		}
	}
	r := httptest.NewRequest("HEAD", "/_next/static/test.js", nil)
	r.Header.Set("Accept-Encoding", "gzip")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != http.StatusOK || w.Body.Len() != 0 {
		t.Fatal("HEAD body")
	}
}

func TestStaticEncodingNegotiation(t *testing.T) {
	dir := t.TempDir()
	for extension, data := range map[string]string{"": "original", ".gz": "gzip variant", ".br": "brotli variant"} {
		if err := os.WriteFile(filepath.Join(dir, "bundle.js"+extension), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	handler := routes(func(context.Context) error { return nil }, dir)
	for _, tc := range []struct{ accept, want, body string }{
		{"gzip, br", "br", "brotli variant"},
		{"br;q=0.6, GZIP;q=0.8", "gzip", "gzip variant"},
		{"br;q=0, gzip;q=0", "", "original"},
		{"identity;q=1,br;q=0.5", "", "original"},
		{"br;q=0, *;q=1", "gzip", "gzip variant"},
		{"br;q=invalid", "", "original"},
	} {
		r := httptest.NewRequest("GET", "/bundle.js", nil)
		r.Header.Set("Accept-Encoding", tc.accept)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != 200 || w.Header().Get("Content-Encoding") != tc.want || w.Body.String() != tc.body || !strings.Contains(w.Header().Get("Vary"), "Accept-Encoding") {
			t.Errorf("%q: %d %v %q", tc.accept, w.Code, w.Header(), w.Body.String())
		}
	}
	r := httptest.NewRequest("GET", "/bundle.js", nil)
	r.Header.Set("Accept-Encoding", "br")
	r.Header.Set("Range", "bytes=0-2")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != 206 || w.Body.String() != "ori" || w.Header().Get("Content-Encoding") != "" {
		t.Fatalf("range: %d %v %q", w.Code, w.Header(), w.Body.String())
	}
}
