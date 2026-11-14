package httpapi

import (
	"errors"
	"net"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/publicsite"
	"vaghty.com/barbers/internal/shop"
)

// SiteBoundary is inert until explicitly enabled. Tenant hosts expose a narrow
// customer surface; apex ownership and customer checks remain unchanged.
func (a Auth) SiteBoundary(next http.Handler) http.Handler {
	if a.Sites == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Admin has its own exact-origin, CIDR and realm boundary. Never resolve
		// admin.vaghty.com as a provider username on tenant-site deployments.
		if a.Admin != nil && strings.HasPrefix(r.URL.Path, "/v1/admin/") {
			next.ServeHTTP(w, r)
			return
		}
		// The container's existing loopback healthcheck is not a public origin.
		if r.URL.Path == "/v1/health" || r.URL.Path == "/v1/ready" {
			peer, _, _ := net.SplitHostPort(r.RemoteAddr)
			host, _, _ := net.SplitHostPort(r.Host)
			if net.ParseIP(peer).IsLoopback() && net.ParseIP(host).IsLoopback() {
				next.ServeHTTP(w, r)
				return
			}
		}
		handle, ok := a.Sites.Host(r.Host)
		if !ok {
			siteMissing(w, r)
			return
		}
		site := a.Sites.Site(r.Host, "", "", false)
		if handle != "" {
			id, canonical, published, err := a.Shop.ResolveSite(r.Context(), handle)
			if err != nil {
				siteError(w, r, err)
				return
			}
			site = a.Sites.Site(r.Host, id, canonical, published)
		}
		request := r
		r = r.WithContext(publicsite.With(r.Context(), site))
		defer func() { request.Pattern = r.Pattern }()
		Origin(a.Origin, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if site.Tenant && !a.tenantRequest(w, r, site) {
				return
			}
			next.ServeHTTP(w, r)
		})).ServeHTTP(w, r)
	})
}

func siteMissing(w http.ResponseWriter, r *http.Request) {
	Fail(w, r, http.StatusNotFound, "request.not_found", "این مسیر وجود ندارد.")
}
func siteError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, shop.ErrMissing) || errors.Is(err, pgx.ErrNoRows) {
		siteMissing(w, r)
		return
	}
	Fail(w, r, http.StatusServiceUnavailable, "site.unavailable", "صفحه موقتاً در دسترس نیست. دوباره تلاش کنید.")
}

