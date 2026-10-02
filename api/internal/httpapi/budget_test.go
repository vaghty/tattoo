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
