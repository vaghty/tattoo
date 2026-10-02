package httpapi

import (
	"context"
	"net/http"
	"strings"
	"time"
)

// Budget bounds queued database work per replica. Streams have a separate budget
// and never occupy the ordinary API semaphore for their entire lifetime.
func Budget(next http.Handler, requests, streams int) http.Handler {
	ordinary, live := make(chan struct{}, requests), make(chan struct{}, streams)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/v1/") || r.URL.Path == "/v1/health" || r.URL.Path == "/v1/ready" {
			next.ServeHTTP(w, r)
			return
		}
		isStream := r.URL.Path == "/v1/provider/notifications/stream"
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
		if !isStream {
			ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
			defer cancel()
			r = r.WithContext(ctx)
		}
		next.ServeHTTP(w, r)
	})
}
