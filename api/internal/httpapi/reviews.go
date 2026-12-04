package httpapi

import (
	"crypto/hmac"
	"encoding/json"
	"errors"
	"net/http"

	staff "vaghty.com/barbers/internal/admin"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/reviews"
	"vaghty.com/barbers/internal/shop"
)

type reviewReason struct {
	Reason string `json:"reason"`
}

func reviewFail(w http.ResponseWriter, r *http.Request, e error) {
	switch {
	case errors.Is(e, reviews.ErrMissing), errors.Is(e, shop.ErrMissing):
		Fail(w, r, 404, "reviews.not_found", "نظر یا کسب‌وکار پیدا نشد.")
	case errors.Is(e, reviews.ErrRatingIneligible):
		Fail(w, r, 409, "reviews.appointment_ineligible", "فقط برای نوبت قطعی خودت می‌توانی امتیاز ثبت کنی.")
	case errors.Is(e, reviews.ErrBlocked):
		Fail(w, r, 400, "reviews.comment_blocked", "متن نظر قابل انتشار نیست. لطفاً آن را بازبینی کن.")
	case errors.Is(e, reviews.ErrInvalid), errors.Is(e, postgres.ErrInvalidKey):
		Fail(w, r, 400, "reviews.invalid", "امتیاز، متن یا دلیل را بررسی کن.")
	case errors.Is(e, reviews.ErrRate):
		w.Header().Set("Retry-After", "3600")
		Fail(w, r, 429, "reviews.rate_limit", "تعداد تغییرات زیاد است. بعداً دوباره تلاش کن.")
	case errors.Is(e, reviews.ErrConflict), errors.Is(e, postgres.ErrKeyReused), errors.Is(e, postgres.ErrInFlight):
		if errors.Is(e, postgres.ErrInFlight) {
			Fail(w, r, 409, "command.in_flight", "درخواست هنوز در حال بررسی است.")
			return
		}
		Fail(w, r, 409, "reviews.version_conflict", "اطلاعات تغییر کرده است. نسخهٔ تازه را دوباره بخوان.")
	default:
		Fail(w, r, 503, "reviews.unavailable", "نظرها موقتاً در دسترس نیستند.")
	}
}

