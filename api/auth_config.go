package main

import (
	"encoding/base64"
	"errors"
	"net"
	"net/url"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/httpapi"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/media"
	"vaghty.com/barbers/internal/shop"
	"vaghty.com/barbers/internal/sms"
)

func authConfig(db *pgxpool.Pool) (*httpapi.Auth, error) {
	environment := env("APP_ENV", "production")
	if environment != "production" && environment != "development" && environment != "test" {
		return nil, errors.New("APP_ENV must be production, development or test")
	}
	origin := os.Getenv("APP_ORIGIN")
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Path != "" || (u.Scheme != "https" && u.Scheme != "http") {
		return nil, errors.New("APP_ORIGIN must be an exact origin without a trailing slash")
	}
	local := u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1"
	// Explicit LAN fixture access never relaxes production or real-SMS rules.
	networkFixture := environment == "test" && os.Getenv("DEV_ALLOW_NETWORK") == "1" && os.Getenv("SMS_PROVIDER") == "test"
	if u.Scheme != "https" && (environment == "production" || (!local && !networkFixture)) {
		return nil, errors.New("HTTPS is required outside explicit local development")
	}
	key, err := base64.StdEncoding.DecodeString(os.Getenv("AUTH_KEY_B64"))
	if err != nil || len(key) != 32 {
		return nil, errors.New("AUTH_KEY_B64 must contain 32 random bytes encoded as base64")
	}
	var sender identity.Sender
	testMode := false
	switch env("SMS_PROVIDER", "kavenegar") {
	case "kavenegar":
		key := os.Getenv("KAVENEGAR_API_KEY")
		template := os.Getenv("KAVENEGAR_OTP_TEMPLATE")
		if key == "" || template == "" {
			return nil, errors.New("KAVENEGAR_API_KEY and KAVENEGAR_OTP_TEMPLATE are required")
		}
		sender = sms.Kavenegar{Key: key, Template: template}
	case "test":
		host, _, e := net.SplitHostPort(env("ADDR", "0.0.0.0:8080"))
		if environment != "test" || e != nil || net.ParseIP(host) == nil || (!networkFixture && (!local || !net.ParseIP(host).IsLoopback())) {
			return nil, errors.New("test SMS requires APP_ENV=test and a loopback origin/listen address")
		}
		// Prevent the local fixture from being enabled against a production database.
		dbURL, e := url.Parse(os.Getenv("DATABASE_URL"))
		if e != nil || !strings.HasSuffix(dbURL.Path, "/barbers_test") {
			return nil, errors.New("test SMS requires the isolated barbers_test database")
		}
		sender = sms.TestSender{}
		testMode = true
	default:
		return nil, errors.New("unsupported SMS_PROVIDER")
	}
	service, err := identity.New(db, key, sender)
	if err != nil {
		return nil, err
	}
	if testMode {
		service.UseTestCode("123456")
	}
	mockPayments := environment == "test" || os.Getenv("PAYMENT_PROVIDER") == "mock"
	if environment == "production" && mockPayments {
		return nil, errors.New("mock payments are disabled in production")
	}
	auth := &httpapi.Auth{Service: service, Shop: &shop.Store{DB: db, Identity: service, MockPayments: mockPayments, NotificationMock: environment != "production"}, Media: &media.Store{DB: db}, Origin: origin, Secure: u.Scheme == "https"}
	if cidr := os.Getenv("TRUSTED_PROXY_CIDR"); cidr != "" {
		_, auth.TrustedProxy, err = net.ParseCIDR(cidr)
		if err != nil {
			return nil, errors.New("invalid TRUSTED_PROXY_CIDR")
		}
	}
	return auth, nil
}
