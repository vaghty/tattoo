package httpapi

import (
	"crypto/hmac"
	"encoding/json"
	"errors"
	"net/http"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/publicsite"
	"vaghty.com/barbers/internal/shop"
)

func favoriteFail(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, shop.ErrInvalid) {
		Fail(w, r, 400, "favorites.invalid", "اطلاعات ذخیرهٔ کسب‌وکار معتبر نیست.")
		return
	}
	shopFail(w, r, err)
}

func (a Auth) mountFavorites(mux routeRegistrar) {
	mount := func(method, path string, fn func(http.ResponseWriter, *http.Request, int64)) {
		mux.Handle(method+" /v1/customer/favorites"+path, Origin(a.Origin, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// The production tenant allowlist already rejects these global
			// account routes; do not make a tenant handler a second entry.
			if publicsite.From(r.Context()).Tenant {
				siteMissing(w, r)
				return
			}
			user, err := a.Service.Authenticate(r.Context(), "customer", cookie(r, "customer_session"))
			if err != nil {
				a.fail(w, r, err)
				return
			}
			if method == "PUT" && !hmac.Equal([]byte(user.CSRF), []byte(r.Header.Get("X-CSRF-Token"))) {
				a.fail(w, r, identity.ErrCSRF)
				return
			}
			fn(w, r, user.Principal)
		})))
	}
	mount("GET", "", func(w http.ResponseWriter, r *http.Request, customer int64) {
		query := r.URL.Query()
		if len(query["cursor"]) > 1 {
			favoriteFail(w, r, shop.ErrInvalid)
			return
		}
		out, err := a.Shop.ListFavorites(r.Context(), customer, query.Get("cursor"))
		if err != nil {
			favoriteFail(w, r, err)
			return
		}
		JSON(w, http.StatusOK, out)
	})
	mount("GET", "/{businessID}", func(w http.ResponseWriter, r *http.Request, customer int64) {
		out, err := a.Shop.GetFavorite(r.Context(), customer, r.PathValue("businessID"))
		if err != nil {
			favoriteFail(w, r, err)
			return
		}
		JSON(w, http.StatusOK, out)
	})
	mount("PUT", "/{businessID}", func(w http.ResponseWriter, r *http.Request, customer int64) {
		var in struct {
			Saved *bool `json:"saved"`
		}
		if !Decode(w, r, &in) {
			return
		}
		if in.Saved == nil {
			favoriteFail(w, r, shop.ErrInvalid)
			return
		}
		out, err := a.Shop.SetFavorite(r.Context(), customer, r.Header.Get("Idempotency-Key"), r.PathValue("businessID"), *in.Saved)
		if err != nil {
			favoriteFail(w, r, err)
			return
		}
		JSON(w, out.Status, json.RawMessage(out.Body))
	})
}
