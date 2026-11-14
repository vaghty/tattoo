package httpapi

import (
	"net/http"

	"vaghty.com/barbers/internal/subscription"
)

// RegisterSubscription exposes owner-scoped access and invoice history.
// Checkout mutations are mounted with the payment routes and require approved controls.
func (a Auth) RegisterSubscription(mux *http.ServeMux) {
	if a.Shop == nil || a.Service == nil {
		return
	}
	store := subscription.Store{DB: a.Shop.DB}
	mux.Handle("GET /v1/provider/subscription", Origin(a.Origin, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, err := a.Service.Authenticate(r.Context(), "provider", cookie(r, "provider_session"))
		if err != nil {
			a.fail(w, r, err)
			return
		}
		status, err := store.Owner(r.Context(), session.Principal)
		if err != nil {
			Fail(w, r, http.StatusServiceUnavailable, "subscription.unavailable", "وضعیت اشتراک موقتاً در دسترس نیست. دوباره تلاش کنید.")
			return
		}
		if status.SalesEnabled && a.Money != nil && a.Money.PaymentsEnabled {
			status.CheckoutEnabled = true
			status.AdmissionReason = "ready"
		}
		w.Header().Set("Cache-Control", "no-store")
		JSON(w, http.StatusOK, status)
	})))
}
