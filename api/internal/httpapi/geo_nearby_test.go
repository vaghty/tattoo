package httpapi

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"vaghty.com/barbers/internal/geodiscovery"
	"vaghty.com/barbers/internal/publicsite"
)

const geoOrigin = "https://vaghty.test"
const geoPath = "/v1/public/discover/nearby"
const geoBody = `{"latitude":35.7212345,"longitude":51.4123456,"radius_meters":1000}`

func requestGeo(path, body string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, geoOrigin+path, strings.NewReader(body))
	r.Header.Set("Origin", geoOrigin)
	r.Header.Set("Content-Type", "application/json")
	return r
}

func TestGeoNearbyDraftExposureAndInput(t *testing.T) {
	a := Auth{Origin: geoOrigin}
	testCases := []struct {
		name       string
		prepare    func(*http.Request)
		path, body string
		status     int
		disabled   bool
	}{
		{name: "no admission configured", disabled: true, status: 404},
		{name: "site scope uses its own surface", prepare: func(r *http.Request) {
			*r = *r.WithContext(publicsite.With(r.Context(), publicsite.Site{Tenant: true, BusinessID: "fixture"}))
		}, status: 404},
		{name: "alternate host", prepare: func(r *http.Request) { r.Host = "other.vaghty.test" }, status: 404},
		{name: "GET will not carry coordinates", prepare: func(r *http.Request) { r.Method = http.MethodGet }, status: 405},
		{name: "cross site", prepare: func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }, status: 403},
		{name: "missing origin", prepare: func(r *http.Request) { r.Header.Del("Origin") }, status: 403},
		{name: "URL values never accepted", path: geoPath + "?latitude=35.7212345", status: 400},
		{name: "out of range", body: `{"latitude":100,"longitude":50,"radius_meters":30}`, status: 400},
		{name: "unknown fields rejected", body: `{"latitude":35,"longitude":50,"radius_meters":30,"business_id":"fixture"}`, status: 400},
		{name: "missing centre", body: `{"latitude":null,"longitude":51,"radius_meters":100}`, status: 400},
		{name: "over limit", body: `{"latitude":35,"longitude":51,"radius_meters":100,"limit":31}`, status: 400},
		{name: "wrong content type", prepare: func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }, status: 415},
		{name: "oversize body", body: strings.Repeat(" ", maxNearbyRequest+1) + geoBody, status: 413},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var reached bool
			find := func(context.Context, geodiscovery.Point, float64, int) ([]geodiscovery.NearbyPin, error) {
				reached = true
				return nil, nil
			}
			var admit nearbyAdmission = func(context.Context, string) (bool, error) { return true, nil }
			if tc.disabled {
				admit = nil
			}
			path, body := tc.path, tc.body
			if path == "" {
				path = geoPath
			}
			if body == "" {
				body = geoBody
			}
			r := requestGeo(path, body)
			if tc.prepare != nil {
				tc.prepare(r)
			}
			w := httptest.NewRecorder()
			a.nearbyDraftHandler(find, admit).ServeHTTP(w, r)
			if w.Code != tc.status || reached {
				t.Fatalf("response=%d query=%t: %s", w.Code, reached, w.Body.String())
			}
			if strings.Contains(w.Body.String(), "35.7212345") || w.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("private input echoed or response cacheable: %s", w.Body.String())
			}
		})
	}
}

func TestGeoNearbyDraftAdmissionOutputAndDeadline(t *testing.T) {
	a := Auth{Origin: geoOrigin}
	for _, test := range []struct {
		name              string
		allowed           bool
		admitErr, findErr error
		status            int
	}{
		{name: "minimal completed result", allowed: true, status: 200},
		{name: "denied", status: 429},
		{name: "admission unavailable", admitErr: errors.New("35.7212345"), status: 503},
		{name: "backend error stays private", allowed: true, findErr: errors.New("35.7212345"), status: 503},
		{name: "refine too dense area", allowed: true, findErr: geodiscovery.ErrNearbyBounds, status: 422},
	} {
		t.Run(test.name, func(t *testing.T) {
			var called bool
			find := func(ctx context.Context, p geodiscovery.Point, radius float64, limit int) ([]geodiscovery.NearbyPin, error) {
				called = true
				d, ok := ctx.Deadline()
				if !ok || time.Until(d) > 750*time.Millisecond || p != (geodiscovery.Point{Latitude: 35.7212345, Longitude: 51.4123456}) ||
					radius != 1000 || limit != 20 {
					t.Fatalf("bad query contract (deadline %t)", ok)
				}
				return []geodiscovery.NearbyPin{{BusinessID: "biz_fixture", Point: geodiscovery.Point{Latitude: 35.72, Longitude: 51.41}, DistanceMeters: 250}}, test.findErr
			}
			r := requestGeo(geoPath, geoBody)
			r.RemoteAddr = "192.0.2.12:10000"
			r.Header.Set("X-Forwarded-For", "192.0.2.13")
			w := httptest.NewRecorder()
			a.nearbyDraftHandler(find, func(_ context.Context, peer string) (bool, error) {
				if peer != "192.0.2.12" {
					t.Fatalf("unexpected peer %q", peer)
				}
				return test.allowed, test.admitErr
			}).ServeHTTP(w, r)
			body := w.Body.String()
			if w.Code != test.status || called != test.allowed || strings.Contains(body, "35.7212345") ||
				(w.Code == 200) != strings.Contains(body, `"business_id":"biz_fixture"`) ||
				w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Referrer-Policy") != "no-referrer" {
				t.Fatalf("response=%d query=%t: %s", w.Code, called, body)
			}
		})
	}
}

func TestGeoNearbyDraftMiddlewareDoesNotLogSearchLocation(t *testing.T) {
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })

	a := Auth{Origin: geoOrigin}
	mux := http.NewServeMux()
	mux.Handle("POST "+geoPath, a.nearbyDraftHandler(func(context.Context, geodiscovery.Point, float64, int) ([]geodiscovery.NearbyPin, error) {
		return nil, errors.New("35.7212345 51.4123456 synthetic backend details")
	}, func(context.Context, string) (bool, error) { return true, nil }))
	w := httptest.NewRecorder()
	Middleware(mux).ServeHTTP(w, requestGeo(geoPath, geoBody))
	entry := logs.String()
	if w.Code != 503 || !strings.Contains(entry, geoPath) ||
		strings.Contains(entry, "35.7212345") || strings.Contains(entry, "51.4123456") ||
		strings.Contains(entry, "synthetic backend details") {
		t.Fatalf("unexpected status/route logging: %d %q", w.Code, entry)
	}
}
