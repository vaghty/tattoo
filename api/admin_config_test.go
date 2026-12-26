package main

import (
	"bytes"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"

	"vaghty.com/barbers/internal/httpapi"
	"vaghty.com/barbers/internal/sms"
)

func TestAdminConfigFailClosedAndKeyFiles(t *testing.T) {
	t.Setenv("ADMIN_ENABLED", "0")
	a := &httpapi.Auth{Origin: "https://vaghty.example.test"}
	if e := configureAdmin(a, nil, nil, sms.TestSender{}); e != nil || a.Admin != nil {
		t.Fatal("admin must default unmounted", e)
	}
	file := filepath.Join(t.TempDir(), "admin-key")
	key := bytes.Repeat([]byte{45}, 32)
	if e := os.WriteFile(file, []byte(base64.StdEncoding.EncodeToString(key)), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := readAdminSecret(file); e != nil {
		t.Fatal(e)
	}
	if e := os.Chmod(file, 0644); e != nil {
		t.Fatal(e)
	}
	if _, e := readAdminSecret(file); e == nil {
		t.Fatal("world-readable key")
	}
	if e := os.Chmod(file, 0600); e != nil {
		t.Fatal(e)
	}
	t.Setenv("ADMIN_ENABLED", "1")
	t.Setenv("APP_ENV", "production")
	t.Setenv("ADMIN_ORIGIN", "http://admin.example.test")
	t.Setenv("ADMIN_KEY_FILE", file)
	t.Setenv("ADMIN_ALLOWED_CIDRS", "127.0.0.1/32")
	if e := configureAdmin(a, nil, key, sms.TestSender{}); e == nil {
		t.Fatal("insecure production origin")
	}
	t.Setenv("ADMIN_ORIGIN", "https://admin.example.test")
	if e := configureAdmin(a, nil, key, sms.TestSender{}); e == nil {
		t.Fatal("auth/admin key reuse")
	}
	t.Setenv("ADMIN_ALLOWED_CIDRS", "0.0.0.0/0")
	if e := configureAdmin(a, nil, bytes.Repeat([]byte{44}, 32), sms.TestSender{}); e == nil {
		t.Fatal("Internet allowlist")
	}
	t.Setenv("ADMIN_ALLOWED_CIDRS", "127.0.0.1/32")
	t.Setenv("ADMIN_FRESH_MINUTES", "6")
	if e := configureAdmin(a, nil, bytes.Repeat([]byte{44}, 32), sms.TestSender{}); e == nil {
		t.Fatal("overlong stepup")
	}
}

func TestAdminBootstrapAndDatabaseProductionFiles(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("ADMIN_BOOTSTRAP_USERNAME", "initial")
	t.Setenv("ADMIN_BOOTSTRAP_PASSWORD", "isolated-fixture-password-9823")
	t.Setenv("ADMIN_BOOTSTRAP_TOTP_SECRET", "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ")
	if _, e := adminBootstrapConfig(); e == nil {
		t.Fatal("production accepted inline credentials")
	}
	t.Setenv("ADMIN_DATABASE_URL", "postgres://test.invalid/test")
	if _, _, e := adminDatabase(nil); e == nil {
		t.Fatal("production accepted inline database credential")
	}
	t.Setenv("ADMIN_DATABASE_URL", "")
	t.Setenv("APP_ENV", "test")
	in, e := adminBootstrapConfig()
	if e != nil || in.Username != "initial" {
		t.Fatal("local bootstrap", e)
	}
	t.Setenv("ADMIN_BOOTSTRAP_PASSWORD", "")
	if _, e = adminBootstrapConfig(); e == nil {
		t.Fatal("partial enrollment accepted")
	}
	t.Setenv("ADMIN_BOOTSTRAP_USERNAME", "")
	t.Setenv("ADMIN_BOOTSTRAP_TOTP_SECRET", "")
	t.Setenv("APP_ENV", "production")
	file := filepath.Join(t.TempDir(), "enrollment")
	if e = os.WriteFile(file, []byte(`{"username":"initial","password":"isolated-fixture-password-9823","name":"Test owner","totp_secret":"GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ","operator":"test-host","reason":"Approved private enrollment"}`), 0600); e != nil {
		t.Fatal(e)
	}
	t.Setenv("ADMIN_BOOTSTRAP_FILE", file)
	if _, e = adminBootstrapConfig(); e != nil {
		t.Fatal("private production enrollment", e)
	}
	if e = os.Chmod(file, 0644); e != nil {
		t.Fatal(e)
	}
	if _, e = adminBootstrapConfig(); e == nil {
		t.Fatal("public enrollment file accepted")
	}
}

func TestCommercialGatewayEstimateConfig(t *testing.T) {
	for _, tc := range []struct {
		raw   string
		valid bool
		known bool
	}{{"", true, false}, {"0", true, true}, {"125", true, true}, {"10000000000", true, true}, {"10000000001", false, false}, {"-1", false, false}, {"01", false, false}, {" 1", false, false}, {"0.1", false, false}} {
		v, e := commercialGatewayEstimate(tc.raw)
		if (e == nil) != tc.valid || (v != nil) != tc.known {
			t.Fatalf("%q %v %v", tc.raw, v, e)
		}
	}
}
