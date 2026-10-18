package httpapi

import (
	"crypto/hmac"
	"encoding/json"
	"net/http"

	"vaghty.com/barbers/internal/identity"
)

func (a Auth) RegisterPlanInterest(mux *http.ServeMux) {
	if a.Shop == nil {
		return
	}
	guard := func(method, path string, fn func(http.ResponseWriter, *http.Request, identity.Session)) {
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
	guard("GET", "plan-interest", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		out, err := a.Shop.PlanInterests(r.Context(), session.Principal)
		if err != nil {
			shopFail(w, r, err)
			return
		}
		JSON(w, 200, out)
	})
	guard("PUT", "plan-interest/{plan}", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		var in struct {
			Interested *bool `json:"interested"`
		}
		if !Decode(w, r, &in) {
			return
		}
		if in.Interested == nil {
			Fail(w, r, 400, "request.invalid", "انتخاب علاقه‌مندی را مشخص کن.")
			return
		}
		out, err := a.Shop.SetPlanInterest(r.Context(), session.Principal, r.Header.Get("Idempotency-Key"), r.PathValue("plan"), *in.Interested)
		if err != nil {
			shopFail(w, r, err)
			return
		}
		JSON(w, out.Status, json.RawMessage(out.Body))
	})
}
