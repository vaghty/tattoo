package httpapi

import (
	"bytes"
	"context"
	"crypto/hmac"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	staff "vaghty.com/barbers/internal/admin"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/shop"
)

type Admin struct {
	Service                   *staff.Service
	Origin                    string
	Secure                    bool
	Networks                  []*net.IPNet
	TrustedProxy              *net.IPNet
	ProfileCorrectionsEnabled bool
	MonitoringEnabled         bool
	RuntimeStatus             func(context.Context) any
	PublicSubdomainLabel      func(context.Context, string) (string, error)
}
type adminPrincipalKey struct{}
type adminActorKey struct{}

func adminPrincipal(r *http.Request) staff.Principal {
	p, _ := r.Context().Value(adminPrincipalKey{}).(staff.Principal)
	return p
}
func (a *Admin) tokenName() string {
	if a.Secure {
		return "__Secure-vaghty_admin"
	}
	return "vaghty_admin"
}
func (a *Admin) deviceName() string {
	if a.Secure {
		return "__Secure-vaghty_admin_device"
	}
	return "vaghty_admin_device"
}
func (a *Admin) setCookie(w http.ResponseWriter, name, value string, age int) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: value, Path: "/v1/admin/", HttpOnly: true, Secure: a.Secure, SameSite: http.SameSiteStrictMode, MaxAge: age})
}
func (a *Admin) ip(r *http.Request) string {
	host, _, e := net.SplitHostPort(r.RemoteAddr)
	if e != nil {
		return ""
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return ""
	}
	if a.TrustedProxy != nil && a.TrustedProxy.Contains(ip) {
		parts := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
		ip = net.ParseIP(strings.TrimSpace(parts[len(parts)-1]))
		if ip == nil {
			return ""
		}
	}
	return ip.String()
}
func (a *Admin) networkAllowed(r *http.Request) bool {
	ip := net.ParseIP(a.ip(r))
	for _, cidr := range a.Networks {
		if cidr.Contains(ip) {
			return true
		}
	}
	return false
}

func (a *Admin) hostAllowed(r *http.Request, expected string) bool {
	if r.Host == expected {
		return true
	}
	peer, _, err := net.SplitHostPort(r.RemoteAddr)
	// A configured proxy may rewrite Host (Next's development proxy does).
	// Only that trusted peer may assert the exact original public authority.
	return err == nil && a.TrustedProxy != nil && a.TrustedProxy.Contains(net.ParseIP(peer)) && r.Header.Get("X-Forwarded-Host") == expected
}

type adminBuffer struct {
	header http.Header
	body   bytes.Buffer
	status int
}

func (b *adminBuffer) Header() http.Header { return b.header }
func (b *adminBuffer) WriteHeader(n int) {
	if b.status == 0 {
		b.status = n
	}
}
func (b *adminBuffer) Write(v []byte) (int, error) {
	if b.status == 0 {
		b.status = 200
	}
	return b.body.Write(v)
}

// Audit is a fail-closed response boundary, including reads and denials. No
// response body or session cookie is released if the outcome cannot be saved.
func (a *Admin) boundary(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
		defer cancel()
		actor := "anonymous"
		r = r.WithContext(context.WithValue(ctx, adminActorKey{}, &actor))
		b := &adminBuffer{header: make(http.Header)}
		u, _ := url.Parse(a.Origin)
		switch {
		case !a.networkAllowed(r):
			Fail(b, r, 403, "admin.network_denied", "دسترسی از این شبکه مجاز نیست.")
		case !a.hostAllowed(r, u.Host) || r.Header.Get("Sec-Fetch-Site") == "cross-site":
			Fail(b, r, 403, "admin.origin_denied", "نشانی درخواست مجاز نیست.")
		case r.Method != "GET" && r.Method != "HEAD" && r.Header.Get("Origin") != a.Origin:
			Fail(b, r, 403, "admin.origin_denied", "نشانی درخواست مجاز نیست.")
		default:
			next.ServeHTTP(b, r)
		}
		status := b.status
		if status == 0 {
			status = 200
		}
		// Registered patterns contain no query text or unknown request identifiers.
		route := requestRoute(r)
		if route == "unmatched" {
			route = "/v1/admin/"
		}
		auditCtx, auditCancel := context.WithTimeout(context.WithoutCancel(r.Context()), 2*time.Second)
		defer auditCancel()
		if e := a.Service.Audit(auditCtx, actor, "http."+requestMethod(r.Method), route, fmt.Sprintf("outcome:%d", status), RequestID(r.Context())); e != nil {
			Fail(w, r, 503, "admin.audit_unavailable", "ثبت سابقه ممکن نیست؛ دسترسی متوقف شد.")
			return
		}
		for k, values := range b.header {
			w.Header()[k] = values
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		w.WriteHeader(status)
		_, _ = w.Write(b.body.Bytes())
	})
}
func (a *Admin) protected(permission string, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		device := cookie(r, a.deviceName())
		if len(device) != 64 {
			a.fail(w, r, staff.ErrSession)
			return
		}
		p, e := a.Service.Authenticate(r.Context(), cookie(r, a.tokenName()), a.Service.Device(device, r.UserAgent()))
		if e != nil {
			a.fail(w, r, e)
			return
		}
		*r.Context().Value(adminActorKey{}).(*string) = p.ID
		if permission != "" && !staff.Allowed(p.Role, permission) {
			a.fail(w, r, staff.ErrDenied)
			return
		}
		if r.Method != "GET" && r.Method != "HEAD" && !hmac.Equal([]byte(p.CSRF), []byte(r.Header.Get("X-CSRF-Token"))) {
			Fail(w, r, 403, "admin.csrf", "صفحه را تازه کنید.")
			return
		}
		h(w, r.WithContext(context.WithValue(r.Context(), adminPrincipalKey{}, p)))
	}
}
func (a *Admin) Register(mux routeRegistrar) {
	mux.Handle("/v1/admin/", a.boundary(a.routes()))
}

