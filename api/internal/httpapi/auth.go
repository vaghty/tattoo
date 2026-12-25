package httpapi

import (
	"crypto/hmac"
	"errors"
	"net"
	"net/http"
	"strconv"
	"time"

	"vaghty.com/barbers/internal/campaign"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/media"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/notify"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/publicsite"
	"vaghty.com/barbers/internal/push"
	"vaghty.com/barbers/internal/readcache"
	"vaghty.com/barbers/internal/shop"
)

type Auth struct {
	Admin        *Admin
	SMSCallbacks bool
	Notices      *notify.Store
	Push         *push.Store
	Money        *money.Store
	Campaign     *campaign.Store
	ReadCache    *readcache.Cache
	Service      *identity.Service
	Shop         *shop.Store
	Media        *media.Store
	Origin       string
	Secure       bool
	TrustedProxy *net.IPNet
	Sites        *publicsite.Config
}

// routeRegistrar keeps registration independent from request dispatch.
// Tests can inventory the actual patterns without inspecting ServeMux internals.
type routeRegistrar interface {
	Handle(string, http.Handler)
	HandleFunc(string, func(http.ResponseWriter, *http.Request))
}

func (a Auth) Register(mux routeRegistrar) {
	if a.Admin != nil {
		a.Admin.Register(mux)
	}
	a.RegisterMoney(mux)
	a.RegisterShop(mux)
	RegisterPlans(mux, a.Money)
	a.RegisterSubscription(mux)
	a.RegisterPlanInterest(mux)
	a.RegisterClientReports(mux)
	a.RegisterBooking(mux)
	a.RegisterBookingRequests(mux)
	a.RegisterReviews(mux)
	a.RegisterReviewComments(mux)
	a.RegisterReviewThreads(mux)
	a.RegisterOffers(mux)
	a.RegisterNotifications(mux)
	a.RegisterSessions(mux)
	a.RegisterNotificationPreferences(mux)
	a.RegisterMedia(mux)
	for _, realm := range []string{"customer", "provider"} {
		prefix := "/v1/" + realm
		mount := func(method, path string, h http.HandlerFunc) { mux.Handle(method+" "+prefix+path, Origin(a.Origin, h)) }
		mount("POST", "/auth/otp/request", func(w http.ResponseWriter, r *http.Request) {
			var input struct {
				Phone string `json:"phone"`
			}
			if !Decode(w, r, &input) {
				return
			}
			out, err := a.Service.RequestForOrigin(r.Context(), realm, input.Phone, a.ip(r), effectiveOrigin(r, a.Origin))
			if err != nil {
				a.fail(w, r, err)
				return
			}
			JSON(w, 201, out)
		})
		mount("POST", "/auth/otp/verify", func(w http.ResponseWriter, r *http.Request) {
			var input struct {
				ChallengeID string `json:"challenge_id"`
				Code        string `json:"code"`
			}
			if !Decode(w, r, &input) {
				return
			}
			session, err := a.Service.Verify(r.Context(), realm, input.ChallengeID, input.Code)
			if err != nil {
				a.fail(w, r, err)
				return
			}
			p, err := a.Service.Profile(r.Context(), session)
			if err != nil {
				a.fail(w, r, err)
				return
			}
			a.cookies(w, session)
			JSON(w, 200, p)
		})
		mount("POST", "/auth/refresh", func(w http.ResponseWriter, r *http.Request) {
			session, err := a.Service.Refresh(r.Context(), realm, cookie(r, realm+"_refresh"), r.Header.Get("X-CSRF-Token"))
			if err != nil {
				a.fail(w, r, err)
				return
			}
			p, err := a.Service.Profile(r.Context(), session)
			if err != nil {
				a.fail(w, r, err)
				return
			}
			a.cookies(w, session)
			JSON(w, 200, p)
		})
		mount("POST", "/auth/logout", func(w http.ResponseWriter, r *http.Request) {
			if err := a.Service.Logout(r.Context(), realm, cookie(r, realm+"_refresh"), r.Header.Get("X-CSRF-Token")); err != nil {
				a.fail(w, r, err)
				return
			}
			a.clear(w, realm)
			w.Header().Set("Cache-Control", "no-store")
			w.WriteHeader(204)
		})
		mount("GET", "/profile", func(w http.ResponseWriter, r *http.Request) {
			session, err := a.Service.Authenticate(r.Context(), realm, cookie(r, realm+"_session"))
			if err != nil {
				a.fail(w, r, err)
				return
			}
			p, err := a.Service.Profile(r.Context(), session)
			if err != nil {
				a.fail(w, r, err)
				return
			}
			w.Header().Set("ETag", strconv.Quote(strconv.FormatInt(p.Version, 10)))
			JSON(w, 200, p)
		})
		mount("PATCH", "/profile", func(w http.ResponseWriter, r *http.Request) {
			session, err := a.Service.Authenticate(r.Context(), realm, cookie(r, realm+"_session"))
			if err != nil {
				a.fail(w, r, err)
				return
			}
			if !hmac.Equal([]byte(session.CSRF), []byte(r.Header.Get("X-CSRF-Token"))) {
				a.fail(w, r, identity.ErrCSRF)
				return
			}
			version, ok := Version(w, r)
			if !ok {
				return
			}
			var input struct {
				Name *string `json:"name"`
			}
			if !Decode(w, r, &input) {
				return
			}
			if input.Name == nil {
				a.fail(w, r, identity.ErrName)
				return
			}
			if err = a.Service.Update(r.Context(), session, *input.Name, version); err != nil {
				a.fail(w, r, err)
				return
			}
			p, err := a.Service.Profile(r.Context(), session)
			if err != nil {
				a.fail(w, r, err)
				return
			}
			w.Header().Set("ETag", strconv.Quote(strconv.FormatInt(p.Version, 10)))
			JSON(w, 200, p)
		})
	}
}
func cookie(r *http.Request, name string) string {
	c, err := r.Cookie(name)
	if err != nil {
		return ""
	}
	return c.Value
}
func (a Auth) cookies(w http.ResponseWriter, s identity.Session) {
	remaining := int(time.Until(s.ExpiresAt).Seconds())
	if remaining < 1 {
		remaining = 1
	}
	for _, c := range []*http.Cookie{
		{Name: s.Realm + "_session", Value: s.Access, Path: "/v1/" + s.Realm + "/", HttpOnly: true, MaxAge: 900},
		{Name: s.Realm + "_refresh", Value: s.Refresh, Path: "/v1/" + s.Realm + "/auth/", HttpOnly: true, MaxAge: remaining},
		{Name: s.Realm + "_csrf", Value: s.CSRF, Path: "/", MaxAge: remaining},
	} {
		c.Secure = a.Secure
		c.SameSite = http.SameSiteLaxMode
		http.SetCookie(w, c)
	}
}
func (a Auth) clear(w http.ResponseWriter, realm string) {
	for _, c := range []*http.Cookie{{Name: realm + "_session", Path: "/v1/" + realm + "/", HttpOnly: true}, {Name: realm + "_refresh", Path: "/v1/" + realm + "/auth/", HttpOnly: true}, {Name: realm + "_csrf", Path: "/"}} {
		c.MaxAge = -1
		c.Secure = a.Secure
		c.SameSite = http.SameSiteLaxMode
		http.SetCookie(w, c)
	}
}
func (a Auth) ip(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return "unknown"
	}
	ip := net.ParseIP(host)
	if a.TrustedProxy != nil && a.TrustedProxy.Contains(ip) {
		if forwarded := net.ParseIP(r.Header.Get("X-Forwarded-For")); forwarded != nil {
			return forwarded.String()
		}
	}
	return host
}
func (a Auth) fail(w http.ResponseWriter, r *http.Request, err error) {
	status, code, msg := 500, "internal.unavailable", "درخواست انجام نشد. دوباره تلاش کنید."
	switch {
	case errors.Is(err, identity.ErrPhone):
		status, code, msg = 400, err.Error(), "شمارهٔ موبایل معتبر ایران را وارد کنید."
	case errors.Is(err, identity.ErrCode):
		status, code, msg = 400, err.Error(), "کد نادرست است یا اعتبار آن تمام شده. کد تازه بگیرید."
	case errors.Is(err, identity.ErrRate):
		status, code, msg = 429, err.Error(), "درخواست‌های زیادی فرستاده‌اید. کمی صبر کنید و دوباره تلاش کنید."
		w.Header().Set("Retry-After", "60")
	case errors.Is(err, identity.ErrSMS):
		status, code, msg = 503, err.Error(), "ارسال پیامک تأیید نشد. یک دقیقه صبر کنید و دوباره کد بگیرید."
	case errors.Is(err, identity.ErrSession):
		status, code, msg = 401, err.Error(), "برای ادامه دوباره وارد شوید."
	case errors.Is(err, identity.ErrCSRF):
		status, code, msg = 403, err.Error(), "صفحه را تازه کنید و دوباره تلاش کنید."
	case errors.Is(err, identity.ErrStale):
		status, code, msg = 412, err.Error(), "اطلاعات حساب تغییر کرده است. نسخهٔ تازه را بررسی کنید."
	case errors.Is(err, identity.ErrName):
		status, code, msg = 400, err.Error(), "نام باید حداکثر ۱۰۰ نویسه و بدون نویسهٔ کنترلی باشد."
	case errors.Is(err, postgres.ErrInvalidKey), errors.Is(err, postgres.ErrKeyReused):
		status, code, msg = 400, "command.invalid_key", "شناسهٔ درخواست معتبر نیست."
	case errors.Is(err, postgres.ErrInFlight):
		status, code, msg = 409, "command.in_flight", "درخواست در حال انجام است. وضعیت را دوباره بررسی کنید."
	case errors.Is(err, identity.ErrSessionMissing):
		status, code, msg = 404, err.Error(), "این نشست در دسترس نیست."
	case errors.Is(err, identity.ErrSessionInput):
		status, code, msg = 400, err.Error(), "شناسه یا اطلاعات نشست معتبر نیست."
	case errors.Is(err, identity.ErrSessionName):
		status, code, msg = 400, err.Error(), "نام دستگاه باید بین ۱ تا ۶۴ نویسهٔ معتبر باشد."
	case errors.Is(err, identity.ErrSessionVersion):
		status, code, msg = 412, err.Error(), "نشست تغییر کرده است. وضعیت تازه را بررسی کنید."
	case errors.Is(err, identity.ErrReauthenticate):
		status, code, msg = 409, err.Error(), "برای خروج از نشست‌های دیگر، ابتدا دوباره وارد حساب شوید."
	case errors.Is(err, identity.ErrCurrentSession):
		status, code, msg = 409, err.Error(), "برای خروج از این دستگاه، از گزینهٔ خروج استفاده کنید."
	case errors.Is(err, identity.ErrBindingConflict):
		status, code, msg = 409, err.Error(), "این دستگاه در نشست دیگری ثبت شده است. ابتدا اعلان آن نشست را غیرفعال کنید."
	case errors.Is(err, identity.ErrRotation):
		status, code, msg = 409, err.Error(), "ورود در برگهٔ دیگری تازه شده است. صفحه را دوباره باز کنید."
		w.Header().Set("Retry-After", "2")
	}
	Fail(w, r, status, code, msg)
}
