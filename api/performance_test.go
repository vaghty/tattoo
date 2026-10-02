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
