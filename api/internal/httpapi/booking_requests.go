package httpapi

import (
	"bytes"
	"crypto/hmac"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/media"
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
		if e != nil {
			bookingRequestFail(w, r, e)
			return
		}
		JSON(w, result.Status, json.RawMessage(result.Body))
	}
	for _, realm := range []string{"provider", "customer"} {
		mount(realm, "GET", "", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
			var out shop.BookingRequestPage
			var e error
			if realm == "provider" && r.URL.Query().Get("pending_custom") == "1" {
				out, e = s.ListPendingCustomBookingRequests(r.Context(), session.Principal)
			} else {
				out, e = s.ListBookingRequests(r.Context(), realm, session.Principal, r.URL.Query().Get("cursor"))
			}
			if e != nil {
				shopFail(w, r, e)
				return
			}
			if realm == "customer" {
				a.attestViewOwner(w, r, session)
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
		mount(realm, "GET", "/{id}/attachments/{file}", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
			site := publicsite.From(r.Context())
			mime, data, e := s.ReadBookingRequestAttachment(r.Context(), realm, session.Principal, site.BusinessID, r.PathValue("id"), r.PathValue("file"))
			if e != nil {
				shopFail(w, r, e)
				return
			}
			w.Header().Set("Content-Type", mime)
			w.Header().Set("Cache-Control", "private, no-store")
			w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'")
			http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))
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
	mount("customer", "GET", "/{id}/slots", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		query := r.URL.Query()
		version, ev := strconv.ParseInt(query.Get("version"), 10, 64)
		revision, er := strconv.ParseInt(query.Get("revision"), 10, 64)
		if version < 1 || revision < 1 || ev != nil || er != nil {
			shopFail(w, r, shop.ErrInvalid)
			return
		}
		site := publicsite.From(r.Context())
		out, e := s.CustomBookingRequestSlots(r.Context(), session.Principal, site.BusinessID, r.PathValue("id"), query.Get("date"), version, revision)
		if e != nil {
			bookingRequestFail(w, r, e)
			return
		}
		JSON(w, http.StatusOK, out)
	})
	mount("customer", "POST", "/custom", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		release, ok := media.AdmitUpload()
		if !ok {
			mediaFail(w, r, postgres.ErrInFlight)
			return
		}
		defer release()
		// Limit the upload window without affecting other routes. The reverse
		// proxy also bounds request bytes; timeout overrides can be unsupported
		// in tests, where requests have no network read deadline.
		controller := http.NewResponseController(w)
		limit := time.Now().Add(60 * time.Second)
		_ = controller.SetReadDeadline(limit)
		_ = controller.SetWriteDeadline(limit)
		in, e := parseCustomBookingRequest(w, r)
		if e != nil {
			var max *http.MaxBytesError
			switch {
			case errors.As(e, &max) || errors.Is(e, errRequestAttachmentSize):
				Fail(w, r, 413, "request.too_large", "حجم کل پیوست‌ها حداکثر ۵ مگابایت است.")
			case errors.Is(e, media.ErrInvalid):
				Fail(w, r, 400, "booking_request.attachment_invalid", "عکس JPEG یا PNG، ویدیوی کوتاه MP4 یا فایل صوتی معتبر انتخاب کن.")
			case errors.Is(e, media.ErrStorage):
				mediaFail(w, r, e)
			default:
				shopFail(w, r, shop.ErrInvalid)
			}
			return
		}
		if site := publicsite.From(r.Context()); site.Tenant {
			if !a.siteUsername(w, r, site, in.Username) {
				return
			}
			in.ExpectedBusinessID = site.BusinessID
		}
		out, e := s.CreateCustomBookingRequest(r.Context(), session.Principal, r.Header.Get("Idempotency-Key"), in)
		command(w, r, out, e)
	})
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

func bookingRequestFail(w http.ResponseWriter, r *http.Request, e error) {
	var stale shop.RequestRevisionError
	if errors.As(e, &stale) {
		JSON(w, http.StatusConflict, Error{Code: "booking_request.revision_changed", Message: "پیشنهاد عوض شده است. جزئیات نسخهٔ تازه را دوباره بررسی کن.", RequestID: RequestID(r.Context()), Details: map[string]string{"version": strconv.FormatInt(stale.Version, 10), "revision": strconv.FormatInt(stale.Revision, 10)}})
		return
	}
	shopFail(w, r, e)
}
