package sms

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

var ErrDelivery = errors.New("SMS delivery unavailable")

// Kavenegar selects the optional approved origin-bound template before sending
// once. An ambiguous response never triggers another send or template fallback.
type Kavenegar struct {
	Key, Template  string
	DomainTemplate string
	AccountAlias   string
	Client         *http.Client
	Control        *Control
}

var lookupTemplateName = regexp.MustCompile(`^[A-Za-z0-9-]{1,100}$`)
var smsDNSLabel = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)

// ValidateDomainTemplate protects server startup from ambiguous configuration;
// only Kavenegar can confirm that the separate template is approved.
func ValidateDomainTemplate(legacy, domain string) error {
	if domain != "" && (!lookupTemplateName.MatchString(domain) || strings.EqualFold(legacy, domain)) {
		return errors.New("KAVENEGAR_OTP_DOMAIN_TEMPLATE must be a distinct template name (ASCII letters, digits or hyphens)")
	}
	return nil
}

// otpDomain carries only a DNS hostname, never a URL, port, address, path or
// untrusted string. Kavenegar allows token2 at most 100 characters.
func otpDomain(origin string) string {
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Host == "" ||
		u.Host != u.Hostname() || u.Path != "" || u.RawQuery != "" ||
		u.ForceQuery || u.Fragment != "" || strings.ContainsAny(origin, "#\r\n\t") {
		return ""
	}
	host := strings.ToLower(u.Hostname())
	if len(host) > 100 || net.ParseIP(host) != nil || strings.HasSuffix(host, ".localhost") {
		return ""
	}
	labels := strings.Split(host, ".")
	if len(labels) < 2 {
		return ""
	}
	for _, label := range labels {
		if !smsDNSLabel.MatchString(label) {
			return ""
		}
	}
	return host
}

func (s Kavenegar) Send(ctx context.Context, phone, code string) error {
	return s.SendForOrigin(ctx, phone, code, "")
}

func (s Kavenegar) SendForOrigin(ctx context.Context, phone, code, origin string) error {
	t := Transport{Key: s.Key, HTTP: s.Client, Control: s.Control, Purpose: "otp", AccountAlias: s.AccountAlias}
	template, domain := s.Template, ""
	if s.DomainTemplate != "" {
		if host := otpDomain(origin); host != "" {
			template, domain = s.DomainTemplate, host
		}
	}
	d, e := t.lookupOTP(ctx, phone, code, template, domain)
	if e != nil || d.State != "accepted" && d.State != "delivered" {
		return ErrDelivery
	}
	if s.Control != nil {
		if e = s.Control.Observe(ctx, t.Account(), "otp", d); e != nil {
			return ErrDelivery
		}
	}
	return nil
}

type TestSender struct{}

func (TestSender) Send(context.Context, string, string) error { return nil }
