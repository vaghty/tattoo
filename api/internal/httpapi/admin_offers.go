package httpapi

import (
	"encoding/json"
	"net/http"
	"vaghty.com/barbers/internal/offers"
)

func (a *Admin) registerOfferControls(mount func(string, string, string, http.HandlerFunc)) {
	mount("GET", "/offers/{id}", "offers.read", func(w http.ResponseWriter, r *http.Request) {
		out, e := a.Service.UnsafeAllTenantsOffer(r.Context(), adminPrincipal(r), r.PathValue("id"), RequestID(r.Context()))
		if e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, 200, out)
	})
	mount("GET", "/offers/configuration", "offers.read", func(w http.ResponseWriter, r *http.Request) {
		out, e := a.Service.OfferConfiguration(r.Context(), adminPrincipal(r), RequestID(r.Context()))
		if e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, 200, out)
	})
	mount("POST", "/offers/controls", "offers.manage", func(w http.ResponseWriter, r *http.Request) {
		var in offers.ControlInput
		if !Decode(w, r, &in) {
			return
		}
		out, e := a.Service.OfferControl(r.Context(), adminPrincipal(r), r.Header.Get("Idempotency-Key"), RequestID(r.Context()), in)
		if e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, out.Status, json.RawMessage(out.Body))
	})
}
