package httpapi

import (
	"context"
	"net/http"
	"time"
)

// Budget bounds all work before host resolution, including database-backed public
// HTML and tenant assets. Health probes bypass admission. Streams have a separate budget
// and never occupy the ordinary API semaphore for their entire lifetime.
func Budget(next http.Handler, requests, streams int) http.Handler {
	ordinary, live := make(chan struct{}, requests), make(chan struct{}, streams)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/health" || r.URL.Path == "/v1/ready" {
			next.ServeHTTP(w, r)
			return
		}
		isStream := r.URL.Path == "/v1/provider/notifications/stream" || r.URL.Path == "/v1/customer/notifications/stream"
		slots := ordinary
		if isStream {
			slots = live
		}
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			w.Header().Set("Retry-After", "1")
			Fail(w, r, 503, "request.busy", "درخواست‌ها زیاد است؛ چند لحظه دیگر دوباره تلاش کنید.")
			return
		}
		request := r
		if !isStream {
			ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
			defer cancel()
			r = r.WithContext(ctx)
		}
		// Preserve the mux's bounded template through the deadline context copy.
		defer func() { request.Pattern = r.Pattern }()
		next.ServeHTTP(w, r)
	})
}
