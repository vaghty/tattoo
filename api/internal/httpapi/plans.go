package httpapi

import (
	"net/http"

	"vaghty.com/barbers/internal/subscription"
)

// RegisterPlans exposes approved catalogue prices, not a checkout or entitlement.
// Sales remain closed until persistent orders, capture accounting and approved
// policies are integrated. No environment flag can bypass that release gate.
func RegisterPlans(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/public/plans", func(w http.ResponseWriter, r *http.Request) {
		type term struct {
			ID         string            `json:"id"`
			Plan       subscription.Plan `json:"plan"`
			PaidMonths int               `json:"paid_months"`
			Price      subscription.Rial `json:"price_rial"`
		}
		offers := subscription.LaunchCatalogue()
		terms := make([]term, 0, len(offers))
		for _, offer := range offers {
			terms = append(terms, term{offer.ID, offer.Plan, offer.PaidMonths, offer.PriceRial})
		}
		w.Header().Set("Cache-Control", "no-store")
		JSON(w, http.StatusOK, map[string]any{
			"catalogue_version": subscription.LaunchCatalogueVersion,
			"sales_enabled":     false,
			"terms":             terms,
		})
	})
}
