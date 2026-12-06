// Package publicsite holds trusted request-site context shared by HTTP and money.
// A hostname selects a business surface; it never authorizes a customer or owner.
package publicsite

import (
	"context"
	"errors"
	"net/url"
	"regexp"
	"strings"
)

var label = regexp.MustCompile(`^[a-z][a-z0-9-]{1,28}[a-z0-9]$`)
var reserved = map[string]bool{"www": true, "api": true, "app": true, "admin": true, "auth": true, "mail": true, "support": true, "status": true, "staging": true, "assets": true, "cdn": true, "static": true, "help": true, "billing": true, "dev": true, "test": true}

func ValidUsername(value string) bool { return label.MatchString(value) && !reserved[value] }

type Config struct {
	Origin string
	Domain string
}

// New only enables routing for a base domain equal to the configured apex.
// The configured origin supplies the scheme/port; forwarding headers do not.
func New(origin, domain string) (*Config, error) {
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || strings.Contains(origin, "#") || (u.Scheme != "http" && u.Scheme != "https") || domain != strings.ToLower(domain) || domain != u.Hostname() || strings.ContainsAny(domain, ":/ _") || strings.HasSuffix(domain, ".") {
		return nil, errors.New("TENANT_BASE_DOMAIN must equal the APP_ORIGIN hostname")
	}
	return &Config{Origin: origin, Domain: domain}, nil
}

// APIHost is the sole reserved sibling accepted by the public API ingress.
func (c *Config) APIHost() string {
	u, _ := url.Parse(c.Origin)
	return "api." + u.Host
}

func (c *Config) TenantOrigin(username string) string {
	if c == nil || !ValidUsername(username) {
		return ""
	}
	u, _ := url.Parse(c.Origin)
	return u.Scheme + "://" + username + "." + u.Host
}

// Host returns an empty handle for the apex and rejects malformed/foreign hosts.
func (c *Config) Host(host string) (string, bool) {
	if c == nil {
		return "", false
	}
	u, _ := url.Parse(c.Origin)
	if host == u.Host {
		return "", true
	}
	suffix := "." + u.Host
	if !strings.HasSuffix(host, suffix) {
		return "", false
	}
	name := strings.TrimSuffix(host, suffix)
	return name, ValidUsername(name)
}

type Site struct {
	ApexOrigin       string `json:"apex_origin"`
	TenantBaseDomain string `json:"tenant_base_domain"`
	BusinessID       string `json:"business_id,omitempty"`
	Username         string `json:"username,omitempty"`
	Subdomain        string `json:"subdomain,omitempty"`
	RequestOrigin    string `json:"request_origin"`
	TenantOrigin     string `json:"tenant_origin,omitempty"`
	ProfileURL       string `json:"profile_url,omitempty"`
	BookingURL       string `json:"booking_url,omitempty"`
	Tenant           bool   `json:"tenant"`
	Published        bool   `json:"-"`
}

type siteKey struct{}

func With(ctx context.Context, site Site) context.Context {
	return context.WithValue(ctx, siteKey{}, site)
}
func From(ctx context.Context) Site { site, _ := ctx.Value(siteKey{}).(Site); return site }

// Site records an identity, which can remain available for receipt recovery
// even after branding is lost. No username alone implies an active branded site.
func (c *Config) Site(host, businessID, username string, published bool) Site {
	u, _ := url.Parse(c.Origin)
	s := Site{ApexOrigin: c.Origin, TenantBaseDomain: c.Domain, RequestOrigin: u.Scheme + "://" + host, BusinessID: businessID, Username: username, Tenant: businessID != "", Published: published}
	if username != "" && published {
		s.ProfileURL = c.ProfileURL(username, false)
		s.BookingURL = c.Origin + "/booking/?business=" + url.QueryEscape(username)
	}
	return s
}

// BrandedSite only advertises a subdomain after a server-side entitlement read.
func (c *Config) BrandedSite(host, businessID, username string, published, eligible bool) Site {
	if !eligible {
		return c.Site(host, businessID, username, published)
	}
	return c.SiteWithSubdomain(host, businessID, username, username, published)
}

// SiteWithSubdomain separates the host label from the username used by public
// paths and booking APIs. Only labels resolved by the store are passed here.
func (c *Config) SiteWithSubdomain(host, businessID, username, subdomain string, published bool) Site {
	s := c.Site(host, businessID, username, published)
	if published {
		s.TenantOrigin = c.TenantOrigin(subdomain)
		if s.TenantOrigin != "" {
			s.Subdomain = subdomain
			s.ProfileURL = s.TenantOrigin + "/"
			s.BookingURL = s.TenantOrigin + "/booking/?business=" + url.QueryEscape(username)
		}
	}
	return s
}

func (s Site) ActiveTenantHost() bool {
	return s.Tenant && s.TenantOrigin != "" && s.RequestOrigin == s.TenantOrigin
}

func (c *Config) ProfileURL(username string, eligible bool) string {
	if eligible {
		if origin := c.TenantOrigin(username); origin != "" {
			return origin + "/"
		}
	}
	return c.Origin + "/business/@" + url.PathEscape(username)
}
