package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFCMDispatchParserDisabledInert(t *testing.T) {
	for _, flag := range []string{"", "0"} {
		for _, raw := range []string{"", "not-a-date", "2026-12-25T10:00:00Z"} {
			on, cutoff, err := parseFCMDispatch(flag, raw)
			if err != nil || on || !cutoff.IsZero() {
				t.Fatal("disabled configuration acquired dispatch cutoff")
			}
		}
	}
}

func TestFCMDispatchParserCanonicalUTC(t *testing.T) {
	for _, raw := range []string{"2026-12-25T10:00:00Z", "2026-12-25T00:00:01Z", "2030-01-01T00:00:00Z", "2028-02-29T23:59:59Z"} {
		on, cutoff, err := parseFCMDispatch("1", raw)
		if err != nil || !on || cutoff.IsZero() || cutoff.Location() != time.UTC || cutoff.Format(fcmCutoffFormat) != raw {
			t.Fatal("valid cutoff rejected")
		}
		restartOn, restartCutoff, err := parseFCMDispatch("1", raw)
		if err != nil || !restartOn || !restartCutoff.Equal(cutoff) {
			t.Fatal("cutoff drift across repeat parse")
		}
	}
}

func TestFCMDispatchParserRejectsAmbiguousAndMissing(t *testing.T) {
	for _, raw := range []string{
		"", "0", "2026-12-25", "2026-12-25T10:00:00",
		"2026-12-25T10:00:00+00:00", "2026-12-25T10:00:00+03:30",
		"2026-12-25T10:00:00z", "2026-12-25T10:00:00.0Z",
		"2026-12-25T10:00:00,01Z", "2026-12-25T10:00:00Z ",
		" 2026-12-25T10:00:00Z", "0001-01-01T00:00:00Z", "0000-01-01T00:00:00Z",
		"1970-01-01T00:00:00Z", "1969-12-31T23:59:59Z", "2026-02-29T00:00:00Z",
		"2026-12-25T24:00:00Z", "2026-12-25T10:00:60Z", "arbitrary-sensitive-sentinel",
	} {
		on, cutoff, err := parseFCMDispatch("1", raw)
		if err == nil || on || !cutoff.IsZero() || strings.Contains(err.Error(), "arbitrary-sensitive-sentinel") {
			t.Fatal("invalid cutoff allowed or raw value leaked")
		}
	}
	for _, flag := range []string{"1 ", " 1", "true", "yes", "2", "arbitrary-sensitive-sentinel"} {
		on, cutoff, err := parseFCMDispatch(flag, "2026-12-25T10:00:00Z")
		if err == nil || on || !cutoff.IsZero() || strings.Contains(err.Error(), "arbitrary-sensitive-sentinel") {
			t.Fatal("invalid flag allowed or raw value leaked")
		}
	}
}

// Only a locally generated throwaway key is used. NewFCM parses a key without
// network IO; this test never runs a worker or calls Send.
func TestFCMDispatchAcceptsExactCutoffWithSyntheticKey(t *testing.T) {
	notificationFCMFixtureEnv(t)
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal("synthetic private key generation failed")
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal("synthetic private key serialization failed")
	}
	raw, err := json.Marshal(map[string]string{
		"type": "service_account", "project_id": "vaghty-fixture",
		"private_key_id": "synthetic-only", "client_email": "fixture@vaghty-fixture.iam.gserviceaccount.com",
		"token_uri": "https://oauth2.googleapis.com/token", "private_key": string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})),
	})
	if err != nil {
		t.Fatal("synthetic credential serialization failed")
	}
	path := filepath.Join(t.TempDir(), "synthetic-key.json")
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal("synthetic fixture file write failed")
	}
	t.Setenv("FCM_PUSH_ENABLED", "1")
	t.Setenv("FCM_SERVICE_ACCOUNT_FILE", path)
	const cutoffRaw = "2026-12-25T10:00:00Z"
	t.Setenv("FCM_PUSH_NOT_BEFORE_UTC", cutoffRaw)
	auth, err := authConfig(nil)
	if err != nil || auth == nil || auth.Push == nil {
		t.Fatal("enabled synthetic config did not initialize sender")
	}
	if auth.Push.NotBefore.IsZero() || auth.Push.NotBefore.Format(fcmCutoffFormat) != cutoffRaw {
		t.Fatal("actual push store did not receive exact cutoff")
	}
}
