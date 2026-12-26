package httpapi

import (
	"crypto/hmac"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"vaghty.com/barbers/internal/campaign"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/offers"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/sms"
	"vaghty.com/barbers/internal/subscription"
)

func moneyFail(w http.ResponseWriter, r *http.Request, e error) {
	status, code, message := 503, "money.unavailable", "این عملیات اکنون در دسترس نیست. وضعیت را دوباره بررسی کن."
	switch {
	case offers.IsChanged(e), errors.Is(e, offers.ErrUnavailable), errors.Is(e, offers.ErrMissing):
		shopFail(w, r, e)
		return
	case errors.Is(e, money.ErrReferral):
		status, code, message = 400, "subscription.referral_invalid", "کد معرفی معتبر نیست. می‌تونی بدون کد ادامه بدی."
	case errors.Is(e, money.ErrInvalid):
		status, code, message = 400, "money.invalid", "مبلغ و اطلاعات واردشده را بررسی کن."
	case errors.Is(e, money.ErrFunds):
		status, code, message = 409, "money.insufficient", "اعتبار کافی نیست. موجودی را افزایش بده."
	case errors.Is(e, money.ErrMissing):
		status, code, message = 404, "money.not_found", "این مورد در دسترس نیست."
	case errors.Is(e, subscription.ErrCommercialQuoteStale):
		status, code, message = 409, "subscription.price_stale", "قیمت یا شرایط تغییر کرده است. قیمت تازه را بررسی و دوباره تأیید کن."
	case errors.Is(e, money.ErrConflict):
		status, code, message = 409, "money.conflict", "وضعیت تغییر کرده یا درخواست دیگری در جریان است. اطلاعات را تازه کن."
	case errors.Is(e, money.ErrKYC):
		status, code, message = 409, "money.kyc_required", "برای برداشت، اطلاعات هویتی و شبا باید تأیید شوند."
	case errors.Is(e, money.ErrFresh):
		status, code, message = 403, "money.fresh_auth_required", "برای امنیت حساب، شمارهٔ خودت را با کد تازه تأیید کن."
	case errors.Is(e, postgres.ErrInFlight), errors.Is(e, postgres.ErrKeyReused), errors.Is(e, postgres.ErrInvalidKey):
		shopFail(w, r, e)
		return
	}
	Fail(w, r, status, code, message)
}
func (a Auth) RegisterMoney(mux routeRegistrar) {
	if a.Money == nil {
		return
	}
	s := a.Money
	send := func(w http.ResponseWriter, r *http.Request, out any, e error) {
		if e != nil {
			moneyFail(w, r, e)
			return
		}
		JSON(w, 200, out)
	}
	command := func(w http.ResponseWriter, r *http.Request, out postgres.Result, e error) {
		if e != nil {
			moneyFail(w, r, e)
			return
		}
		JSON(w, out.Status, json.RawMessage(out.Body))
	}
	authenticated := func(realm, method, path string, fn func(http.ResponseWriter, *http.Request, identity.Session)) {
		mux.Handle(method+" /v1/"+realm+path, Origin(a.Origin, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if realm == "provider" && (path == "/subscription/purchase-receipt" || (method == "GET" && path == "/payments/{id}" && s.CommercialProviderPaymentStatusReader != nil)) {
				w.Header().Set("Cache-Control", "no-store")
			}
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
	// Limit the finance surface by method and realm. Payment reads also
	// verify the owner and linked subscription order in Store.Payment.
	mount := func(realm, method, path string, fn func(http.ResponseWriter, *http.Request, identity.Session)) {
		if s.SubscriptionOnly() {
			switch method + " " + realm + path {
			case "GET provider/subscription/offers", "POST provider/subscription/purchase", "POST provider/subscription/purchase-receipt",
				"GET provider/payments/{id}", "POST provider/payments/{id}/simulate",
				"GET customer/bookings", "POST customer/bookings/{id}/cancel":
			default:
				return
			}
		}
		authenticated(realm, method, path, fn)
	}
	mount("provider", "GET", "/subscription/offers", func(w http.ResponseWriter, r *http.Request, _ identity.Session) {
		enabled, _ := s.ProSubscriptionSalesOpen(r.Context())
		w.Header().Set("Cache-Control", "no-store")
		JSON(w, 200, map[string]any{"items": s.AvailableProOffers(), "sales_enabled": enabled})
	})
	mount("provider", "POST", "/subscription/purchase", func(w http.ResponseWriter, r *http.Request, p identity.Session) {
		var in money.SubscriptionCheckout
		if !Decode(w, r, &in) {
			return
		}
		out, e := s.CheckoutSubscription(r.Context(), p.Principal, r.Header.Get("Idempotency-Key"), in)
		command(w, r, out, e)
	})
	// Read-only POST keeps original referral/body and key out of URLs. This is
	// not an idempotent command invocation and never authorizes fresh purchase.
	mount("provider", "POST", "/subscription/purchase-receipt", func(w http.ResponseWriter, r *http.Request, p identity.Session) {
		keys := r.Header.Values("Idempotency-Key")
		if len(keys) != 1 || !subscription.ValidProviderReceiptKey(keys[0]) || r.URL.RawQuery != "" {
			Fail(w, r, http.StatusBadRequest, "subscription.invalid_receipt", "شناسهٔ رسید معتبر نیست.")
			return
		}
		var in money.SubscriptionCheckout
		if !Decode(w, r, &in) {
			return
		}
		out, e := s.ReadOwnSubscriptionReceipt(r.Context(), p.ID, cookie(r, "provider_session"), keys[0], in)
		if e != nil {
			Fail(w, r, http.StatusServiceUnavailable, "subscription.receipt_unavailable", "رسید سفارش موقتاً قابل بررسی نیست.")
			return
		}
		JSON(w, http.StatusOK, out)
	})

	mount("provider", "POST", "/referral", func(w http.ResponseWriter, r *http.Request, p identity.Session) {
		var in struct {
			Code string `json:"code"`
		}
		if !Decode(w, r, &in) {
			return
		}
		out, e := s.ClaimReferral(r.Context(), p.Principal, r.Header.Get("Idempotency-Key"), in.Code)
		command(w, r, out, e)
	})
	for _, realm := range []string{"customer", "provider"} {
		mount(realm, "POST", "/wallet/outgoing/{id}/cancel", func(w http.ResponseWriter, r *http.Request, p identity.Session) {
			out, e := s.CancelOutgoing(r.Context(), p.Realm, p.Principal, r.Header.Get("Idempotency-Key"), r.PathValue("id"))
			command(w, r, out, e)
		})
		mount(realm, "GET", "/wallet", func(w http.ResponseWriter, r *http.Request, p identity.Session) {
			out, e := s.Wallet(r.Context(), p.Realm, p.Principal)
			send(w, r, out, e)
		})
		mount(realm, "POST", "/payments", func(w http.ResponseWriter, r *http.Request, p identity.Session) {
			var in money.PurchaseInput
			if !Decode(w, r, &in) {
				return
			}
			out, e := s.Purchase(r.Context(), p.Realm, p.Principal, r.Header.Get("Idempotency-Key"), in)
			command(w, r, out, e)
		})
		mount(realm, "POST", "/payments/{id}/simulate", func(w http.ResponseWriter, r *http.Request, p identity.Session) {
			if p.Realm == "provider" && s.CommercialProviderPaymentStatusReader != nil {
				moneyFail(w, r, money.ErrMissing)
				return
			}

			simulator, ok := s.Gateway.(money.Simulator)
			if !ok {
				moneyFail(w, r, money.ErrMissing)
				return
			}
			payment, e := s.Payment(r.Context(), p.Realm, p.Principal, r.PathValue("id"))
			if e != nil {
				moneyFail(w, r, e)
				return
			}
			var in struct {
				State string `json:"state"`
			}
			if !Decode(w, r, &in) {
				return
			}
			if payment.State != "ready" || (in.State != "settled" && in.State != "failed") {
				moneyFail(w, r, money.ErrConflict)
				return
			}
			e = simulator.Control(r.Context(), payment.ID, in.State)
			if e == nil {
				e = s.Process(r.Context(), "payment", payment.ID)
			}
			send(w, r, map[string]string{"state": "processing"}, e)
		})
		mount(realm, "GET", "/payments/{id}", func(w http.ResponseWriter, r *http.Request, p identity.Session) {
			if p.Realm == "provider" && s.SubscriptionOnly() && s.CommercialProviderPaymentStatusReader != nil {
				if r.URL.RawQuery != "" {
					moneyFail(w, r, money.ErrInvalid)
					return
				}
				out, e := s.ReadOwnSubscriptionPaymentStatus(r.Context(), p.ID, cookie(r, "provider_session"), r.PathValue("id"))
				send(w, r, out, e)
				return
			}
			out, e := s.Payment(r.Context(), p.Realm, p.Principal, r.PathValue("id"))
			send(w, r, out, e)
		})
	}
	for _, realm := range []string{"customer", "provider"} {
		mount(realm, "POST", "/wallet/refunds", func(w http.ResponseWriter, r *http.Request, p identity.Session) {
			var in struct {
				Amount string `json:"amount_rial"`
			}
			if !Decode(w, r, &in) {
				return
			}
			out, e := s.RefundWallet(r.Context(), p.Realm, p.Principal, r.Header.Get("Idempotency-Key"), in.Amount)
			command(w, r, out, e)
		})
	}
	mount("customer", "GET", "/bookings", func(w http.ResponseWriter, r *http.Request, p identity.Session) {
		out, e := s.Bookings(r.Context(), p.Principal)
		if e == nil {
			a.attestViewOwner(w, r, p)
		}
		send(w, r, map[string]any{"items": out}, e)
	})
	mount("customer", "GET", "/bookings/{id}/money", func(w http.ResponseWriter, r *http.Request, p identity.Session) {
		out, e := s.BookingMoney(r.Context(), p.Principal, r.PathValue("id"))
		send(w, r, out, e)
	})
	mount("customer", "POST", "/bookings/{id}/fund", func(w http.ResponseWriter, r *http.Request, p identity.Session) {
		var in money.FundInput
		if !Decode(w, r, &in) {
			return
		}
		out, e := s.Fund(r.Context(), p.Principal, r.Header.Get("Idempotency-Key"), r.PathValue("id"), in)
		command(w, r, out, e)
	})
	mount("customer", "POST", "/bookings/{id}/cancel", func(w http.ResponseWriter, r *http.Request, p identity.Session) {
		out, e := s.Cancel(r.Context(), p.Principal, r.Header.Get("Idempotency-Key"), r.PathValue("id"))
		command(w, r, out, e)
	})
	mount("provider", "POST", "/wallet/sms", func(w http.ResponseWriter, r *http.Request, p identity.Session) {
		var in struct {
			Quantity int64  `json:"quantity"`
			Source   string `json:"source"`
		}
		if !Decode(w, r, &in) {
			return
		}
		out, e := s.BuySMSFrom(r.Context(), p.Principal, r.Header.Get("Idempotency-Key"), in.Quantity, in.Source)
		command(w, r, out, e)
	})
	mount("provider", "POST", "/kyc", func(w http.ResponseWriter, r *http.Request, p identity.Session) {
		if e := s.Fresh(r.Context(), p.ID); e != nil {
			moneyFail(w, r, e)
			return
		}
		var in money.Identity
		if !Decode(w, r, &in) {
			return
		}
		out, e := s.SubmitKYC(r.Context(), p.Principal, r.Header.Get("Idempotency-Key"), in)
		command(w, r, out, e)
	})
	mount("provider", "POST", "/wallet/withdrawals", func(w http.ResponseWriter, r *http.Request, p identity.Session) {
		if e := s.Fresh(r.Context(), p.ID); e != nil {
			moneyFail(w, r, e)
			return
		}
		var in struct {
			Amount string `json:"amount_rial"`
		}
		if !Decode(w, r, &in) {
			return
		}
		out, e := s.Withdraw(r.Context(), p.Principal, r.Header.Get("Idempotency-Key"), in.Amount)
		command(w, r, out, e)
	})
	mount("provider", "POST", "/appointments/{id}/settlement-request", func(w http.ResponseWriter, r *http.Request, p identity.Session) {
		out, e := s.RequestSettlement(r.Context(), p.Principal, r.Header.Get("Idempotency-Key"), r.PathValue("id"))
		command(w, r, out, e)
	})
	mount("provider", "POST", "/appointments/{id}/cash", func(w http.ResponseWriter, r *http.Request, p identity.Session) {
		var in struct {
			Amount string `json:"amount_rial"`
		}
		if !Decode(w, r, &in) {
			return
		}
		out, e := s.RecordCash(r.Context(), p.Principal, r.Header.Get("Idempotency-Key"), r.PathValue("id"), in.Amount)
		command(w, r, out, e)
	})

	// A return is an unauthenticated hint. Filter archived purposes without
	// reading provider-scoped orders here. The worker verifies order ownership
	// and price before any gateway call; the receipt requires the owner session.
	mux.HandleFunc("GET /v1/payments/return", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("id")
		var realm, returnHost, returnBusiness string
		e := s.DB.QueryRow(r.Context(), `SELECT realm,return_host,COALESCE(return_business_id,'') FROM money_payments p
 WHERE p.id=$1 AND (NOT $2 OR (p.realm='provider' AND p.purpose='subscription'
 AND p.quantity=0 AND p.booking_id IS NULL))`, id, s.SubscriptionOnly()).Scan(&realm, &returnHost, &returnBusiness)
		if e != nil {
			moneyFail(w, r, money.ErrMissing)
			return
		}
		if e = s.SchedulePaymentVerification(r.Context(), id); e != nil {
			moneyFail(w, r, money.ErrUnavailable)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		target := "/payment/?realm=" + url.QueryEscape(realm) + "&id=" + url.QueryEscape(id)
		if a.Sites != nil && realm == "customer" && returnBusiness != "" {
			if handle, ok := a.Sites.Host(returnHost); ok && handle != "" {
				if business, username, _, _, err := a.Shop.ResolveSubdomain(r.Context(), handle); err == nil && business == returnBusiness {
					site := a.Sites.Site(returnHost, business, username, false)
					target = site.RequestOrigin + target
				}
			}
		}
		http.Redirect(w, r, target, http.StatusSeeOther)
	})
	if a.Campaign == nil {
		return
	}
	c := a.Campaign
	authenticated("provider", "GET", "/campaigns", func(w http.ResponseWriter, r *http.Request, p identity.Session) {
		out, e := c.Summary(r.Context(), p.Principal)
		send(w, r, out, e)
	})
	authenticated("provider", "GET", "/campaigns/audience", func(w http.ResponseWriter, r *http.Request, p identity.Session) {
		out, e := c.AudiencePage(r.Context(), p.Principal, r.URL.Query().Get("cursor"), r.URL.Query().Get("search"))
		send(w, r, out, e)
	})
	authenticated("provider", "POST", "/clients/{id}/sms-consent", func(w http.ResponseWriter, r *http.Request, p identity.Session) {
		var in struct {
			Consent bool   `json:"consent"`
			Source  string `json:"source"`
		}
		if !Decode(w, r, &in) {
			return
		}
		out, e := c.Consent(r.Context(), p.Principal, r.Header.Get("Idempotency-Key"), r.PathValue("id"), in.Consent, in.Source)
		command(w, r, out, e)
	})
	for _, path := range []string{"/campaigns", "/campaigns/{id}"} {
		authenticated("provider", "POST", path, func(w http.ResponseWriter, r *http.Request, p identity.Session) {
			var in campaign.Draft
			if !Decode(w, r, &in) {
				return
			}
			out, e := c.Save(r.Context(), p.Principal, r.Header.Get("Idempotency-Key"), r.PathValue("id"), in)
			command(w, r, out, e)
		})
	}
	authenticated("provider", "GET", "/campaigns/{id}/estimate", func(w http.ResponseWriter, r *http.Request, p identity.Session) {
		out, e := c.Estimate(r.Context(), p.Principal, r.PathValue("id"))
		send(w, r, out, e)
	})
	authenticated("provider", "POST", "/campaigns/{id}/send", func(w http.ResponseWriter, r *http.Request, p identity.Session) {
		var in struct {
			Version int64  `json:"version"`
			Token   string `json:"token"`
		}
		if !Decode(w, r, &in) {
			return
		}
		out, e := c.Send(r.Context(), p.Principal, r.Header.Get("Idempotency-Key"), r.PathValue("id"), in.Version, in.Token)
		command(w, r, out, e)
	})

	authenticated("provider", "GET", "/campaigns/{id}/recipients", func(w http.ResponseWriter, r *http.Request, p identity.Session) {
		out, e := c.Recipients(r.Context(), p.Principal, r.PathValue("id"), r.URL.Query().Get("cursor"))
		send(w, r, out, e)
	})
	authenticated("provider", "POST", "/campaigns/{id}/cancel", func(w http.ResponseWriter, r *http.Request, p identity.Session) {
		out, e := c.Cancel(r.Context(), p.Principal, r.Header.Get("Idempotency-Key"), r.PathValue("id"))
		command(w, r, out, e)
	})
	mount("provider", "GET", "/sms/credits", func(w http.ResponseWriter, r *http.Request, p identity.Session) {
		out, e := c.CreditHistory(r.Context(), p.Principal, r.URL.Query().Get("cursor"))
		send(w, r, out, e)
	})
	authenticated("provider", "GET", "/sms/contact", func(w http.ResponseWriter, r *http.Request, p identity.Session) {
		out, e := c.Contact(r.Context(), p.Principal)
		send(w, r, out, e)
	})
	authenticated("provider", "POST", "/sms/contact", func(w http.ResponseWriter, r *http.Request, p identity.Session) {
		var in struct {
			Phone string `json:"phone"`
		}
		if !Decode(w, r, &in) {
			return
		}
		out, e := c.SetContact(r.Context(), p.Principal, r.Header.Get("Idempotency-Key"), in.Phone)
		command(w, r, out, e)
	})
	authenticated("provider", "GET", "/appointments/{id}/sms", func(w http.ResponseWriter, r *http.Request, p identity.Session) {
		out, e := c.AppointmentHistory(r.Context(), p.Principal, r.PathValue("id"))
		send(w, r, out, e)
	})
	mux.HandleFunc("POST /v1/integrations/sms/status", func(w http.ResponseWriter, r *http.Request) {
		if !a.SMSCallbacks {
			Fail(w, r, 503, "sms.disabled", "دریافت وضعیت فعال نیست.")
			return
		}
		var in struct {
			ID json.Number `json:"messageid"`
		}
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		if json.NewDecoder(r.Body).Decode(&in) != nil {
			Fail(w, r, 400, "sms.invalid", "شناسه نامعتبر است.")
			return
		}
		id, e := strconv.ParseInt(string(in.ID), 10, 64)
		if e != nil || id <= 0 {
			Fail(w, r, 400, "sms.invalid", "شناسه نامعتبر است.")
			return
		}
		if e = (&sms.Control{DB: s.DB}).Hint(r.Context(), id); e != nil {
			Fail(w, r, 503, "sms.unavailable", "پیگیری موقتاً در دسترس نیست.")
			return
		}
		JSON(w, 202, map[string]bool{"accepted": true})
	})
	mux.Handle("POST /v1/public/sms/unsubscribe", Origin(a.Origin, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Token string `json:"token"`
		}
		if !Decode(w, r, &in) {
			return
		}
		send(w, r, map[string]bool{"unsubscribed": true}, c.Unsubscribe(r.Context(), in.Token))
	})))
}
