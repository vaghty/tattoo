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
		terms := make([]term, 0, 4)
		for _, offer := range subscription.Catalogue() {
			terms = append(terms, term{offer.ID, offer.Plan, offer.PaidMonths, offer.PriceRial})
		}
		w.Header().Set("Cache-Control", "no-store")
		JSON(w, http.StatusOK, map[string]any{
			"catalogue_version": subscription.CatalogueVersion,
			"sales_enabled":     false,
			"terms":             terms,
			"promotion":         map[string]any{"status": "pending_policy", "matching_months": true},
			"pro":               map[string]any{"status": "future", "purchasable": false},
		})
	})
}
