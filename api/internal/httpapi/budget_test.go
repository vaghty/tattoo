package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBudgetDoesNotLetStreamsStarveRequests(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	handler := Budget(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/provider/notifications/stream" {
			close(entered)
			<-release
		}
		w.WriteHeader(204)
	}), 1, 1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/v1/provider/notifications/stream", nil))
	}()
	<-entered
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("GET", "/v1/provider/home", nil))
	if w.Code != 204 {
		t.Fatal("stream occupied API capacity")
	}
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("GET", "/v1/provider/notifications/stream", nil))
	if w.Code != 503 || w.Header().Get("Retry-After") != "1" {
		t.Fatal("no overload protection")
	}
	close(release)
	<-done
}

func TestBudgetCoversPublicResolutionAndReportsOverload(t *testing.T) {
	output := captureRequests(t)
	entered, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	mux := http.NewServeMux()
	mux.HandleFunc("GET /business/{username}", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := r.Context().Deadline(); !ok {
			t.Error("public lookup has no deadline")
		}
		close(entered)
		<-release
		w.WriteHeader(204)
	})
	mux.HandleFunc("GET /v1/ready", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	handler := Middleware(Budget(mux, 1, 1))
	go func() {
		defer close(done)
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/business/private-name", nil))
	}()
	<-entered
	for _, path := range []string{"/business/another-private-name", "/v1/provider/home"} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 503 || w.Header().Get("X-Request-ID") == "" || w.Header().Get("Retry-After") != "1" {
			t.Errorf("missing admission/correlation: %d %v", w.Code, w.Header())
		}
	}
	ready := httptest.NewRecorder()
	handler.ServeHTTP(ready, httptest.NewRequest("GET", "/v1/ready", nil))
	if ready.Code != 200 {
		t.Error("readiness starved")
	}
	close(release)
	<-done
	events := requestEvents(t, output)
	if len(events) != 2 || events[0]["status"] != float64(503) || events[1]["route"] != "GET /v1/ready" {
		t.Fatalf("missing overload observation: %v", events)
	}
}

func TestBudgetPreservesRequestRoute(t *testing.T) {
	output := captureRequests(t)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/resources/{id}", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })
	w := httptest.NewRecorder()
	Middleware(Budget(mux, 1, 1)).ServeHTTP(w, httptest.NewRequest("GET", "/v1/resources/private-id", nil))
	events := requestEvents(t, output)
	if len(events) != 1 || events[0]["route"] != "GET /v1/resources/{id}" {
		t.Fatalf("deadline lost template: %v", events)
	}
}