func (a Auth) RegisterReviews(mux *http.ServeMux) {
	if a.Shop == nil {
		return
	}
	s := reviews.Store{DB: a.Shop.DB}
	customerRoot := "/v1/customer/businesses/{username}/review"
	mount := func(method, path, realm string, fn func(http.ResponseWriter, *http.Request, identity.Session)) {
		mux.Handle(method+" "+path, Origin(a.Origin, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, e := a.Service.Authenticate(r.Context(), realm, cookie(r, realm+"_session"))
			if e != nil {
				a.fail(w, r, e)
				return
			}
			if method != "GET" && !hmac.Equal([]byte(user.CSRF), []byte(r.Header.Get("X-CSRF-Token"))) {
				a.fail(w, r, identity.ErrCSRF)
				return
			}
			fn(w, r, user)
		})))
	}
	command := func(w http.ResponseWriter, r *http.Request, out postgres.Result, e error) {
		if e != nil {
			reviewFail(w, r, e)
			return
		}
		JSON(w, out.Status, json.RawMessage(out.Body))
	}
	cursor := func(w http.ResponseWriter, r *http.Request) (string, bool) {
		if len(r.URL.Query()["cursor"]) > 1 {
			reviewFail(w, r, reviews.ErrInvalid)
			return "", false
		}
		return r.URL.Query().Get("cursor"), true
	}
	mux.HandleFunc("GET /v1/public/businesses/{username}/reviews", func(w http.ResponseWriter, r *http.Request) {
		handle, e := shop.NormalizeUsername(r.PathValue("username"))
		if e != nil {
			reviewFail(w, r, reviews.ErrMissing)
			return
		}
		after, ok := cursor(w, r)
		if !ok {
			return
		}
		allowed, e := a.Shop.PublicBookingRate(r.Context(), a.ip(r))
		if e != nil {
			reviewFail(w, r, e)
			return
		}
		if !allowed {
			w.Header().Set("Retry-After", "60")
			Fail(w, r, 429, "reviews.rate_limit", "کمی صبر کن و دوباره تلاش کن.")
			return
		}
		out, e := s.List(r.Context(), handle, 0, after)
		if e != nil {
			reviewFail(w, r, e)
			return
		}
		JSON(w, 200, out)
	})
	mount("GET", customerRoot, "customer", func(w http.ResponseWriter, r *http.Request, user identity.Session) {
		handle, e := shop.NormalizeUsername(r.PathValue("username"))
		if e != nil {
			reviewFail(w, r, reviews.ErrMissing)
			return
		}
		out, e := s.Mine(r.Context(), handle, user.Principal)
		if e != nil {
			reviewFail(w, r, e)
			return
		}
		JSON(w, 200, out)
	})
	for _, method := range []string{"PUT", "DELETE"} {
		mount(method, customerRoot, "customer", func(w http.ResponseWriter, r *http.Request, user identity.Session) {
			handle, e := shop.NormalizeUsername(r.PathValue("username"))
			if e != nil {
				reviewFail(w, r, reviews.ErrMissing)
				return
			}
			v, ok := Version(w, r)
			if !ok {
				return
			}
			var in *reviews.Input
			if method == "PUT" {
				in = &reviews.Input{}
				if !Decode(w, r, in) {
					return
				}
			}
			out, e := s.Change(r.Context(), handle, r.Header.Get("Idempotency-Key"), user.Principal, v, in)
			command(w, r, out, e)
		})
	}
	appointment := "/v1/customer/bookings/{id}/rating"
	mount("GET", appointment, "customer", func(w http.ResponseWriter, r *http.Request, user identity.Session) {
		out, e := s.AppointmentRating(r.Context(), user.Principal, r.PathValue("id"))
		if e != nil {
			reviewFail(w, r, e)
			return
		}
		JSON(w, 200, out)
	})
	for _, method := range []string{"PUT", "DELETE"} {
		mount(method, appointment, "customer", func(w http.ResponseWriter, r *http.Request, user identity.Session) {
			version, ok := Version(w, r)
			if !ok {
				return
			}
			var in *reviews.AppointmentRatingInput
			if method == "PUT" {
				in = &reviews.AppointmentRatingInput{}
				if !Decode(w, r, in) {
					return
				}
			}
			out, e := s.ChangeAppointmentRating(r.Context(), user.Principal, r.PathValue("id"), r.Header.Get("Idempotency-Key"), version, in)
			command(w, r, out, e)
		})
	}
}

func (a *Admin) registerReviews(mount func(string, string, string, http.HandlerFunc)) {
	mount("GET", "/reviews/blocklist", staff.ReviewPermission, func(w http.ResponseWriter, r *http.Request) {
		out, e := a.Service.ReviewBlocklist(r.Context(), adminPrincipal(r))
		if e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, 200, out)
	})
	mount("POST", "/reviews/blocklist", staff.ReviewPermission, func(w http.ResponseWriter, r *http.Request) {
		v, ok := Version(w, r)
		if !ok {
			return
		}
		var in struct {
			ID      string `json:"id"`
			Phrase  string `json:"phrase"`
			Enabled *bool  `json:"enabled"`
			Reason  string `json:"reason"`
		}
		if !Decode(w, r, &in) {
			return
		}
		if in.Enabled == nil {
			a.fail(w, r, staff.ErrInvalid)
			return
		}
		out, e := a.Service.ReviewBlockRule(r.Context(), adminPrincipal(r), r.Header.Get("Idempotency-Key"), RequestID(r.Context()), v, staff.BlockRuleChange{ID: in.ID, Phrase: in.Phrase, Enabled: *in.Enabled, Reason: in.Reason})
		if e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, out.Status, json.RawMessage(out.Body))
	})
	mount("GET", "/reviews/{id}", staff.ReviewPermission, func(w http.ResponseWriter, r *http.Request) {
		out, e := a.Service.ReviewForModeration(r.Context(), adminPrincipal(r), r.PathValue("id"))
		if e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, 200, out)
	})
	mount("POST", "/reviews/{id}/hide", staff.ReviewPermission, func(w http.ResponseWriter, r *http.Request) {
		v, ok := Version(w, r)
		if !ok {
			return
		}
		var in reviewReason
		if !Decode(w, r, &in) {
			return
		}
		out, e := a.Service.HideReview(r.Context(), adminPrincipal(r), r.PathValue("id"), r.Header.Get("Idempotency-Key"), RequestID(r.Context()), v, in.Reason)
		if e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, out.Status, json.RawMessage(out.Body))
	})
}
