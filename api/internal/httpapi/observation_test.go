package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// No test in this package runs in parallel while replacing the process logger.
func captureRequests(t *testing.T) *bytes.Buffer {
	t.Helper()
	var output bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&output, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return &output
}

func requestEvents(t *testing.T, output *bytes.Buffer) []map[string]any {
	t.Helper()
	var events []map[string]any
	decoder := json.NewDecoder(output)
	for {
		var event map[string]any
		if err := decoder.Decode(&event); err == io.EOF {
			return events
		} else if err != nil {
			t.Fatal(err)
		}
		events = append(events, event)
	}
}

func TestRequestObservationUsesTemplateAndRedactsInputs(t *testing.T) {
	output := captureRequests(t)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/customer/payments/{id}", func(w http.ResponseWriter, r *http.Request) {
		Fail(w, r, 422, "money.invalid", "private-response-message")
	})
	handler := Middleware(mux)
	for i := 0; i < 2; i++ {
		r := httptest.NewRequest("POST", "/v1/customer/payments/private-resource-id?token=private-query", strings.NewReader("private-body"))
		r.Header.Set("Cookie", "session=private-cookie")
		r.Header.Set("Authorization", "Bearer private-authorization")
		r.Header.Set("X-Request-ID", "private-client-request-id")
		r.Header.Set("X-Forwarded-For", "private-address")
		r.Header.Set("User-Agent", "private-user-agent")
		r.Header.Set("Origin", "https://private-origin.example")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != 422 || !strings.HasPrefix(w.Header().Get("X-Request-ID"), "req_") {
			t.Fatal("lost response/correlation", w.Code)
		}
	}
	raw := output.String()
	if strings.Contains(raw, "private-") {
		t.Fatal("request/response input entered log", raw)
	}
	events := requestEvents(t, output)
	if len(events) != 2 {
		t.Fatal("expected one completion per request", events)
	}
	for _, event := range events {
		if event["route"] != "POST /v1/customer/payments/{id}" || event["method"] != "POST" || event["status"] != float64(422) || event["duration_ms"] == nil || event["msg"] != "request" {
			t.Fatal("missing bounded completion fields", event)
		}
	}
	if events[0]["request_id"] == events[1]["request_id"] {
		t.Fatal("server correlation reused")
	}
}

func TestRequestObservationBoundsUnmatchedMethodAndHandlesStream(t *testing.T) {
	output := captureRequests(t)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/provider/notifications/stream", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		if err := http.NewResponseController(w).Flush(); err != nil {
			t.Fatal("observation broke stream flush", err)
		}
		_, _ = io.WriteString(w, "data: private-stream-payload\n\n")
	})
	handler := Middleware(mux)
	for _, r := range []*http.Request{
		httptest.NewRequest("PRIVATE_METHOD", "/v1/private-unmatched-resource?secret=private-query", nil),
		httptest.NewRequest("GET", "/v1/provider/notifications/stream", nil),
	} {
		handler.ServeHTTP(httptest.NewRecorder(), r)
	}
	raw := output.String()
	if strings.Contains(raw, "private-") || strings.Contains(raw, "PRIVATE_METHOD") {
		t.Fatal("unbounded request labels or stream body entered log", raw)
	}
	events := requestEvents(t, output)
	if len(events) != 2 || events[0]["route"] != "unmatched" || events[0]["method"] != "OTHER" || events[0]["status"] != float64(404) || events[1]["route"] != "GET /v1/provider/notifications/stream" || events[1]["status"] != float64(200) {
		t.Fatal("incorrect unmatched or stream observation", events)
	}
}

func TestRequestObservationPreservesOriginPanicAndRedirect(t *testing.T) {
	output := captureRequests(t)
	mux := http.NewServeMux()
	mux.Handle("POST /v1/provider/profile", Origin("https://allowed.example", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })))
	mux.HandleFunc("GET /v1/panic", func(http.ResponseWriter, *http.Request) { panic("private-panic") })
	mux.HandleFunc("GET /v1/payment-return", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/payment/?id=private-redirect", 303)
	})
	handler := Middleware(mux)
	for _, tc := range []struct {
		method, path string
		status       int
	}{
		{"POST", "/v1/provider/profile", 403}, {"GET", "/v1/panic", 500}, {"GET", "/v1/payment-return", 303},
	} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
		if w.Code != tc.status {
			t.Fatal("changed HTTP behavior", w.Code)
		}
	}
	if strings.Contains(output.String(), "private-") {
		t.Fatal("panic or redirect leaked")
	}
	events := requestEvents(t, output)
	completion := 0
	for _, event := range events {
		if event["msg"] == "request" {
			completion++
			if event["route"] == nil {
				t.Fatal("missing route template", event)
			}
		}
	}
	if completion != 3 {
		t.Fatal("lost request completion", events)
	}
}

func TestRequestObservationRedactsServeMuxSlashRedirect(t *testing.T) {
	output := captureRequests(t)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/resources/{id}/", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })
	w := httptest.NewRecorder()
	Middleware(mux).ServeHTTP(w, httptest.NewRequest("GET", "/v1/resources/private-resource", nil))
	if w.Code != http.StatusTemporaryRedirect {
		t.Fatal("redirect behavior changed", w.Code)
	}
	if strings.Contains(output.String(), "private-resource") {
		t.Fatal("ServeMux concrete redirect path entered log", output.String())
	}
	events := requestEvents(t, output)
	if len(events) != 1 || events[0]["route"] != "GET /v1/resources/{id}/" || events[0]["status"] != float64(307) {
		t.Fatal("unexpected redirect observation", events)
	}
}

func TestRequestObservationRejectsConcreteRedirectMetadata(t *testing.T) {
	output := captureRequests(t)
	// Earlier Go ServeMux versions supplied concrete paths for slash redirects.
	// Such methodless metadata must never become a logged resource identifier.
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Pattern = "/v1/resources/private-resource/"
		http.Redirect(w, r, r.Pattern, http.StatusMovedPermanently)
	})
	w := httptest.NewRecorder()
	Middleware(handler).ServeHTTP(w, httptest.NewRequest("GET", "/v1/resources/private-resource", nil))
	if strings.Contains(output.String(), "private-resource") {
		t.Fatal("concrete redirect metadata leaked", output.String())
	}
	events := requestEvents(t, output)
	if len(events) != 1 || events[0]["route"] != "unmatched" || events[0]["status"] != float64(301) {
		t.Fatal("unexpected concrete redirect observation", events)
	}
}
