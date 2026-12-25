package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/campaign"
	"vaghty.com/barbers/internal/httpapi"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/media"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/notify"
	"vaghty.com/barbers/internal/publicsite"
	"vaghty.com/barbers/internal/push"
	"vaghty.com/barbers/internal/shop"
	"vaghty.com/barbers/internal/sms"
)

const fcmCutoffFormat = "2006-01-02T15:04:05Z"

// New dispatch requires a fixed, explicit UTC admission cutoff. Do not infer
// it from process startup time (which would also discard legitimate queued
// work after a restart). A disabled lane has no usable dispatch cutoff and
// must not attempt to open a service-account file.
func parseFCMDispatch(flag, rawCutoff string) (bool, time.Time, error) {
	switch flag {
	case "", "0":
		return false, time.Time{}, nil
	case "1":
	default:
		return false, time.Time{}, errors.New("FCM_PUSH_ENABLED must be 0 or 1")
	}
	cutoff, err := time.Parse(fcmCutoffFormat, rawCutoff)
	if err != nil || cutoff.Format(fcmCutoffFormat) != rawCutoff ||
		!cutoff.After(time.Unix(0, 0).UTC()) {
		return false, time.Time{}, errors.New("enabled push requires FCM_PUSH_NOT_BEFORE_UTC in YYYY-MM-DDTHH:MM:SSZ format")
	}
	return true, cutoff.UTC(), nil
}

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
	smsAccount := env("KAVENEGAR_ACCOUNT_ALIAS", "primary")
	if len(smsAccount) > 64 {
		return nil, errors.New("SMS account alias too long")
	}
	for _, r := range smsAccount {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
			return nil, errors.New("SMS account alias must use letters, digits, dash or underscore")
		}
	}
	allNotices := os.Getenv("TRANSACTIONAL_SMS_ENABLED") == "1"
	bookingOnly := !allNotices && os.Getenv("BOOKING_SMS_ENABLED") == "1"
	smsControl := &sms.Control{DB: db, Transactionals: os.Getenv("TRANSACTIONAL_SMS_ENABLED") == "1"}
	var sender identity.Sender
	testMode := false
	switch env("SMS_PROVIDER", "kavenegar") {
	case "kavenegar":
		key := os.Getenv("KAVENEGAR_API_KEY")
		template := os.Getenv("KAVENEGAR_OTP_TEMPLATE")
		if key == "" || template == "" {
			return nil, errors.New("KAVENEGAR_API_KEY and KAVENEGAR_OTP_TEMPLATE are required")
		}
		domainTemplate := os.Getenv("KAVENEGAR_OTP_DOMAIN_TEMPLATE")
		if e := sms.ValidateDomainTemplate(template, domainTemplate); e != nil {
			return nil, e
		}
		sender = sms.Kavenegar{Key: key, Template: template, DomainTemplate: domainTemplate, Control: smsControl, AccountAlias: smsAccount}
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
	paymentProvider := env("PAYMENT_PROVIDER", "none")
	if paymentProvider != "none" && paymentProvider != "mock" && paymentProvider != "vandar" && paymentProvider != "simulator" {
		return nil, errors.New("unsupported PAYMENT_PROVIDER")
	}
	simulated := paymentProvider == "simulator"
	if simulated && (environment != "test" || !testMode) {
		return nil, errors.New("simulator requires isolated test SMS/database configuration")
	}
	mockPayments := (environment == "test" && !simulated) || paymentProvider == "mock"
	if environment == "production" && mockPayments {
		return nil, errors.New("mock payments are disabled in production")
	}
	objects, objectWrites, err := media.ObjectsFromEnv()
	if err != nil {
		return nil, err
	}
	requestHours, err := strconv.Atoi(env("BOOKING_REQUEST_RESPONSE_HOURS", "24"))
	if err != nil || requestHours < 1 || requestHours > 72 {
		return nil, errors.New("BOOKING_REQUEST_RESPONSE_HOURS must be an integer from 1 to 72")
	}
	auth := &httpapi.Auth{Service: service, Shop: &shop.Store{DB: db, Identity: service, MockPayments: mockPayments, BookingRequestTTL: time.Duration(requestHours) * time.Hour, NotificationMock: environment != "production"}, Media: &media.Store{DB: db, Objects: objects, WriteObjects: objectWrites}, Origin: origin, Secure: u.Scheme == "https"}
	if enabled := os.Getenv("TENANT_SITES_ENABLED"); enabled != "" && enabled != "0" && enabled != "1" {
		return nil, errors.New("TENANT_SITES_ENABLED must be 0 or 1")
	} else if enabled == "1" {
		auth.Sites, err = publicsite.New(origin, os.Getenv("TENANT_BASE_DOMAIN"))
		if err != nil {
			return nil, err
		}
	}
	finance := &money.Store{DB: db, Origin: origin, ReadBuyerPhone: service.ReadContact}
	finance.ProviderPhone = func(ctx context.Context, actor int64) (string, error) {
		p, e := service.Profile(ctx, identity.Session{Realm: "provider", Principal: actor})
		return p.Phone, e
	}
	finance.PaymentsEnabled = os.Getenv("PAYMENTS_ENABLED") == "1"
	if enabled := os.Getenv("PRO_SUBSCRIPTION_SALES_ENABLED"); enabled != "" && enabled != "0" && enabled != "1" {
		return nil, errors.New("PRO_SUBSCRIPTION_SALES_ENABLED must be 0 or 1")
	} else {
		finance.ProSalesEnabled = enabled == "1"
	}
	if enabled := os.Getenv("PRO_SUBSCRIPTION_24_MONTH_ENABLED"); enabled != "" && enabled != "0" && enabled != "1" {
		return nil, errors.New("PRO_SUBSCRIPTION_24_MONTH_ENABLED must be 0 or 1")
	} else {
		finance.Pro24MonthEnabled = enabled == "1"
	}
	if finance.ProSalesEnabled && (!finance.PaymentsEnabled || (paymentProvider != "vandar" && !simulated)) {
		return nil, errors.New("Pro subscription sales require a configured payment gateway")
	}
	finance.RefundsEnabled = os.Getenv("REFUNDS_ENABLED") == "1"
	finance.PayoutsEnabled = os.Getenv("PAYOUTS_ENABLED") == "1"
	finance.KYCEnabled = os.Getenv("KYC_ENABLED") == "1"
	finance.SMSEnabled = os.Getenv("CAMPAIGNS_ENABLED") == "1"
	if value, explicit := os.LookupEnv("SMS_CREDITS_ENABLED"); explicit && value != "" {
		if value != "0" && value != "1" {
			return nil, errors.New("SMS_CREDITS_ENABLED must be 0 or 1")
		}
		finance.SMSEnabled = value == "1"
	}
	if finance.PaymentsEnabled || finance.RefundsEnabled || finance.PayoutsEnabled || finance.KYCEnabled || finance.SMSEnabled || os.Getenv("VANDAR_API_KEY") != "" {
		finance.Key, err = base64.StdEncoding.DecodeString(os.Getenv("FINANCE_KEY_B64"))
		if err != nil || len(finance.Key) != 32 {
			return nil, errors.New("FINANCE_KEY_B64 must contain 32 random bytes")
		}
		if bytes.Equal(finance.Key, key) {
			return nil, errors.New("finance and auth encryption keys must differ")
		}
		if mockPayments {
			return nil, errors.New("real finance cannot run with mock booking payments")
		}
		if simulated {
			finance.Gateway = money.Simulator{DB: db}
		} else {
			if db != nil {
				var simulatedRows bool
				if e := db.QueryRow(context.Background(), `SELECT EXISTS(SELECT 1 FROM money_simulator)`).Scan(&simulatedRows); e != nil {
					return nil, e
				}
				if simulatedRows {
					return nil, errors.New("live finance requires a database without simulated vendor records")
				}
			}
			minimum, e := positiveEnv("PAYMENT_MIN_AMOUNT_RIAL", 1000, int(money.MaxAmount))
			if e != nil || minimum < 1000 || minimum%10 != 0 {
				return nil, errors.New("PAYMENT_MIN_AMOUNT_RIAL must be a whole-Toman amount of at least 1000 Rial")
			}
			gateway := money.Vandar{MinimumAmount: int64(minimum), APIKey: os.Getenv("VANDAR_API_KEY"), AccessToken: os.Getenv("VANDAR_ACCESS_TOKEN"), Business: os.Getenv("VANDAR_BUSINESS"), RefundAmountUnit: os.Getenv("VANDAR_REFUND_AMOUNT_UNIT")}
			if gateway.APIKey == "" || gateway.AccessToken == "" || gateway.Business == "" {
				return nil, errors.New("payment credentials and business are required")
			}
			if finance.RefundsEnabled && gateway.RefundAmountUnit != "rial" && gateway.RefundAmountUnit != "toman" {
				return nil, errors.New("VANDAR_REFUND_AMOUNT_UNIT must be confirmed as rial or toman")
			}
			if os.Getenv("VANDAR_REFRESH_TOKEN") == "" {
				return nil, errors.New("VANDAR_REFRESH_TOKEN is required for credential renewal")
			}
			gateway.TokenSource = finance.TokenSource(gateway.Business, gateway.AccessToken, os.Getenv("VANDAR_REFRESH_TOKEN"), gateway)
			gateway.Wait = finance.GatewayQuota(gateway.Business)
			finance.Gateway = gateway
		}
	}
	// The release is subscription-only and permits transactional SMS, not
	// new promotional campaign submission. Keep the historical inquiry adapter.
	finance.RestrictToSubscriptions()
	campaigns := &campaign.Store{Money: finance, Identity: service, Enabled: os.Getenv("CAMPAIGNS_ENABLED") == "1" && !finance.SubscriptionOnly()}
	if campaigns.Enabled && (os.Getenv("KAVENEGAR_CAMPAIGN_SENDER") == "" || os.Getenv("KAVENEGAR_API_KEY") == "") {
		return nil, errors.New("approved campaign sender and key are required")
	}
	// Admission and recovery are separate. Existing submissions still need the
	// configured key for status inquiry when new campaigns/credit sales are off.
	if !simulated && os.Getenv("KAVENEGAR_API_KEY") != "" {
		campaigns.Sender = campaign.Kavenegar{Key: os.Getenv("KAVENEGAR_API_KEY"), Line: os.Getenv("KAVENEGAR_CAMPAIGN_SENDER"), Control: smsControl, AccountAlias: smsAccount}
	}
	if (allNotices || bookingOnly) && (testMode || simulated || os.Getenv("KAVENEGAR_API_KEY") == "") {
		return nil, errors.New("transactional SMS requires real SMS and a Kavenegar API key")
	}
	auth.Notices = &notify.Store{Money: finance, Identity: service, Enabled: allNotices || bookingOnly, BookingOnly: bookingOnly, Transport: sms.Transport{Key: os.Getenv("KAVENEGAR_API_KEY"), Line: os.Getenv("KAVENEGAR_TRANSACTIONAL_SENDER"), Purpose: "transactional", Control: smsControl, AccountAlias: smsAccount}}
	pushEnabled, pushCutoff, err := parseFCMDispatch(os.Getenv("FCM_PUSH_ENABLED"), os.Getenv("FCM_PUSH_NOT_BEFORE_UTC"))
	if err != nil {
		return nil, err
	}
	if pushEnabled {
		raw, e := os.ReadFile(os.Getenv("FCM_SERVICE_ACCOUNT_FILE"))
		if e != nil {
			return nil, errors.New("FCM service account file is required")
		}
		sender, e := push.NewFCM(raw, nil)
		if e != nil {
			return nil, errors.New("FCM service account configuration is invalid")
		}
		auth.Push = &push.Store{DB: db, Sender: sender, NotBefore: pushCutoff}
	}
	auth.SMSCallbacks = os.Getenv("SMS_CALLBACK_ENABLED") == "1"
	auth.Money = finance
	auth.Campaign = campaigns
	auth.Shop.SchedulingOnly = true
	auth.Shop.RealPayments = finance.PaymentsEnabled && finance.RefundsEnabled
	if cidr := os.Getenv("TRUSTED_PROXY_CIDR"); cidr != "" {
		_, auth.TrustedProxy, err = net.ParseCIDR(cidr)
		if err != nil {
			return nil, errors.New("invalid TRUSTED_PROXY_CIDR")
		}
	}
	if err = configureAdmin(auth, db, key, sender); err != nil {
		return nil, err
	}
	if auth.Admin != nil {
		finance.MatchesStaffPhone = auth.Admin.Service.MatchesPhoneKey
	}
	return auth, nil
}
