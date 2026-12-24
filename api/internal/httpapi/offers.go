package httpapi

import (
	"crypto/hmac"
	"encoding/json"
	"net/http"
	"strconv"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/offers"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/publicsite"
	"vaghty.com/barbers/internal/shop"
)

func (a Auth) RegisterOffers(mux routeRegistrar) {
	if a.Shop == nil {
		return
	}
	s := offers.Store{DB: a.Shop.DB, Identity: a.Service}
	mount := func(realm, method, path string, fn func(http.ResponseWriter, *http.Request, identity.Session)) {
		mux.Handle(method+" /v1/"+realm+path, Origin(a.Origin, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			session, e := a.Service.Authenticate(r.Context(), realm, cookie(r, realm+"_session"))
			if e != nil {
				a.fail(w, r, e)
				return
			}
			if method != "GET" && !hmac.Equal([]byte(session.CSRF), []byte(r.Header.Get("X-CSRF-Token"))) {
				a.fail(w, r, identity.ErrCSRF)
				return
			}
			fn(w, r, session)
		})))
	}
	send := func(w http.ResponseWriter, r *http.Request, v any, e error) {
		if e != nil {
			shopFail(w, r, e)
			return
		}
		JSON(w, 200, v)
	}
	command := func(w http.ResponseWriter, r *http.Request, v postgres.Result, e error) {
		if e != nil {
			shopFail(w, r, e)
			return
		}
		JSON(w, v.Status, json.RawMessage(v.Body))
	}
	mount("provider", "GET", "/offers/templates", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		list := offers.Templates()
		controls, e := offers.Configuration(r.Context(), s.DB)
		if e != nil {
			shopFail(w, r, e)
			return
		}
		rows, e := s.DB.Query(r.Context(), `SELECT template_id,enabled FROM offer_template_settings`)
		if e != nil {
			shopFail(w, r, e)
			return
		}
		settings := map[string]bool{}
		for rows.Next() {
			var id string
			var enabled bool
			if e = rows.Scan(&id, &enabled); e != nil {
				rows.Close()
				shopFail(w, r, e)
				return
			}
			settings[id] = enabled
		}
		e = rows.Err()
		rows.Close()
		if e != nil {
			shopFail(w, r, e)
			return
		}
		for i := range list {
			if list[i].Definition.Discount.Type == "percentage" {
				n, _ := offers.Amount(list[i].Definition.Discount.Value)
				list[i].Definition.Discount.Value = strconv.FormatInt(min(n, int64(controls.MaxPercentage)), 10)
				for j, tier := range list[i].Definition.Discount.Tiers {
					v, _ := offers.Amount(tier.Value)
					list[i].Definition.Discount.Tiers[j].Value = strconv.FormatInt(min(v, int64(controls.MaxPercentage)), 10)
				}
			}
			if list[i].Definition.PerCustomerLimit == 1 && list[i].Definition.Reward.Kind == "none" {
				list[i].Definition.PerCustomerLimit = controls.DefaultCustomerLimit
			}
			list[i].Enabled = list[i].Enabled && controls.Enabled && (list[i].Definition.Discount.Type != "fixed" || controls.FixedEnabled)
			if enabled, ok := settings[list[i].ID]; ok {
				list[i].Enabled = list[i].Enabled && enabled
			}
		}
		JSON(w, 200, list)
	})
	mount("provider", "GET", "/offers", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		v, e := s.List(r.Context(), session.Principal, r.URL.Query().Get("cursor"))
		send(w, r, v, e)
	})
	mount("provider", "POST", "/offers", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		var in offers.Mutation
		if !decodeOfferRecipients(w, r, &in) {
			return
		}
		v, e := s.Save(r.Context(), session.Principal, r.Header.Get("Idempotency-Key"), "", 0, in)
		command(w, r, v, e)
	})
	mount("provider", "GET", "/offers/{id}", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		v, e := s.Get(r.Context(), session.Principal, r.PathValue("id"))
		send(w, r, v, e)
	})
	mount("provider", "PUT", "/offers/{id}", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		version, ok := Version(w, r)
		if !ok {
			return
		}
		var in offers.Mutation
		if !decodeOfferRecipients(w, r, &in) {
			return
		}
		v, e := s.Save(r.Context(), session.Principal, r.Header.Get("Idempotency-Key"), r.PathValue("id"), version, in)
		command(w, r, v, e)
	})
	mount("provider", "POST", "/offers/{id}/actions", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		version, ok := Version(w, r)
		if !ok {
			return
		}
		var in struct {
			Action string `json:"action"`
		}
		if !Decode(w, r, &in) {
			return
		}
		v, e := s.Action(r.Context(), session.Principal, r.Header.Get("Idempotency-Key"), r.PathValue("id"), in.Action, version)
		command(w, r, v, e)
	})
	mount("provider", "POST", "/offers/{id}/assignments", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		version, ok := Version(w, r)
		if !ok {
			return
		}
		var in struct {
			ClientIDs []string `json:"client_ids"`
		}
		if !decodeOfferRecipients(w, r, &in) {
			return
		}
		v, e := s.Assign(r.Context(), session.Principal, r.Header.Get("Idempotency-Key"), r.PathValue("id"), version, in.ClientIDs)
		command(w, r, v, e)
	})
	mount("provider", "GET", "/offers/{id}/assignments", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		v, e := s.Assignments(r.Context(), session.Principal, r.PathValue("id"), r.URL.Query().Get("cursor"))
		send(w, r, v, e)
	})
	mount("provider", "DELETE", "/offers/{id}/assignments/{assignment}", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		v, e := s.Revoke(r.Context(), session.Principal, r.Header.Get("Idempotency-Key"), r.PathValue("id"), r.PathValue("assignment"))
		command(w, r, v, e)
	})
	mount("provider", "GET", "/offers/{id}/redemptions", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		v, e := s.Redemptions(r.Context(), session.Principal, r.PathValue("id"), r.URL.Query().Get("cursor"))
		send(w, r, v, e)
	})
	mount("provider", "GET", "/offers/{id}/performance", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		v, e := s.Insights(r.Context(), session.Principal, r.PathValue("id"))
		send(w, r, v, e)
	})
	mount("provider", "GET", "/offer-audience", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		days, _ := strconv.Atoi(r.URL.Query().Get("days"))
		milestone, _ := strconv.Atoi(r.URL.Query().Get("milestone"))
		v, e := s.Audience(r.Context(), session.Principal, offers.AudienceQuery{Kind: r.URL.Query().Get("kind"), Search: r.URL.Query().Get("q"), ServiceID: r.URL.Query().Get("service_id"), Cursor: r.URL.Query().Get("cursor"), Days: days, Milestone: milestone})
		send(w, r, v, e)
	})
	mount("provider", "GET", "/offer-segments", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		v, e := s.Segments(r.Context(), session.Principal)
		send(w, r, v, e)
	})
	mount("provider", "POST", "/offer-segments", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		var in offers.Segment
		if !decodeOfferRecipients(w, r, &in) {
			return
		}
		v, e := s.SaveSegment(r.Context(), session.Principal, r.Header.Get("Idempotency-Key"), in)
		command(w, r, v, e)
	})
	mount("provider", "GET", "/clients/{id}/offers", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		v, e := s.ClientArea(r.Context(), session.Principal, r.PathValue("id"))
		send(w, r, v, e)
	})
	// Preview is the real engine with server-owned CRM history and catalog prices.
	mount("provider", "POST", "/offers/preview", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		var in struct {
			ClientID string `json:"client_id"`
			Quote    struct {
				ServiceIDs []string `json:"service_ids"`
				Date       string   `json:"date"`
				Start      string   `json:"start"`
				OfferID    string   `json:"offer_id"`
			} `json:"quote"`
		}
		if !Decode(w, r, &in) {
			return
		}
		v, e := s.Preview(r.Context(), session.Principal, in.ClientID, in.Quote.ServiceIDs, in.Quote.Date, in.Quote.Start, in.Quote.OfferID)
		send(w, r, v, e)
	})
	mux.Handle("GET /v1/public/businesses/{username}/offers", Origin(a.Origin, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		allowed, e := a.Shop.PublicBookingRate(r.Context(), a.ip(r))
		if e != nil {
			shopFail(w, r, e)
			return
		}
		if !allowed {
			Fail(w, r, 429, "booking.rate_limit", "کمی صبر کن.")
			return
		}
		v, e := s.Public(r.Context(), r.PathValue("username"))
		send(w, r, v, e)
	})))
	mount("customer", "GET", "/offers", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		username := r.URL.Query().Get("business")
		if site := publicsite.From(r.Context()); site.Tenant {
			if username != "" && username != site.Username {
				siteMissing(w, r)
				return
			}
			username = site.Username
		}
		v, e := s.Customer(r.Context(), session.Principal, username, r.URL.Query().Get("cursor"))
		send(w, r, v, e)
	})
	mount("customer", "PUT", "/offers/preferences", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		var in offers.Preferences
		if !Decode(w, r, &in) {
			return
		}
		v, e := s.SavePreferences(r.Context(), session.Principal, r.Header.Get("Idempotency-Key"), in)
		command(w, r, v, e)
	})
	mount("customer", "POST", "/offers/read", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		var in struct {
			IDs []string `json:"ids"`
		}
		if !Decode(w, r, &in) {
			return
		}
		v, e := s.MarkRead(r.Context(), session.Principal, r.Header.Get("Idempotency-Key"), in.IDs)
		command(w, r, v, e)
	})
	mount("customer", "POST", "/offers/{id}/view", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		v, e := s.View(r.Context(), session.Principal, r.Header.Get("Idempotency-Key"), r.PathValue("id"))
		command(w, r, v, e)
	})
	mount("customer", "POST", "/businesses/{username}/quote", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		if site := publicsite.From(r.Context()); site.Tenant && !a.siteUsername(w, r, site, r.PathValue("username")) {
			return
		}
		var in shop.QuoteInput
		if !Decode(w, r, &in) {
			return
		}
		v, e := a.Shop.QuoteForCustomer(r.Context(), r.PathValue("username"), in, session.Principal)
		send(w, r, v, e)
	})
}
