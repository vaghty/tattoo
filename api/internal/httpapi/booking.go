package httpapi

import (
	"crypto/hmac"
	"encoding/json"
	"net/http"
	"strings"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/publicsite"
	"vaghty.com/barbers/internal/shop"
)

func (a Auth) RegisterBooking(mux *http.ServeMux) {
	if a.Shop == nil {
		return
	}
	a.RegisterPrivateBookingDetails(mux)
	s := a.Shop
	send := func(w http.ResponseWriter, r *http.Request, out any, e error) {
		if e != nil {
			shopFail(w, r, e)
			return
		}
		JSON(w, 200, out)
	}
	command := func(w http.ResponseWriter, r *http.Request, result postgres.Result, e error) {
		if e != nil {
			shopFail(w, r, e)
			return
		}
		JSON(w, result.Status, json.RawMessage(result.Body))
	}
	public := func(method, path string, fn http.HandlerFunc) {
		mux.Handle(method+" /v1/public/businesses/{username}"+path, Origin(a.Origin, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			allowed, e := s.PublicBookingRate(r.Context(), a.ip(r))
			if e != nil {
				shopFail(w, r, e)
				return
			}
			if !allowed {
				w.Header().Set("Retry-After", "60")
				Fail(w, r, 429, "booking.rate_limit", "کمی صبر کن و دوباره تلاش کن.")
				return
			}
			fn(w, r)
		})))
	}
	public("GET", "", func(w http.ResponseWriter, r *http.Request) {
		out, e := s.PublicUsername(r.Context(), r.PathValue("username"))
		if e == nil {
			a.exposeWorkspaceURL(r, &out)
		}
		send(w, r, out, e)
	})
	public("GET", "/availability", func(w http.ResponseWriter, r *http.Request) {
		out, e := s.Availability(r.Context(), r.PathValue("username"), r.URL.Query().Get("date"), strings.Split(r.URL.Query().Get("services"), ","))
		send(w, r, out, e)
	})
	public("POST", "/quote", func(w http.ResponseWriter, r *http.Request) {
		var in shop.QuoteInput
		if !Decode(w, r, &in) {
			return
		}
		out, e := s.Quote(r.Context(), r.PathValue("username"), in)
		send(w, r, out, e)
	})
	customer := func(method, path string, fn func(http.ResponseWriter, *http.Request, identity.Session)) {
		mux.Handle(method+" /v1/customer/bookings"+path, Origin(a.Origin, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			session, e := a.Service.Authenticate(r.Context(), "customer", cookie(r, "customer_session"))
			if e != nil {
				a.fail(w, r, e)
				return
			}
			if method != "GET" && !hmac.Equal([]byte(session.CSRF), []byte(r.Header.Get("X-CSRF-Token"))) {
				a.fail(w, r, identity.ErrCSRF)
				return
			}
			fn(w, r, session)
		})))
	}
	customer("POST", "", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		var in shop.CheckoutInput
		if !Decode(w, r, &in) {
			return
		}
		if site := publicsite.From(r.Context()); site.Tenant {
			if !a.siteUsername(w, r, site, in.Username) {
				return
			}
			in.ExpectedBusinessID = site.BusinessID
		}
		out, e := s.CreateBooking(r.Context(), session.Principal, r.Header.Get("Idempotency-Key"), in)
		command(w, r, out, e)
	})
	customer("GET", "/{id}", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		out, e := s.CustomerBooking(r.Context(), session.Principal, r.PathValue("id"))
		send(w, r, out, e)
	})
	customer("POST", "/{id}/confirm", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		var in struct {
			Outcome string `json:"outcome"`
		}
		if !Decode(w, r, &in) {
			return
		}
		out, e := s.ConfirmBooking(r.Context(), session.Principal, r.Header.Get("Idempotency-Key"), r.PathValue("id"), in.Outcome)
		command(w, r, out, e)
	})
}
