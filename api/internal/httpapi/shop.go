package httpapi

import (
	"context"
	"crypto/hmac"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/offers"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/readcache"
	"vaghty.com/barbers/internal/shop"
)

func (a Auth) RegisterShop(mux routeRegistrar) {
	if a.Shop == nil {
		return
	}
	a.mountFavorites(mux)
	s := a.Shop
	aReadCache := a.ReadCache
	mount := func(method, path string, fn func(http.ResponseWriter, *http.Request, identity.Session)) {
		mux.Handle(method+" /v1/provider/"+path, Origin(a.Origin, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			session, e := a.Service.Authenticate(r.Context(), "provider", cookie(r, "provider_session"))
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
	send := func(w http.ResponseWriter, r *http.Request, out any, e error) {
		if e != nil {
			shopFail(w, r, e)
			return
		}
		JSON(w, 200, out)
	}
	command := func(w http.ResponseWriter, r *http.Request, result postgres.Result, e error) {
		if e != nil {
			shopFail(w, r, e)
			return
		}
		JSON(w, result.Status, json.RawMessage(result.Body))
	}
	workspaceCommand := func(w http.ResponseWriter, r *http.Request, result postgres.Result, e error) {
		if e != nil || a.Sites == nil {
			command(w, r, result, e)
			return
		}
		var out shop.Workspace
		if err := json.Unmarshal(result.Body, &out); err != nil {
			command(w, r, result, nil)
			return
		}
		a.exposeWorkspaceURL(r, &out)
		JSON(w, result.Status, out)
	}
	a.mountSubdomains(mount)
	mount("POST", "enrollment", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		w.Header().Set("Cache-Control", "no-store")
		var in shop.Enrollment
		if !Decode(w, r, &in) {
			return
		}
		if a.Money == nil || !a.Money.SubscriptionOnly() || (!in.ConfirmExisting && !a.Money.ProSalesConfigured()) {
			Fail(w, r, 503, "provider.enrollment_closed", "فروش اشتراک فعلاً فعال نیست.")
			return
		}
		out, e := s.Enroll(r.Context(), session.Principal, r.Header.Get("Idempotency-Key"), in)
		if errors.Is(e, shop.ErrEnrollmentClosed) {
			Fail(w, r, 503, "provider.enrollment_closed", "فروش اشتراک فعلاً فعال نیست.")
			return
		}
		command(w, r, out, e)
	})
	mount("PATCH", "workspace/username", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		version, ok := Version(w, r)
		if !ok {
			return
		}
		var in struct {
			Username string `json:"username"`
		}
		if !Decode(w, r, &in) {
			return
		}
		out, e := s.RenameUsername(r.Context(), session.Principal, r.Header.Get("Idempotency-Key"), version, in.Username)
		workspaceCommand(w, r, out, e)
	})
	mount("GET", "workspace", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		out, e := s.GetAuthenticatedWorkspace(r.Context(), session)
		if e == nil {
			a.exposeWorkspaceURL(r, &out)
		}
		send(w, r, out, e)
	})
	mount("POST", "workspace", func(w http.ResponseWriter, r *http.Request, a identity.Session) {
		v, ok := Version(w, r)
		if !ok {
			return
		}
		var in shop.Save
		if !Decode(w, r, &in) {
			return
		}
		out, e := s.Save(r.Context(), a.Principal, r.Header.Get("Idempotency-Key"), v, in)
		workspaceCommand(w, r, out, e)
	})
	mount("GET", "clients", func(w http.ResponseWriter, r *http.Request, a identity.Session) {
		q := r.URL.Query()
		for _, key := range []string{"q", "archived", "cursor", "client_id"} {
			if len(q[key]) > 1 {
				shopFail(w, r, shop.ErrInvalid)
				return
			}
		}
		out, e := s.SearchClients(r.Context(), a.Principal, shop.ClientSearch{Query: q.Get("q"), Archived: q.Get("archived"), Cursor: q.Get("cursor"), ID: q.Get("client_id")})
		send(w, r, out, e)
	})
	mount("POST", "clients", func(w http.ResponseWriter, r *http.Request, a identity.Session) {
		var in shop.Client
		if !Decode(w, r, &in) {
			return
		}
		if in.ID != "" {
			v, ok := Version(w, r)
			if !ok {
				return
			}
			in.Version = v
		}
		out, e := s.SaveClient(r.Context(), a.Principal, r.Header.Get("Idempotency-Key"), in)
		command(w, r, out, e)
	})
	mount("DELETE", "clients/{id}", func(w http.ResponseWriter, r *http.Request, a identity.Session) {
		v, ok := Version(w, r)
		if !ok {
			return
		}
		out, e := s.ArchiveClient(r.Context(), a.Principal, r.Header.Get("Idempotency-Key"), r.PathValue("id"), v)
		command(w, r, out, e)
	})
	mount("GET", "home", func(w http.ResponseWriter, r *http.Request, a identity.Session) {
		date := r.URL.Query().Get("date")
		revision, e := s.NotificationRevision(r.Context(), a.Principal)
		if e != nil {
			shopFail(w, r, e)
			return
		}
		body, e := aHomeCache(r.Context(), a.Principal, date, revision, s, aReadCache)
		send(w, r, json.RawMessage(body), e)
	})
	mount("GET", "calendar/range", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		out, e := s.Schedule(r.Context(), session.Principal, "", r.URL.Query().Get("from"), r.URL.Query().Get("to"))
		send(w, r, out, e)
	})
	mux.HandleFunc("GET /v1/public/businesses/{username}/calendar", func(w http.ResponseWriter, r *http.Request) {
		out, e := s.Schedule(r.Context(), 0, r.PathValue("username"), r.URL.Query().Get("from"), r.URL.Query().Get("to"))
		send(w, r, out, e)
	})
	mount("GET", "calendar", func(w http.ResponseWriter, r *http.Request, a identity.Session) {
		out, e := s.Calendar(r.Context(), a.Principal, r.URL.Query().Get("date"))
		send(w, r, out, e)
	})
	mount("GET", "appointments", func(w http.ResponseWriter, r *http.Request, session identity.Session) {
		q := r.URL.Query()
		for _, key := range []string{"q", "status", "from", "to", "cursor"} {
			if len(q[key]) > 1 {
				Fail(w, r, 400, "shop.invalid", "برای هر فیلتر فقط یک مقدار وارد کن.")
				return
			}
		}
		out, e := s.AppointmentHistory(r.Context(), session.Principal, shop.AppointmentHistoryFilter{
			Query: q.Get("q"), Status: q.Get("status"), From: q.Get("from"), To: q.Get("to"), Cursor: q.Get("cursor"),
		})
		if errors.Is(e, shop.ErrInvalid) {
			Fail(w, r, 400, "shop.invalid", "فیلترهای نوبت را بررسی کن و دوباره تلاش کن.")
			return
		}
		send(w, r, out, e)
	})
	mount("POST", "appointments", func(w http.ResponseWriter, r *http.Request, a identity.Session) {
		var in shop.Book
		if !Decode(w, r, &in) {
			return
		}
		out, e := s.Book(r.Context(), a.Principal, r.Header.Get("Idempotency-Key"), in)
		command(w, r, out, e)
	})
	mount("POST", "appointments/{id}/cancel", func(w http.ResponseWriter, r *http.Request, a identity.Session) {
		v, ok := Version(w, r)
		if !ok {
			return
		}
		out, e := s.Cancel(r.Context(), a.Principal, r.Header.Get("Idempotency-Key"), r.PathValue("id"), v)
		command(w, r, out, e)
	})
	mount("PATCH", "appointments/{id}/time", func(w http.ResponseWriter, r *http.Request, a identity.Session) {
		v, ok := Version(w, r)
		if !ok {
			return
		}
		var in shop.Move
		if !Decode(w, r, &in) {
			return
		}
		out, e := s.Move(r.Context(), a.Principal, r.Header.Get("Idempotency-Key"), r.PathValue("id"), v, in)
		command(w, r, out, e)
	})
	mount("PATCH", "appointments/{id}", func(w http.ResponseWriter, r *http.Request, a identity.Session) {
		v, ok := Version(w, r)
		if !ok {
			return
		}
		var in shop.Progress
		if !Decode(w, r, &in) {
			return
		}
		out, e := s.Progress(r.Context(), a.Principal, r.Header.Get("Idempotency-Key"), r.PathValue("id"), v, in)
		command(w, r, out, e)
	})
	mount("GET", "stats", func(w http.ResponseWriter, r *http.Request, a identity.Session) {
		out, e := s.Stats(r.Context(), a.Principal, r.URL.Query().Get("date"))
		send(w, r, out, e)
	})
	mux.Handle("POST /v1/public/business/{id}/view", Origin(a.Origin, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Compatibility for older clients: optional measurement stays disabled
		// until V1-27/29 provides trusted consent. Never mint a visitor identifier.
		if cookie(r, "barbers_visitor") != "" {
			http.SetCookie(w, &http.Cookie{Name: "barbers_visitor", Value: "", Path: "/v1/public/", MaxAge: -1, HttpOnly: true, Secure: a.Secure, SameSite: http.SameSiteLaxMode})
		}
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(204)
	})))
	mux.HandleFunc("GET /v1/public/business", func(w http.ResponseWriter, r *http.Request) {
		out, e := s.Public(r.Context(), r.URL.Query().Get("id"))
		if e == nil {
			a.exposeWorkspaceURL(r, &out)
		}
		send(w, r, out, e)
	})
	mux.HandleFunc("GET /v1/public/businesses", func(w http.ResponseWriter, r *http.Request) {
		out, e := s.Discover(r.Context(), r.URL.Query().Get("neighborhood"), r.URL.Query().Get("cursor"))
		send(w, r, out, e)
	})
}
func shopFail(w http.ResponseWriter, r *http.Request, e error) {
	status, code, message := 500, "shop.unavailable", "ارتباط برقرار نشد. وضعیت را دوباره بررسی کنید."
	switch {
	case offers.IsChanged(e):
		status, code, message = 409, "offers.quote_changed", "شرایط پیشنهاد تغییر کرده یا اعتبارش تمام شده. قیمت تازه را بررسی کن."
	case errors.Is(e, offers.ErrInvalid):
		status, code, message = 400, "offers.invalid", "درصد، مبلغ، مخاطب‌ها و بازهٔ زمانی پیشنهاد را بررسی کن."
	case errors.Is(e, offers.ErrMissing):
		status, code, message = 404, "offers.not_found", "این پیشنهاد در دسترس نیست."
	case errors.Is(e, offers.ErrStale):
		status, code, message = 412, "offers.version_conflict", "پیشنهاد تغییر کرده. نسخهٔ تازه را بررسی کن."
	case errors.Is(e, offers.ErrUnavailable):
		status, code, message = 409, "offers.unavailable", "استفاده از این پیشنهاد در حال حاضر ممکن نیست."
	case errors.Is(e, shop.ErrUsernameInvalid):
		status, code, message = 400, "shop.username_invalid", "نام کاربری باید ۳ تا ۳۰ حرف انگلیسی، عدد یا خط تیره باشد؛ با حرف شروع شود و با حرف یا عدد پایان بگیرد."
	case errors.Is(e, shop.ErrUsernameTaken):
		status, code, message = 409, "shop.username_taken", "این نام کاربری قبلاً انتخاب شده است."
	case errors.Is(e, shop.ErrUsernameCooldown):
		status, code, message = 429, "shop.username_cooldown", "نام کاربری را روزی یک بار می‌توانی تغییر بدهی."
	case errors.Is(e, shop.ErrApprovalRequired):
		status, code, message = 409, "booking.approval_required", "این خدمت به تأیید کسب‌وکار نیاز دارد. به جای رزرو فوری، درخواست نوبت بفرست."
	case errors.Is(e, shop.ErrApprovalPromotion):
		status, code, message = 409, "booking.approval_promotion", "مبلغ و بیعانه پس از پیشنهاد کسب‌وکار مشخص می‌شوند. تخفیف رزرو فوری برای این درخواست اعمال نمی‌شود."
	case errors.Is(e, shop.ErrRequestClosed):
		status, code, message = 409, "booking_request.closed", "این درخواست دیگر قابل تغییر نیست. وضعیت تازه را ببین."
	case errors.Is(e, shop.ErrRequestLimit):
		status, code, message = 429, "booking_request.limit", "تعداد درخواست‌ها یا پیشنهادها به سقف رسیده است. بعداً دوباره تلاش کن."
	case errors.Is(e, shop.ErrQuote):
		status, code, message = 409, "booking.quote_changed", "قیمت یا مدت خدمات تغییر کرده یا اعتبار جزئیات تمام شده. جزئیات تازه را بررسی کن."
	case errors.Is(e, shop.ErrExpired):
		status, code, message = 409, "booking.hold_expired", "مهلت نگهداری زمان تمام شده. زمان آزاد را دوباره انتخاب کن."
	case errors.Is(e, shop.ErrPayment):
		status, code, message = 503, "booking.payment_unavailable", "پرداخت در این محیط فعال نیست."
	case errors.Is(e, shop.ErrCustomerName):
		status, code, message = 400, "booking.customer_name_required", "نامت را برای ثبت نوبت وارد کن."
	case errors.Is(e, shop.ErrBookingUnavailable):
		status, code, message = 409, "booking.unavailable", "ثبت این نوبت ممکن نیست. زمان دیگری انتخاب کن یا با آرایشگاه هماهنگ کن."
	case errors.Is(e, shop.ErrInvalid):
		status, code, message = 400, "shop.invalid", "اطلاعات را بررسی کنید. قیمت به ریال، مدت مضرب ۵ دقیقه و بازه‌های کاری بدون تداخل باشند."
	case errors.Is(e, shop.ErrMissing):
		status, code, message = 404, "shop.not_found", "این مورد در دسترس نیست."
	case errors.Is(e, shop.ErrStale):
		status, code, message = 412, "shop.version_conflict", "اطلاعات در صفحهٔ دیگری تغییر کرده است. نسخهٔ تازه را ببینید و تغییرات خود را مقایسه کنید."
	case errors.Is(e, shop.ErrIncomplete):
		status, code, message = 409, "shop.incomplete", "نام، آدرس، محله، یک خدمت و ساعت کاری متناسب با مدت آن را کامل کنید."
	case errors.Is(e, shop.ErrConflict):
		status, code, message = 409, "shop.schedule_conflict", "این تغییر با ساعات کار یا نوبت موجود تداخل دارد. ابتدا تقویم را بررسی کنید."
	case errors.Is(e, shop.ErrContact):
		status, code, message = 409, "shop.contact_exists", "این شماره در فهرست مشتری‌ها ثبت شده است. همان مشتری را انتخاب کنید."
	case errors.Is(e, postgres.ErrInFlight):
		status, code, message = 409, "command.in_flight", "درخواست در حال انجام است. وضعیت را دوباره بررسی کنید."
	case errors.Is(e, postgres.ErrKeyReused), errors.Is(e, postgres.ErrInvalidKey):
		status, code, message = 400, "command.invalid_key", "شناسهٔ درخواست معتبر نیست."
	}
	Fail(w, r, status, code, message)
}

func aHomeCache(ctx context.Context, actor int64, date, revision string, s *shop.Store, cache *readcache.Cache) ([]byte, error) {
	return cache.Load(ctx, "home:"+strconv.FormatInt(actor, 10)+":"+date+":"+revision, 2*time.Second, func(ctx context.Context) ([]byte, error) {
		out, e := s.Home(ctx, actor, date)
		if e != nil {
			return nil, e
		}
		return json.Marshal(out)
	})
}
