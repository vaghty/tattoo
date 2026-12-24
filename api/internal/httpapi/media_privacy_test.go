package httpapi

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"vaghty.com/barbers/internal/media"
)

func TestMediaStorageErrorLogsRedactUpstreamDetails(t *testing.T) {
	output := captureRequests(t)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/provider/media/{id}", func(w http.ResponseWriter, r *http.Request) {
		mediaFail(w, r, fmt.Errorf("%w: fixture upstream GET https://fixture.invalid/private-media-id?token=private-token: private-body", media.ErrStorage))
	})
	w := httptest.NewRecorder()
	Middleware(mux).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/v1/provider/media/private-route-id?secret=private-query", nil))
	if w.Code != http.StatusServiceUnavailable || strings.Contains(w.Body.String(), "private-") {
		t.Fatal("wrong error response", w.Code, w.Body.String())
	}
	if strings.Contains(output.String(), "private-") {
		// Do not echo raw upstream log contents even in a failing test.
		t.Fatal("upstream private URL/body entered storage error log")
	}
	assertMediaWarning(t, requestEvents(t, output), "media storage unavailable", media.ErrStorage.Error(), w.Header().Get("X-Request-ID"))
}

type failingMediaWriter struct {
	*httptest.ResponseRecorder
	writes int
}

func (w *failingMediaWriter) Write([]byte) (int, error) {
	w.writes++
	return 0, fmt.Errorf("synthetic transport error: https://fixture.invalid/private-object?token=private-stream-token")
}

func TestMediaStreamErrorLogsRedactTransportDetails(t *testing.T) {
	// Loopback only, synthetic media bytes and dummy credentials. No actual
	// object-store, private file, external host or signed URL is used.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "16")
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Last-Modified", time.Unix(1, 0).UTC().Format(http.TimeFormat))
		w.Header().Set("ETag", "\"fixture\"")
		_, _ = io.WriteString(w, "0123456789abcdef")
	}))
	defer server.Close()
	objects, err := media.NewObjects(strings.TrimPrefix(server.URL, "http://"), false, "fixture-bucket", "fixture-access", "fixture-secret")
	if err != nil {
		t.Fatal(err)
	}
	output := captureRequests(t)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/provider/media/{id}", func(w http.ResponseWriter, r *http.Request) {
		serveObject(w, r, objects, media.File{Key: "fixture-object", MIME: "image/jpeg", Size: 16})
	})
	w := &failingMediaWriter{ResponseRecorder: httptest.NewRecorder()}
	Middleware(mux).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/v1/provider/media/private-route-id?secret=private-query", nil))
	if w.Code != http.StatusOK || w.writes != 1 {
		t.Fatalf("stream failure not exercised: status %d, writes %d", w.Code, w.writes)
	}
	if strings.Contains(output.String(), "private-") {
		t.Fatal("upstream private URL entered stream interruption log")
	}
	assertMediaWarning(t, requestEvents(t, output), "media stream interrupted", "media.stream_interrupted", w.Header().Get("X-Request-ID"))
}

func assertMediaWarning(t *testing.T, events []map[string]any, message, code, requestID string) {
	t.Helper()
	matches := 0
	for _, event := range events {
		if event["msg"] == message {
			matches++
			if event["level"] != "WARN" || event["error_code"] != code || event["request_id"] != requestID || !strings.HasPrefix(requestID, "req_") {
				t.Fatal("missing bounded warning or server-owned correlation")
			}
			if _, ok := event["error"]; ok {
				t.Fatal("unbounded raw error in log")
			}
		}
	}
	if matches != 1 {
		t.Fatalf("wanted exactly one bounded %s warning, got %d", message, matches)
	}
}
