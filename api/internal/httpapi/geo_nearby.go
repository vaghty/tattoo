package httpapi

import (
	"context"
	"errors"
	"math"
	"net/http"
	"net/url"
	"time"

	"vaghty.com/barbers/internal/geodiscovery"
	"vaghty.com/barbers/internal/publicsite"
)

const maxNearbyRequest = 1024

type nearbyLookup func(context.Context, geodiscovery.Point, float64, int) ([]geodiscovery.NearbyPin, error)
type nearbyAdmission func(context.Context, string) (bool, error)

// nearbyDraftHandler is not registered. Its future caller must provide an
// explicitly enabled feature and shared rate admission. It is an apex-only,
// read-only POST so the optional search centre never has to appear in a URL.
func (a Auth) nearbyDraftHandler(find nearbyLookup, admit nearbyAdmission) http.Handler {
	origin, err := url.Parse(a.Origin)
	configured := err == nil && origin.Scheme == "https" && origin.Host != "" &&
		origin.User == nil && origin.Path == "" && origin.RawQuery == "" &&
		!origin.ForceQuery && origin.Fragment == ""
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		site := publicsite.From(r.Context())
		if !configured || find == nil || admit == nil || r.Host != origin.Host ||
			site.Tenant || site.BusinessID != "" {
			siteMissing(w, r)
			return
		}
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			Fail(w, r, http.StatusMethodNotAllowed, "request.method", "روش درخواست معتبر نیست.")
			return
		}
		if r.Header.Get("Origin") != a.Origin || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
			Fail(w, r, http.StatusForbidden, "request.origin", "این درخواست از نشانی مجاز ارسال نشده است.")
			return
		}
		if r.URL.RawQuery != "" || r.URL.ForceQuery {
			Fail(w, r, http.StatusBadRequest, "geo.body_only", "موقعیت جست‌وجو را در آدرس نفرستید.")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 750*time.Millisecond)
		defer cancel()
		allowed, err := admit(ctx, a.ip(r))
		if err != nil {
			geoNearbyUnavailable(w, r)
			return
		}
		if !allowed {
			w.Header().Set("Retry-After", "60")
			Fail(w, r, http.StatusTooManyRequests, "geo.rate_limit", "کمی صبر کنید و دوباره جست‌وجو کنید.")
			return
		}
		var in struct {
			Latitude     *float64 `json:"latitude"`
			Longitude    *float64 `json:"longitude"`
			RadiusMeters *float64 `json:"radius_meters"`
			Limit        *int     `json:"limit"`
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxNearbyRequest)
		if !Decode(w, r, &in) {
			return
		}
		limit := 20
		if in.Limit != nil {
			limit = *in.Limit
		}
		if in.Latitude == nil || in.Longitude == nil || in.RadiusMeters == nil ||
			limit < 1 || limit > 30 || *in.RadiusMeters <= 0 || *in.RadiusMeters > 50_000 {
			Fail(w, r, http.StatusBadRequest, "geo.invalid", "محدودهٔ جست‌وجو معتبر نیست.")
			return
		}
		center := geodiscovery.Point{Latitude: *in.Latitude, Longitude: *in.Longitude}
		if !center.Valid() {
			Fail(w, r, http.StatusBadRequest, "geo.invalid", "محدودهٔ جست‌وجو معتبر نیست.")
			return
		}
		hits, err := find(ctx, center, *in.RadiusMeters, limit)
		if errors.Is(err, geodiscovery.ErrNearbyBounds) {
			Fail(w, r, 422, "geo.refine_area", "محدودهٔ کوچک‌تری برای جست‌وجو انتخاب کنید.")
			return
		}
		if err != nil || len(hits) > limit {
			geoNearbyUnavailable(w, r)
			return
		}
		// Encode only already approved business locations returned by the
		// store. No search input, account metadata or underlying errors.
		type resultPin struct {
			BusinessID     string  `json:"business_id"`
			Latitude       float64 `json:"latitude"`
			Longitude      float64 `json:"longitude"`
			DistanceMeters float64 `json:"distance_meters"`
		}
		out := make([]resultPin, 0, len(hits))
		for _, item := range hits {
			if item.BusinessID == "" || !item.Point.Valid() || math.IsNaN(item.DistanceMeters) ||
				item.DistanceMeters < 0 || item.DistanceMeters > *in.RadiusMeters {
				geoNearbyUnavailable(w, r)
				return
			}
			out = append(out, resultPin{item.BusinessID, item.Point.Latitude, item.Point.Longitude, item.DistanceMeters})
		}
		JSON(w, http.StatusOK, struct {
			Items []resultPin `json:"items"`
		}{out})
	})
}

func geoNearbyUnavailable(w http.ResponseWriter, r *http.Request) {
	Fail(w, r, http.StatusServiceUnavailable, "geo.unavailable", "جست‌وجوی نقشه موقتاً در دسترس نیست.")
}
