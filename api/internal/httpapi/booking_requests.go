package httpapi

import (
	"crypto/hmac"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/publicsite"
	"vaghty.com/barbers/internal/shop"
)

func (a Auth) RegisterBookingRequests(mux *http.ServeMux) {
	if a.Shop == nil {
		return
	}
	s := a.Shop
	mount := func(realm, method, path string, fn func(http.ResponseWriter, *http.Request, identity.Session)) {
		mux.Handle(method+" /v1/"+realm+"/booking-requests"+path, Origin(a.Origin, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			session, e := a.Service.Authenticate(r.Context(), realm, cookie(r, realm+"_session"))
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
	command := func(w http.ResponseWriter, r *http.Request, result postgres.Result, e error) {
		var stale shop.RequestRevisionError
		if errors.As(e, &stale) {
			JSON(w, http.StatusConflict, Error{Code: "booking_request.revision_changed", Message: "پیشنهاد عوض شده است. جزئیات نسخهٔ تازه را دوباره بررسی کن.", RequestID: RequestID(r.Context()), Details: map[string]string{"version": strconv.FormatInt(stale.Version, 10), "revision": strconv.FormatInt(stale.Revision, 10)}})
			return
		}
		if e != nil {
			shopFail(w, r, e)
			return
		}
		JSON(w, result.Status, json.RawMessage(result.Body))
	}
	for _, realm := range []string{"provider", "customer"} {
		mount(realm, "GET", "", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
			out, e := s.ListBookingRequests(r.Context(), realm, session.Principal, r.URL.Query().Get("cursor"))
			if e != nil {
				shopFail(w, r, e)
				return
			}
			JSON(w, http.StatusOK, out)
		})
		mount(realm, "GET", "/{id}", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
			site := publicsite.From(r.Context())
			out, e := s.GetBookingRequest(r.Context(), realm, session.Principal, site.BusinessID, r.PathValue("id"))
			if e != nil {
				shopFail(w, r, e)
				return
			}
			JSON(w, http.StatusOK, out)
		})
		mount(realm, "POST", "/{id}/respond", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
			var in shop.BookingRequestAction
			if !Decode(w, r, &in) {
				return
			}
			site := publicsite.From(r.Context())
			out, e := s.RespondBookingRequest(r.Context(), realm, session.Principal, site.BusinessID, r.PathValue("id"), r.Header.Get("Idempotency-Key"), in)
			command(w, r, out, e)
		})
	}
	mount("customer", "POST", "", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		var in shop.BookingRequestInput
		if !Decode(w, r, &in) {
			return
		}
		if site := publicsite.From(r.Context()); site.Tenant {
			if !a.siteUsername(w, r, site, in.Username) {
				return
			}
			in.ExpectedBusinessID = site.BusinessID
		}
		out, e := s.CreateBookingRequest(r.Context(), session.Principal, r.Header.Get("Idempotency-Key"), in)
		command(w, r, out, e)
	})
}