func (a *Admin) routes() *http.ServeMux {
	sub := http.NewServeMux()
	a.registerRoutes(sub)
	return sub
}

func (a *Admin) registerRoutes(sub routeRegistrar) {
	mount := func(method, path, permission string, h http.HandlerFunc) {
		sub.HandleFunc(method+" /v1/admin"+path, a.protected(permission, h))
	}
	a.registerOfferControls(mount)
	a.registerReviews(mount)
	a.registerManagement(mount)
	mount("GET", "/monitoring/overview", "observability.read", func(w http.ResponseWriter, r *http.Request) {
		out, err := a.Service.Monitoring(r.Context(), adminPrincipal(r), RequestID(r.Context()), a.MonitoringEnabled)
		if err != nil {
			a.fail(w, r, err)
			return
		}
		JSON(w, 200, out)
	})
	mount("GET", "/system", "system.read", func(w http.ResponseWriter, r *http.Request) {
		evidence, e := a.Service.IntegrationEvidence(r.Context(), adminPrincipal(r), RequestID(r.Context()))
		if e != nil {
			a.fail(w, r, e)
			return
		}
		var runtime any = map[string]string{"status": "unavailable"}
		if a.RuntimeStatus != nil {
			runtime = a.RuntimeStatus(r.Context())
		}
		JSON(w, 200, map[string]any{"runtime": runtime, "evidence": evidence, "external_health": "unverified"})
	})
	sub.HandleFunc("POST /v1/admin/auth/password/verify", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		if !Decode(w, r, &in) {
			return
		}
		device := cookie(r, a.deviceName())
		if len(device) != 64 {
			device = staff.Token()
		}
		a.setCookie(w, a.deviceName(), device, 3600)
		out, e := a.Service.PasswordChallenge(r.Context(), in.Username, in.Password, a.ip(r), a.Service.Device(device, r.UserAgent()))
		if e != nil {
			a.fail(w, r, e)
			return
		}
		secret, e := a.Service.Enrollment(r.Context(), out.ID, a.ip(r), a.Service.Device(device, r.UserAgent()))
		if e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, 201, map[string]any{"challenge_id": out.ID, "expires_at": out.ExpiresAt, "resend_at": out.ResendAt, "enrollment_secret": secret})
	})
	sub.HandleFunc("POST /v1/admin/auth/otp/request", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Phone string `json:"phone"`
		}
		if !Decode(w, r, &in) {
			return
		}
		device := cookie(r, a.deviceName())
		if len(device) != 64 {
			device = staff.Token()
		}
		a.setCookie(w, a.deviceName(), device, 3600)
		out, e := a.Service.RequestOTP(r.Context(), in.Phone, a.ip(r), a.Service.Device(device, r.UserAgent()))
		if e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, 201, out)
	})
	sub.HandleFunc("POST /v1/admin/auth/otp/verify", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID   string `json:"challenge_id"`
			Code string `json:"code"`
		}
		if !Decode(w, r, &in) {
			return
		}
		device := cookie(r, a.deviceName())
		if len(device) != 64 {
			a.fail(w, r, staff.ErrCode)
			return
		}
		if e := a.Service.VerifyOTP(r.Context(), in.ID, in.Code, a.ip(r), a.Service.Device(device, r.UserAgent())); e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, 200, map[string]string{"next": "totp"})
	})
	sub.HandleFunc("POST /v1/admin/auth/totp/verify", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID      string `json:"challenge_id"`
			Code    string `json:"code"`
			Purpose string `json:"purpose"`
		}
		if !Decode(w, r, &in) {
			return
		}
		device := cookie(r, a.deviceName())
		if len(device) != 64 {
			a.fail(w, r, staff.ErrCode)
			return
		}
		token, e := a.Service.VerifyMFA(r.Context(), in.ID, in.Code, a.ip(r), a.Service.Device(device, r.UserAgent()), in.Purpose)
		if e != nil {
			a.fail(w, r, e)
			return
		}
		p, e := a.Service.Authenticate(r.Context(), token, a.Service.Device(device, r.UserAgent()))
		if e != nil {
			a.fail(w, r, e)
			return
		}
		*r.Context().Value(adminActorKey{}).(*string) = p.ID
		a.setCookie(w, a.tokenName(), token, int(a.Service.Settings.Lifetime.Seconds()))
		JSON(w, 200, p)
	})
	mount("GET", "/session", "", func(w http.ResponseWriter, r *http.Request) {
		p := adminPrincipal(r)
		JSON(w, 200, struct {
			staff.Principal
			ProfileEnabled bool `json:"profile_corrections_enabled,omitempty"`
		}{p, a.ProfileCorrectionsEnabled && staff.Allowed(p.Role, "businesses.profile.write")})
	})
	mount("POST", "/auth/activity", "", func(w http.ResponseWriter, r *http.Request) {
		if e := a.Service.Activity(r.Context(), adminPrincipal(r)); e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, 200, map[string]bool{"active": true})
	})
	mount("POST", "/auth/logout", "", func(w http.ResponseWriter, r *http.Request) {
		if e := a.Service.Logout(r.Context(), adminPrincipal(r)); e != nil {
			a.fail(w, r, e)
			return
		}
		a.setCookie(w, a.tokenName(), "", -1)
		a.setCookie(w, a.deviceName(), "", -1)
		JSON(w, 200, map[string]bool{"logged_out": true})
	})
	mount("POST", "/auth/step-up", "", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Code string `json:"code"`
		}
		if !Decode(w, r, &in) {
			return
		}
		if e := a.Service.StepUp(r.Context(), adminPrincipal(r), in.Code); e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, 200, map[string]bool{"verified": true})
	})
	mount("GET", "/overview", "overview.read", func(w http.ResponseWriter, r *http.Request) {
		out, e := a.Service.Overview(r.Context(), adminPrincipal(r), RequestID(r.Context()))
		if e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, 200, out)
	})
	mount("GET", "/search", "", func(w http.ResponseWriter, r *http.Request) {
		out, e := a.Service.Search(r.Context(), adminPrincipal(r), r.URL.Query().Get("q"), RequestID(r.Context()))
		if e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, 200, out)
	})
	mount("GET", "/policies", "policies.read", func(w http.ResponseWriter, r *http.Request) {
		JSON(w, 200, map[string]any{"policy_version": "free-wallet-v1", "commission_rial": "0", "booking_fee_rial": "0", "customer_penalty_rial": "0", "deposit_percent_range": []int{0, 100}, "source": "docs/free-wallet-sms.md; docs/v1.0/contract.md", "editable": false, "blocked_decisions": []string{"DR-07", "DR-08", "DR-09", "DR-10", "DR-11", "DR-13", "DR-14", "DR-16"}})
	})
	for _, resource := range []string{"businesses", "customers", "bookings", "cases", "audit", "staff", "notifications", "transactions", "outgoing", "activity"} {
		right := resource + ".read"
		if resource == "transactions" || resource == "outgoing" {
			right = "finance.read"
		}
		mount("GET", "/"+resource, right, func(w http.ResponseWriter, r *http.Request) {
			values := r.URL.Query()
			limit := 20
			if raw := values.Get("limit"); raw != "" {
				n, e := strconv.Atoi(raw)
				if e != nil {
					a.fail(w, r, staff.ErrInvalid)
					return
				}
				limit = n
			}
			q := staff.Query{Search: values.Get("q"), Status: values.Get("status"), Cursor: values.Get("cursor"), Entity: values.Get("entity"), From: values.Get("from"), To: values.Get("to"), Limit: limit, Priority: values.Get("priority"), Owner: values.Get("owner")}
			if (resource == "audit" || resource == "notifications") && q.Cursor != "" {
				n, e := strconv.ParseInt(q.Cursor, 10, 64)
				if e != nil || n < 1 {
					a.fail(w, r, staff.ErrInvalid)
					return
				}
			}
			out, e := a.Service.UnsafeAllTenantsList(r.Context(), adminPrincipal(r), resource, q, RequestID(r.Context()))
			if e != nil {
				a.fail(w, r, e)
				return
			}
			JSON(w, 200, out)
		})
	}
	for _, resource := range []string{"businesses", "customers", "bookings", "cases"} {
		mount("GET", "/"+resource+"/{id}", resource+".read", func(w http.ResponseWriter, r *http.Request) {
			out, e := a.Service.UnsafeAllTenantsDetail(r.Context(), adminPrincipal(r), resource, r.PathValue("id"), RequestID(r.Context()))
			if e != nil {
				a.fail(w, r, e)
				return
			}
			if resource == "businesses" {
				out = a.businessSubdomainStatus(r.Context(), r.PathValue("id"), out)
			}
			JSON(w, 200, out)
		})
	}
	mount("POST", "/cases", "cases.write", func(w http.ResponseWriter, r *http.Request) {
		var in staff.CreateCase
		if !Decode(w, r, &in) {
			return
		}
		out, e := a.Service.CreateCase(r.Context(), adminPrincipal(r), r.Header.Get("Idempotency-Key"), RequestID(r.Context()), in)
		if e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, out.Status, json.RawMessage(out.Body))
	})
	mount("POST", "/cases/{id}/actions", "cases.write", func(w http.ResponseWriter, r *http.Request) {
		var in staff.CaseAction
		if !Decode(w, r, &in) {
			return
		}
		version, ok := Version(w, r)
		if !ok {
			return
		}
		out, e := a.Service.CaseAction(r.Context(), adminPrincipal(r), r.PathValue("id"), r.Header.Get("Idempotency-Key"), RequestID(r.Context()), version, in)
		if e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, out.Status, json.RawMessage(out.Body))
	})
	mount("POST", "/staff/{id}/revoke", "staff.revoke", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Reason string `json:"reason"`
		}
		if !Decode(w, r, &in) {
			return
		}
		out, e := a.Service.Revoke(r.Context(), adminPrincipal(r), r.PathValue("id"), r.Header.Get("Idempotency-Key"), in.Reason, RequestID(r.Context()))
		if e != nil {
			a.fail(w, r, e)
			return
		}
		JSON(w, out.Status, json.RawMessage(out.Body))
	})
	sub.HandleFunc("/v1/admin/", func(w http.ResponseWriter, r *http.Request) {
		Fail(w, r, 404, "admin.not_found", "این مسیر وجود ندارد.")
	})
}
func (a *Admin) fail(w http.ResponseWriter, r *http.Request, e error) {
	var field *staff.FieldError
	if errors.As(e, &field) {
		Fail(w, r, 400, "admin.invalid_field", field.Message)
		return
	}
	status, code, message := 503, "admin.unavailable", "اطلاعات موقتاً در دسترس نیست. دوباره بررسی کنید."
	switch {
	case errors.Is(e, staff.ErrSession):
		status, code, message = 401, e.Error(), "نشست پایان یافته است. دوباره وارد شوید."
	case errors.Is(e, staff.ErrDenied):
		status, code, message = 403, e.Error(), "مجوز این عملیات را ندارید."
	case errors.Is(e, staff.ErrCode):
		status, code, message = 400, e.Error(), "کد معتبر نیست یا مهلت ورود پایان یافته است."
	case errors.Is(e, staff.ErrCredentials):
		status, code, message = 401, e.Error(), "نام کاربری یا گذرواژه معتبر نیست."
	case errors.Is(e, staff.ErrRate):
		status, code, message = 429, e.Error(), "تعداد تلاش‌ها زیاد است. کمی بعد دوباره تلاش کنید."
		w.Header().Set("Retry-After", "60")
	case errors.Is(e, staff.ErrFresh):
		status, code, message = 403, e.Error(), "ابتدا ورود دومرحله‌ای را دوباره تأیید کنید."
	case errors.Is(e, staff.ErrInvalid), errors.Is(e, postgres.ErrInvalidKey), errors.Is(e, shop.ErrInvalid), errors.Is(e, shop.ErrIncomplete):
		status, code, message = 400, "admin.invalid_request", "اطلاعات یا شناسهٔ درخواست معتبر نیست."
	case errors.Is(e, staff.ErrMissing):
		status, code, message = 404, e.Error(), "رکورد پیدا نشد."
	case errors.Is(e, shop.ErrConflict), errors.Is(e, shop.ErrStale), errors.Is(e, staff.ErrConflict), errors.Is(e, postgres.ErrKeyReused), errors.Is(e, postgres.ErrInFlight):
		status, code, message = 409, "admin.conflict", "اطلاعات تغییر کرده است. نسخهٔ تازه را بررسی کنید."
	}
	Fail(w, r, status, code, message)
}
