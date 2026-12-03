// Package httpapi translates HTTP contracts; domain decisions live in use cases.
package httpapi

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
	"vaghty.com/barbers/internal/publicsite"
	"vaghty.com/barbers/internal/telemetry"
)

type requestKey struct{}

type Error struct {
	Code      string            `json:"code"`
	Message   string            `json:"message"`
	RequestID string            `json:"request_id"`
	Details   map[string]string `json:"details,omitempty"`
}

func RequestID(ctx context.Context) string { id, _ := ctx.Value(requestKey{}).(string); return id }

func JSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func Fail(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	JSON(w, status, Error{Code: code, Message: message, RequestID: RequestID(r.Context())})
}

// Decode bounds memory and rejects unknown fields and multiple JSON documents.
func Decode(w http.ResponseWriter, r *http.Request, out any) bool {
	if strings.Split(r.Header.Get("Content-Type"), ";")[0] != "application/json" {
		Fail(w, r, 415, "request.content_type", "اطلاعات را با قالب JSON ارسال کنید.")
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	err := decoder.Decode(out)
	if err == nil {
		var trailing any
		if decoder.Decode(&trailing) != io.EOF {
			err = errors.New("trailing JSON")
		}
	}
	if err != nil {
		var max *http.MaxBytesError
		if errors.As(err, &max) {
			Fail(w, r, 413, "request.too_large", "حجم درخواست بیش از حد مجاز است.")
		} else {
			Fail(w, r, 400, "request.invalid", "اطلاعات درخواست معتبر نیست.")
		}
		return false
	}
	return true
}

func Version(w http.ResponseWriter, r *http.Request) (int64, bool) {
	value := r.Header.Get("If-Match")
	if len(value) < 3 || value[0] != '"' || value[len(value)-1] != '"' {
		Fail(w, r, 428, "request.version_required", "صفحه را تازه کنید و دوباره تلاش کنید.")
		return 0, false
	}
	n, err := strconv.ParseInt(value[1:len(value)-1], 10, 64)
	if err != nil || n < 1 {
		Fail(w, r, 400, "request.invalid_version", "نسخهٔ اطلاعات معتبر نیست.")
		return 0, false
	}
	return n, true
}

// effectiveOrigin is sourced only from server configuration or the validated
// site context set by SiteBoundary. Request Host and forwarding headers are
// not an alternative source.
func effectiveOrigin(r *http.Request, origin string) string {
	if site := publicsite.From(r.Context()); site.RequestOrigin != "" {
		return site.RequestOrigin
	}
	return origin
}

// Origin is also used before authentication. Cookies alone do not prove that a
// browser mutation originated in this app. Vendor callbacks use separate routes.
func Origin(origin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		expected := effectiveOrigin(r, origin)
		if r.Method != "GET" && r.Method != "HEAD" && r.Method != "OPTIONS" && (r.Header.Get("Origin") != expected || r.Header.Get("Sec-Fetch-Site") == "cross-site") {
			Fail(w, r, 403, "request.origin", "این درخواست از نشانی مجاز ارسال نشده است.")
			return
		}
		next.ServeHTTP(w, r)
	})
}

type responseStatus struct {
	http.ResponseWriter
	status int
}

func (w *responseStatus) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
		w.ResponseWriter.WriteHeader(status)
	}
}
func (w *responseStatus) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(200)
	}
	return w.ResponseWriter.Write(p)
}
func (w *responseStatus) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	conn, buffer, err := http.NewResponseController(w.ResponseWriter).Hijack()
	if err == nil {
		w.status = http.StatusSwitchingProtocols
	}
	return conn, buffer, err
}
func (w *responseStatus) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b := make([]byte, 16)
		if _, err := rand.Read(b); err != nil {
			http.Error(w, "unavailable", 503)
			return
		}
		id := "req_" + hex.EncodeToString(b)
		ctx, span := telemetry.Start(r.Context())
		r = r.WithContext(context.WithValue(ctx, requestKey{}, id))
		w.Header().Set("X-Request-ID", id)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		recorder := &responseStatus{ResponseWriter: w}
		start := time.Now()
		defer func() {
			if recover() != nil {
				if recorder.status == 0 {
					Fail(recorder, r, 500, "internal.unavailable", "درخواست انجام نشد. دوباره بررسی کنید.")
				}
				slog.ErrorContext(r.Context(), "request panic", "request_id", id)
			}
			// No URL query, body, cookie, phone, IP or upstream error enters logs.
			status := recorder.status
			if status == 0 {
				status = 200
			}
			telemetry.Finish(r.Context(), span, requestMethod(r.Method), requestRoute(r), status, time.Since(start))
			if strings.HasPrefix(r.URL.Path, "/v1/") {
				slog.InfoContext(r.Context(), "request", "request_id", id, "trace_id", span.SpanContext().TraceID().String(), "span_id", span.SpanContext().SpanID().String(), "route", requestRoute(r), "method", requestMethod(r.Method), "status", status, "duration_ms", time.Since(start).Milliseconds())
			}
		}()
		next.ServeHTTP(recorder, r)
	})
}

// Only method-qualified API registrations are safe route labels. In particular,
// older ServeMux versions can put a concrete redirect path in Pattern.
// Unknown paths share one label rather than recording resource identifiers.
func requestRoute(r *http.Request) string {
	method, path, ok := strings.Cut(r.Pattern, " ")
	if ok && requestMethod(method) == method && strings.HasPrefix(path, "/v1/") {
		return r.Pattern
	}
	return "unmatched"
}

func requestMethod(method string) string {
	switch method {
	case "GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS":
		return method
	default:
		return "OTHER"
	}
}
