package main

import (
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
