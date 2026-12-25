package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func notificationFCMFixtureEnv(t *testing.T) {
	t.Helper()
	for key, value := range map[string]string{
		"APP_ENV": "test", "APP_ORIGIN": "http://127.0.0.1:18080",
		"ADDR": "127.0.0.1:0", "DATABASE_URL": "postgres://fixture:fixture@127.0.0.1/barbers_test",
		"AUTH_KEY_B64": "YmFyYmVycy1sb2NhbC10ZXN0LWtleS0wMDAwMDAwMDA=", "SMS_PROVIDER": "test",
		"PAYMENT_PROVIDER": "none", "PAYMENTS_ENABLED": "0", "REFUNDS_ENABLED": "0", "PAYOUTS_ENABLED": "0",
		"CAMPAIGNS_ENABLED": "0", "SMS_CREDITS_ENABLED": "0", "KYC_ENABLED": "0", "VANDAR_API_KEY": "",
		"TRANSACTIONAL_SMS_ENABLED": "0", "BOOKING_SMS_ENABLED": "0", "TENANT_SITES_ENABLED": "0",
		"TRUSTED_PROXY_CIDR": "", "ADMIN_ENABLED": "0", "FCM_PUSH_ENABLED": "0",
		"FCM_SERVICE_ACCOUNT_FILE": filepath.Join(t.TempDir(), "synthetic-absent-private-file"),
		"FCM_PUSH_NOT_BEFORE_UTC":  "",
	} {
		t.Setenv(key, value)
	}
}

// A missing cutoff must be rejected before attempting to open even a local
// credential. Never use an inherited host path or actual secret in this test.
func TestFCMDispatchCutoffRequiredBeforeCredentialRead(t *testing.T) {
	notificationFCMFixtureEnv(t)
	t.Setenv("FCM_PUSH_ENABLED", "1")
	if _, err := authConfig(nil); err == nil || !strings.Contains(err.Error(), "FCM_PUSH_NOT_BEFORE_UTC") {
		t.Fatal("enabled configuration did not reject missing cutoff before credential file access")
	}
}

func TestFCMDispatchDisabledDoesNotRequireCredentialOrCutoff(t *testing.T) {
	notificationFCMFixtureEnv(t)
	t.Setenv("FCM_PUSH_NOT_BEFORE_UTC", "invalid-stale-disabled-value")
	a, err := authConfig(nil)
	if err != nil || a == nil || a.Push != nil {
		t.Fatal("disabled configuration acquired unwanted FCM sender or refused startup")
	}
}
