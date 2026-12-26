package httpapi

import (
	"net/http"
	"net/url"

	"vaghty.com/barbers/internal/subscription"
)

// RegisterSubscription exposes owner-scoped access and invoice history.
// Existing grants and receipts remain readable with checkout closed.
func (a Auth) RegisterSubscription(mux routeRegistrar) {
	if a.Shop == nil || a.Service == nil {
		return
	}
	store := subscription.Store{DB: a.Shop.DB, CheckoutConfigured: a.Money.ProSalesConfigured()}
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
		w.Header().Set("Cache-Control", "no-store")
		JSON(w, http.StatusOK, status)
	})))
	// One current authenticated offer preview. The server derives the session
	// from its cookie and never accepts a caller-selected provider or digest.
	if a.Money != nil {
		mux.Handle("GET /v1/provider/subscription/quote", Origin(a.Origin, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			access := cookie(r, "provider_session")
			session, e := a.Service.Authenticate(r.Context(), "provider", access)
			if e != nil {
				a.fail(w, r, e)
				return
			}
			query, parseErr := url.ParseQuery(r.URL.RawQuery)
			values := query["offer_id"]
			if parseErr != nil || len(values) != 1 || len(query) != 1 || !subscription.ValidCommercialProviderOfferID(values[0]) {
				Fail(w, r, http.StatusBadRequest, "subscription.invalid_offer", "شناسهٔ پیشنهاد معتبر نیست.")
				return
			}
			if a.Money == nil || a.Money.CommercialProviderQuoteReader == nil {
				Fail(w, r, http.StatusServiceUnavailable, "subscription.quote_unavailable", "قیمت اختصاصی اشتراک موقتاً در دسترس نیست.")
				return
			}
			out, e := subscription.ReadCommercialProviderPreview(r.Context(), a.Money.CommercialProviderQuoteReader, session.ID, access, values[0], subscription.Rial(a.Money.MinimumPaymentRial()))
			if e != nil {
				Fail(w, r, http.StatusServiceUnavailable, "subscription.quote_unavailable", "قیمت اختصاصی اشتراک موقتاً در دسترس نیست.")
				return
			}
			JSON(w, http.StatusOK, out)
		})))
	}
	// Standalone observation: no legacy response or authorization depends on
	// this read, and a client cannot select a business or enable enforcement.
	mux.Handle("GET /v1/provider/capabilities", Origin(a.Origin, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		session, err := a.Service.Authenticate(r.Context(), "provider", cookie(r, "provider_session"))
		if err != nil {
			a.fail(w, r, err)
			return
		}
		out, err := store.ObserveCapabilities(r.Context(), session.Principal)
		if err != nil {
			Fail(w, r, http.StatusServiceUnavailable, "provider.capabilities_unavailable", "وضعیت دسترسی موقتاً در دسترس نیست.")
			return
		}
		JSON(w, http.StatusOK, out)
	})))
}
