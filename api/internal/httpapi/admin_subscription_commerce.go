package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	staff "vaghty.com/barbers/internal/admin"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/subscription"
)

func (a *Admin) registerSubscriptionCommerce(mount func(string, string, string, http.HandlerFunc)) {
	mount("GET", "/subscriptions/overview", staff.PermissionSubscriptionCatalogueRead, func(w http.ResponseWriter, r *http.Request) {
		out, e := a.Service.CommercialCatalogueOverview(r.Context(), adminPrincipal(r), r.URL.Query().Get("cursor"), RequestID(r.Context()))
		if e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, 200, out)
	})
	// The protected admin mount authenticates and enforces CSRF; the service
	// checks the action-specific permission before idempotent replay or mutation.
	mount("POST", "/subscriptions/offers/change", "", func(w http.ResponseWriter, r *http.Request) {
		var in staff.CommercialOfferInput
		if !Decode(w, r, &in) {
			return
		}
		if in.Version > 0 {
			version, ok := Version(w, r)
			if !ok {
				return
			}
			if version != in.Version {
				a.fail(w, r, staff.ErrConflict)
				return
			}
		} else if r.Header.Get("If-Match") != "" {
			a.fail(w, r, staff.ErrInvalid)
			return
		}
		out, e := a.Service.ChangeCommercialOffer(r.Context(), adminPrincipal(r), r.Header.Get("Idempotency-Key"), RequestID(r.Context()), in)
		if e != nil {
			a.failCommercialCommand(w, r, e)
			return
		}
		JSON(w, out.Status, json.RawMessage(out.Body))
	})
	mount("GET", "/subscriptions/promotions", staff.PermissionSubscriptionCatalogueRead, func(w http.ResponseWriter, r *http.Request) {
		out, e := a.Service.CommercialPromotions(r.Context(), adminPrincipal(r), r.URL.Query().Get("cursor"), RequestID(r.Context()))
		if e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, 200, out)
	})
	mount("POST", "/subscriptions/promotions/change", staff.PermissionSubscriptionPromotionsManage, func(w http.ResponseWriter, r *http.Request) {
		var in staff.CommercialPromotionInput
		if !Decode(w, r, &in) {
			return
		}
		if in.Version > 0 {
			version, ok := Version(w, r)
			if !ok {
				return
			}
			if version != in.Version {
				a.fail(w, r, staff.ErrConflict)
				return
			}
		} else if r.Header.Get("If-Match") != "" {
			a.fail(w, r, staff.ErrInvalid)
			return
		}
		out, e := a.Service.ChangeCommercialPromotion(r.Context(), adminPrincipal(r), r.Header.Get("Idempotency-Key"), RequestID(r.Context()), in)
		if e != nil {
			a.failCommercialCommand(w, r, e)
			return
		}
		JSON(w, out.Status, json.RawMessage(out.Body))
	})

	mount("GET", "/subscriptions/offers/{id}/history", staff.PermissionSubscriptionCatalogueRead, func(w http.ResponseWriter, r *http.Request) {
		out, e := a.Service.CommercialOfferHistory(r.Context(), adminPrincipal(r), r.PathValue("id"), r.URL.Query().Get("cursor"), RequestID(r.Context()))
		if e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, 200, out)
	})
	mount("GET", "/subscriptions/promotions/{id}/history", staff.PermissionSubscriptionCatalogueRead, func(w http.ResponseWriter, r *http.Request) {
		out, e := a.Service.CommercialPromotionHistory(r.Context(), adminPrincipal(r), r.PathValue("id"), r.URL.Query().Get("cursor"), RequestID(r.Context()))
		if e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, 200, out)
	})
	mount("GET", "/subscriptions/metrics", staff.PermissionSubscriptionCommerceMetricsRead, func(w http.ResponseWriter, r *http.Request) {
		out, e := a.Service.CommercialCatalogueMetrics(r.Context(), adminPrincipal(r), RequestID(r.Context()))
		if e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, 200, out)
	})

	mount("POST", "/subscriptions/economics-preview", staff.PermissionSubscriptionCommerceMetricsRead, func(w http.ResponseWriter, r *http.Request) {
		var in subscription.CommercialEconomicsInput
		if !Decode(w, r, &in) {
			return
		}
		out, e := a.Service.EstimateCommercialEconomics(r.Context(), adminPrincipal(r), in, RequestID(r.Context()))
		if e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, 200, out)
	})

	mount("POST", "/subscriptions/sales/pause", staff.PermissionSubscriptionSalesManage, func(w http.ResponseWriter, r *http.Request) {
		var in staff.CommercialSalesPauseInput
		if !Decode(w, r, &in) {
			return
		}
		version, ok := Version(w, r)
		if !ok {
			return
		}
		if version != in.Version {
			a.fail(w, r, staff.ErrConflict)
			return
		}
		out, e := a.Service.PauseCommercialSales(r.Context(), adminPrincipal(r), r.Header.Get("Idempotency-Key"), RequestID(r.Context()), in)
		if e != nil {
			a.failCommercialCommand(w, r, e)
			return
		}
		JSON(w, out.Status, json.RawMessage(out.Body))
	})

	mount("POST", "/subscriptions/command-status", staff.PermissionSubscriptionCatalogueRead, func(w http.ResponseWriter, r *http.Request) {
		var in staff.CommercialCommandStatusInput
		if !Decode(w, r, &in) {
			return
		}
		out, e := a.Service.CommercialCommandReceipt(r.Context(), adminPrincipal(r), in, RequestID(r.Context()))
		if e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, 200, out)
	})

}

// Separate retryable in-flight from definitive version/key conflicts so clients
// never create a new logical command after an ambiguous response.
func (a *Admin) failCommercialCommand(w http.ResponseWriter, r *http.Request, e error) {
	switch {
	case errors.Is(e, postgres.ErrInFlight):
		Fail(w, r, 409, "idempotency.in_flight", "درخواست هنوز در حال پردازش است. همان درخواست را دوباره بررسی کنید.")
	case errors.Is(e, postgres.ErrKeyReused):
		Fail(w, r, 409, "idempotency.key_reused", "شناسه درخواست با اطلاعات دیگری ثبت شده است.")
	default:
		a.fail(w, r, e)
	}
}
