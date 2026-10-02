package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDecodeGuards(t *testing.T) {
	for _, tc := range []struct {
		body, contentType string
		status            int
	}{
		{`{"name":"ok"}`, "application/json", 204},
		{`{"admin":true}`, "application/json", 400},
		{`{} {}`, "application/json", 400},
		{`{}`, "text/plain", 415},
		{`{"name":"` + strings.Repeat("x", 70<<10) + `"}`, "application/json", 413},
	} {
		r := httptest.NewRequest("POST", "/v1/test", strings.NewReader(tc.body))
		r.Header.Set("Content-Type", tc.contentType)
		w := httptest.NewRecorder()
		var data struct {
			Name string `json:"name"`
		}
		if Decode(w, r, &data) {
			w.WriteHeader(204)
		}
		if w.Code != tc.status {
			t.Errorf("got %d want %d", w.Code, tc.status)
		}
	}
}

func TestOriginAndRequestID(t *testing.T) {
	h := Middleware(Origin("https://staging.example", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		JSON(w, 200, map[string]string{"id": RequestID(r.Context())})
	})))
	for _, origin := range []string{"", "https://evil.example", "https://staging.example"} {
		r := httptest.NewRequest("POST", "/v1/test", nil)
		r.Header.Set("Origin", origin)
		r.Header.Set("X-Request-ID", "untrusted")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		want := 403
		if origin == "https://staging.example" {
			want = 200
		}
		if w.Code != want {
			t.Fatal(w.Code)
		}
		id := w.Header().Get("X-Request-ID")
		if !strings.HasPrefix(id, "req_") || !strings.Contains(w.Body.String(), id) {
			t.Fatal("missing server correlation")
		}
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("private response cacheable")
		}
	}
}

func TestVersionAndPanicRedaction(t *testing.T) {
	for _, v := range []string{"", "1", "*", "\"0\"", "\"1\""} {
		r := httptest.NewRequest("PATCH", "/", nil)
		r.Header.Set("If-Match", v)
		w := httptest.NewRecorder()
		_, ok := Version(w, r)
		if ok != (v == "\"1\"") {
			t.Fatal(v)
		}
	}
	w := httptest.NewRecorder()
	Middleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("secret") })).ServeHTTP(w, httptest.NewRequest("GET", "/v1/test", nil))
	if w.Code != 500 || strings.Contains(w.Body.String(), "secret") {
		t.Fatal("panic exposed")
	}
}
