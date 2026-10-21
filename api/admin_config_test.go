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