func (a Auth) tenantRequest(w http.ResponseWriter, r *http.Request, site publicsite.Site) bool {
	p := r.URL.Path
	// Validate all host-selected references, including legacy ID based public reads.
	if strings.HasPrefix(p, "/v1/public/businesses/") {
		handle := strings.Split(strings.TrimPrefix(p, "/v1/public/businesses/"), "/")[0]
		return a.siteUsername(w, r, site, handle)
	}
	if p == "/v1/public/business" || p == "/v1/public/content" {
		if len(r.URL.Query()["id"]) != 1 || r.URL.Query().Get("id") != site.BusinessID {
			siteMissing(w, r)
			return false
		}
		return true
	}
	if strings.HasPrefix(p, "/v1/public/business/") && strings.HasSuffix(p, "/view") {
		if strings.TrimSuffix(strings.TrimPrefix(p, "/v1/public/business/"), "/view") != site.BusinessID {
			siteMissing(w, r)
			return false
		}
		return true
	}
	if strings.HasPrefix(p, "/v1/public/media/") {
		var found bool
		err := a.Shop.DB.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM shop_media WHERE id=$1 AND business_id=$2)`, strings.TrimPrefix(p, "/v1/public/media/"), site.BusinessID).Scan(&found)
		if err != nil {
			siteError(w, r, err)
			return false
		}
		if !found {
			siteMissing(w, r)
			return false
		}
		return true
	}
	if strings.HasPrefix(p, "/v1/customer/auth/") {
		return true
	}
	if strings.HasPrefix(p, "/v1/customer/") {
		// Authenticate before checking opaque booking/payment IDs, so public callers
		// cannot use status differences to discover private records.
		session, err := a.Service.Authenticate(r.Context(), "customer", cookie(r, "customer_session"))
		if err != nil {
			a.fail(w, r, err)
			return false
		}
		if p == "/v1/customer/profile" {
			return true
		}
		if p == "/v1/customer/offers" {
			return true
		} // handler pins discovery to this site
		if strings.HasPrefix(p, "/v1/customer/businesses/") && strings.HasSuffix(p, "/quote") {
			name := strings.TrimSuffix(strings.TrimPrefix(p, "/v1/customer/businesses/"), "/quote")
			return a.siteUsername(w, r, site, name)
		}
		if strings.HasPrefix(p, "/v1/customer/offers/") && strings.HasSuffix(p, "/view") {
			id := strings.TrimSuffix(strings.TrimPrefix(p, "/v1/customer/offers/"), "/view")
			var exists bool
			if err := a.Shop.DB.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM offers WHERE id=$1 AND business_id=$2)`, id, site.BusinessID).Scan(&exists); err != nil {
				siteError(w, r, err)
				return false
			}
			if !exists {
				siteMissing(w, r)
			}
			return exists
		}
		if p == "/v1/customer/bookings" && r.Method == "POST" {
			return true
		} // body checked after Decode
		var found bool
		if strings.HasPrefix(p, "/v1/customer/bookings/") {
			id := strings.Split(strings.TrimPrefix(p, "/v1/customer/bookings/"), "/")[0]
			err = a.Shop.DB.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM appointments WHERE id=$1 AND business_id=$2 AND customer_id=$3)`, id, site.BusinessID, session.Principal).Scan(&found)
		} else if strings.HasPrefix(p, "/v1/customer/payments/") && r.Method == "GET" {
			id := strings.TrimPrefix(p, "/v1/customer/payments/")
			err = a.Shop.DB.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM money_payments p JOIN appointments a ON a.id=p.booking_id WHERE p.id=$1 AND a.business_id=$2 AND p.realm='customer' AND p.actor_id=$3 AND a.customer_id=$3)`, id, site.BusinessID, session.Principal).Scan(&found)
		}
		if err != nil {
			siteError(w, r, err)
			return false
		}
		if !found {
			siteMissing(w, r)
			return false
		}
		return true
	}
	if strings.HasPrefix(p, "/v1/") {
		siteMissing(w, r)
		return false
	}
	if strings.HasPrefix(p, "/business/@") {
		return a.siteUsername(w, r, site, strings.TrimSuffix(strings.TrimPrefix(p, "/business/@"), "/"))
	}
	if p == "/" || p == "/business/" || p == "/booking/" || p == "/payment/" {
		if values := r.URL.Query()["business"]; len(values) > 0 {
			if len(values) != 1 {
				siteMissing(w, r)
				return false
			}
			return a.siteUsername(w, r, site, values[0])
		}
		return true
	}
	for _, prefix := range []string{"/business/", "/booking/", "/payment/"} {
		if strings.HasPrefix(p, prefix) && strings.HasSuffix(p, ".txt") {
			return true
		}
	}
	for _, prefix := range []string{"/_next/static/", "/fonts/", "/images/"} {
		if strings.HasPrefix(p, prefix) {
			return true
		}
	}
	for _, file := range []string{"/logo.svg", "/icon-192.png", "/icon-512.png", "/favicon.ico", "/manifest.webmanifest", "/manifest.json", "/sw.js", "/offline/", "/offline.html", "/robots.txt", "/sitemap.xml"} {
		if p == file {
			return true
		}
	}
	siteMissing(w, r)
	return false
}

func (a Auth) siteUsername(w http.ResponseWriter, r *http.Request, site publicsite.Site, username string) bool {
	id, _, _, err := a.Shop.ResolveSite(r.Context(), username)
	if err != nil {
		siteError(w, r, err)
		return false
	}
	if id != site.BusinessID {
		siteMissing(w, r)
		return false
	}
	return true
}
