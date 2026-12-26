package httpapi

import (
	"net/http"

	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/subscription"
)

// RegisterPlans exposes prices before authentication, without customer or
// marketer identity. Private finance controls fail closed for new sales.
func RegisterPlans(mux routeRegistrar, finance ...*money.Store) {
	var store *money.Store
	if len(finance) > 0 {
		store = finance[0]
	}
	mux.HandleFunc("GET /v1/public/plans", func(w http.ResponseWriter, r *http.Request) {
		if store != nil && store.CommercialPublicCatalogueReader != nil {
			visible, catalogue, e := subscription.ReadCommercialPublicProjection(r.Context(), store.CommercialPublicCatalogueReader, subscription.Rial(store.MinimumPaymentRial()))
			if e != nil {
				Fail(w, r, http.StatusServiceUnavailable, "subscription.catalogue_unavailable", "فهرست اشتراک موقتاً در دسترس نیست.")
				return
			}
			if visible {
				JSON(w, http.StatusOK, catalogue)
				return
			}
		}
		type term struct {
			ID         string            `json:"id"`
			Plan       subscription.Plan `json:"plan"`
			PaidMonths int               `json:"paid_months"`
			Price      subscription.Rial `json:"price_rial"`
		}
		offers := store.AvailableProOffers()
		terms := make([]term, 0, len(offers))
		for _, offer := range offers {
			terms = append(terms, term{offer.ID, offer.Plan, offer.PaidMonths, offer.PriceRial})
		}
		enabled, _ := store.ProSubscriptionSalesOpen(r.Context())
		w.Header().Set("Cache-Control", "no-store")
		JSON(w, http.StatusOK, map[string]any{
			"catalogue_version": subscription.ProCatalogueVersion,
			"sales_enabled":     enabled,
			"terms":             terms,
		})
	})
	mux.HandleFunc("GET /v1/public/plans/referral", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		values := r.URL.Query()["code"]
		valid := false
		if len(values) == 1 {
			v, err := store.ValidProReferral(r.Context(), values[0])
			if err != nil {
				Fail(w, r, http.StatusServiceUnavailable, "subscription.referral_unavailable", "بررسی کد معرفی موقتاً در دسترس نیست.")
				return
			}
			valid = v
		}
		JSON(w, http.StatusOK, map[string]bool{"valid": valid})
	})
}
