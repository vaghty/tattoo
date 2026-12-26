package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProviderPaymentStatusConfigurationAbsentAndPrivateFile(t *testing.T) {
	t.Setenv("COMMERCIAL_PROVIDER_PAYMENT_STATUS_DATABASE_URL", "")
	t.Setenv("COMMERCIAL_PROVIDER_PAYMENT_STATUS_DATABASE_URL_FILE", "")
	if got, e := providerPaymentStatusConfig(t.Context(), nil); e != nil || got != nil {
		t.Fatal(got, e)
	}
	t.Setenv("COMMERCIAL_PROVIDER_PAYMENT_STATUS_DATABASE_URL", "postgres://private.invalid")
	if got, e := providerPaymentStatusConfig(t.Context(), nil); e == nil || got != nil || strings.Contains(e.Error(), "private.invalid") {
		t.Fatal("inline accepted or leaked")
	}
	t.Setenv("COMMERCIAL_PROVIDER_PAYMENT_STATUS_DATABASE_URL", "")
	p := filepath.Join(t.TempDir(), "restricted-url")
	if e := os.WriteFile(p, []byte(""), 0600); e != nil {
		t.Fatal(e)
	}
	t.Setenv("COMMERCIAL_PROVIDER_PAYMENT_STATUS_DATABASE_URL_FILE", p)
	if got, e := providerPaymentStatusConfig(t.Context(), nil); e == nil || got != nil {
		t.Fatal("empty explicit file accepted")
	}
	if e := os.WriteFile(p, []byte("postgres://private.invalid"), 0644); e != nil {
		t.Fatal(e)
	}
	if e := os.Chmod(p, 0644); e != nil {
		t.Fatal(e)
	}
	if got, e := providerPaymentStatusConfig(t.Context(), nil); e == nil || got != nil || strings.Contains(e.Error(), "private.invalid") {
		t.Fatal("insecure file accepted or leaked")
	}
}
