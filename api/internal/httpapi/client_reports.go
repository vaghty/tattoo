package httpapi

import (
	"crypto/hmac"
	"encoding/json"
	"net/http"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/shop"
)

// RegisterClientReports adds owner-only CRM and reporting routes. Root app
// registration invokes it once alongside RegisterShop.
func (a Auth) RegisterClientReports(mux routeRegistrar) {
	if a.Shop == nil {
		return
	}
	mount := func(method, path string, fn func(http.ResponseWriter, *http.Request, identity.Session)) {
		mux.Handle(method+" /v1/provider/"+path, Origin(a.Origin, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			session, err := a.Service.Authenticate(r.Context(), "provider", cookie(r, "provider_session"))
			if err != nil {
				a.fail(w, r, err)
				return
			}
			if method != "GET" && !hmac.Equal([]byte(session.CSRF), []byte(r.Header.Get("X-CSRF-Token"))) {
				a.fail(w, r, identity.ErrCSRF)
				return
			}
			fn(w, r, session)
		})))
	}
	mount("GET", "clients/{id}", func(w http.ResponseWriter, r *http.Request, s identity.Session) {
		out, err := a.Shop.ClientDetail(r.Context(), s.Principal, r.PathValue("id"))
		if err != nil {
			shopFail(w, r, err)
			return
		}
		JSON(w, 200, out)
	})
	mount("POST", "clients/import", func(w http.ResponseWriter, r *http.Request, s identity.Session) {
		var in shop.ClientImportInput
		if !Decode(w, r, &in) {
			return
		}
		out, err := a.Shop.ImportClients(r.Context(), s.Principal, r.Header.Get("Idempotency-Key"), in)
		if err != nil {
			shopFail(w, r, err)
			return
		}
		JSON(w, out.Status, json.RawMessage(out.Body))
	})
	mount("PATCH", "clients/{id}/contact", func(w http.ResponseWriter, r *http.Request, s identity.Session) {
		version, ok := Version(w, r)
		if !ok {
			return
		}
		var in struct {
			Name    *string             `json:"name"`
			Phone   *string             `json:"phone"`
			Profile *shop.ClientProfile `json:"profile"`
		}
		if !Decode(w, r, &in) {
			return
		}
		if in.Name == nil || in.Phone == nil || in.Profile == nil {
			shopFail(w, r, shop.ErrInvalid)
			return
		}
		out, err := a.Shop.SaveClientContact(r.Context(), s.Principal, r.Header.Get("Idempotency-Key"), r.PathValue("id"), version, shop.ClientContactInput{Name: *in.Name, Phone: *in.Phone, Profile: *in.Profile})
		if err != nil {
			shopFail(w, r, err)
			return
		}
		JSON(w, out.Status, json.RawMessage(out.Body))
	})
	mount("PATCH", "clients/{id}/note", func(w http.ResponseWriter, r *http.Request, s identity.Session) {
		v, ok := Version(w, r)
		if !ok {
			return
		}
		var in struct {
			Note *string `json:"private_note"`
		}
		if !Decode(w, r, &in) {
			return
		}
		if in.Note == nil {
			Fail(w, r, 400, "shop.invalid", "متن یادداشت را مشخص کن؛ متن خالی یادداشت را پاک می‌کند.")
			return
		}
		out, err := a.Shop.SaveClientNote(r.Context(), s.Principal, r.Header.Get("Idempotency-Key"), r.PathValue("id"), v, *in.Note)
		if err != nil {
			shopFail(w, r, err)
			return
		}
		JSON(w, out.Status, json.RawMessage(out.Body))
	})
	mount("GET", "clients/{id}/appointments", func(w http.ResponseWriter, r *http.Request, s identity.Session) {
		if len(r.URL.Query()["cursor"]) > 1 {
			Fail(w, r, 400, "shop.invalid", "فقط یک نشانگر صفحه مجاز است.")
			return
		}
		out, err := a.Shop.ClientAppointments(r.Context(), s.Principal, r.PathValue("id"), r.URL.Query().Get("cursor"))
		if err != nil {
			shopFail(w, r, err)
			return
		}
		JSON(w, 200, out)
	})
	mount("GET", "reports", func(w http.ResponseWriter, r *http.Request, s identity.Session) {
		q := r.URL.Query()
		if len(q["from"]) > 1 || len(q["to"]) > 1 {
			Fail(w, r, 400, "shop.invalid", "بازهٔ گزارش معتبر نیست.")
			return
		}
		out, err := a.Shop.Report(r.Context(), s.Principal, q.Get("from"), q.Get("to"))
		if err != nil {
			shopFail(w, r, err)
			return
		}
		JSON(w, 200, out)
	})
}
