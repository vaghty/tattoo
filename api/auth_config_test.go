package main

import (
	"bytes"
	"encoding/base64"
	"testing"

	"vaghty.com/barbers/internal/campaign"
)

func TestCampaignAdmissionOffRetainsRecoveryAdapter(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("APP_ORIGIN", "https://app.test")
	t.Setenv("AUTH_KEY_B64", "YmFyYmVycy1sb2NhbC10ZXN0LWtleS0wMDAwMDAwMDA=")
	t.Setenv("SMS_PROVIDER", "kavenegar")
	t.Setenv("KAVENEGAR_API_KEY", "fixture-key")
	t.Setenv("KAVENEGAR_OTP_TEMPLATE", "fixture-template")
	t.Setenv("KAVENEGAR_CAMPAIGN_SENDER", "")
	t.Setenv("PAYMENT_PROVIDER", "none")
	for _, name := range []string{"PAYMENTS_ENABLED", "REFUNDS_ENABLED", "PAYOUTS_ENABLED", "KYC_ENABLED", "CAMPAIGNS_ENABLED", "VANDAR_API_KEY", "TRUSTED_PROXY_CIDR"} {
		t.Setenv(name, "")
	}
	auth, err := authConfig(nil)
	if err != nil {
		t.Fatal(err)
	}
	if auth.Campaign.Enabled || auth.Money.SMSEnabled {
		t.Fatal("campaign admission unexpectedly enabled")
	}
	adapter, ok := auth.Campaign.Sender.(campaign.Kavenegar)
	if !ok || adapter.Key != "fixture-key" {
		t.Fatal("disabling new campaigns removed the status inquiry adapter")
	}
}

func TestFinanceSimulatorCannotEnterProduction(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("APP_ORIGIN", "https://app.test")
	t.Setenv("AUTH_KEY_B64", "YmFyYmVycy1sb2NhbC10ZXN0LWtleS0wMDAwMDAwMDA=")
	t.Setenv("SMS_PROVIDER", "kavenegar")
	t.Setenv("KAVENEGAR_API_KEY", "fixture")
	t.Setenv("KAVENEGAR_OTP_TEMPLATE", "fixture")
	t.Setenv("PAYMENT_PROVIDER", "simulator")
	if _, e := authConfig(nil); e == nil {
		t.Fatal("production accepted simulator")
	}
}

func TestSimulatorDoesNotRetainLiveCampaignSender(t *testing.T) {
	for name, value := range map[string]string{
		"APP_ENV": "test", "APP_ORIGIN": "http://localhost:3000", "SMS_PROVIDER": "test", "ADDR": "127.0.0.1:18082", "DEV_ALLOW_NETWORK": "0",
		"DATABASE_URL": "postgres://fixture:fixture@localhost/barbers_test", "PAYMENT_PROVIDER": "simulator", "PAYMENTS_ENABLED": "1", "REFUNDS_ENABLED": "1", "PAYOUTS_ENABLED": "1", "KYC_ENABLED": "1", "CAMPAIGNS_ENABLED": "0", "SMS_CREDITS_ENABLED": "1",
		"AUTH_KEY_B64": "YmFyYmVycy1sb2NhbC10ZXN0LWtleS0wMDAwMDAwMDA=", "FINANCE_KEY_B64": base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{5}, 32)), "KAVENEGAR_API_KEY": "synthetic-configured-live-key", "TRUSTED_PROXY_CIDR": "", "TENANT_SITES_ENABLED": "0",
	} {
		t.Setenv(name, value)
	}
	a, e := authConfig(nil)
	if e != nil {
		t.Fatal(e)
	}
	if a.Campaign.Sender != nil || a.Campaign.Enabled || a.Money.SMSEnabled || a.Shop.MockPayments || a.Shop.RealPayments || !a.Money.PaymentsEnabled || a.Money.RefundsEnabled || a.Money.PayoutsEnabled || a.Money.KYCEnabled || !a.Money.SubscriptionOnly() {
		t.Fatal("simulator mixed live senders or mock booking ledger")
	}
}

func TestLegacyCampaignSwitchCannotReviveSubmissionInSubscriptionOnlyMode(t *testing.T) {
	for name, value := range map[string]string{"APP_ENV": "production", "APP_ORIGIN": "https://app.test", "AUTH_KEY_B64": "YmFyYmVycy1sb2NhbC10ZXN0LWtleS0wMDAwMDAwMDA=", "SMS_PROVIDER": "kavenegar", "KAVENEGAR_API_KEY": "fixture-key", "KAVENEGAR_OTP_TEMPLATE": "fixture-template", "KAVENEGAR_CAMPAIGN_SENDER": "1000", "PAYMENT_PROVIDER": "none", "SMS_CREDITS_ENABLED": "0", "CAMPAIGNS_ENABLED": "1", "VANDAR_API_KEY": "", "PAYMENTS_ENABLED": "0", "REFUNDS_ENABLED": "0", "PAYOUTS_ENABLED": "0", "KYC_ENABLED": "0", "TRUSTED_PROXY_CIDR": "", "TRANSACTIONAL_SMS_ENABLED": "0"} {
		t.Setenv(name, value)
	}
	a, e := authConfig(nil)
	if e != nil {
		t.Fatal(e)
	}
	if a.Money.SMSEnabled || a.Campaign.Enabled || a.Campaign.Sender == nil || !a.Money.SubscriptionOnly() {
		t.Fatal("retired campaign admission revived or recovery adapter lost")
	}
}

func TestTransactionalSMSUsesDefaultSender(t *testing.T) {
	for key, value := range map[string]string{"APP_ENV": "production", "APP_ORIGIN": "https://app.test", "AUTH_KEY_B64": "YmFyYmVycy1sb2NhbC10ZXN0LWtleS0wMDAwMDAwMDA=", "SMS_PROVIDER": "kavenegar", "KAVENEGAR_API_KEY": "fixture-key", "KAVENEGAR_OTP_TEMPLATE": "fixture-template", "KAVENEGAR_TRANSACTIONAL_SENDER": "", "TRANSACTIONAL_SMS_ENABLED": "1", "PAYMENT_PROVIDER": "none", "CAMPAIGNS_ENABLED": "0", "VANDAR_API_KEY": "", "ADMIN_ENABLED": "0"} {
		t.Setenv(key, value)
	}
	auth, e := authConfig(nil)
	if e != nil {
		t.Fatal(e)
	}
	if !auth.Notices.Enabled || auth.Notices.Transport.Line != "" || auth.Notices.Transport.Key != "fixture-key" {
		t.Fatal("default sender rejected")
	}
}
