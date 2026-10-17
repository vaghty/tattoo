package main

import (
	"strings"
	"testing"
)

func TestHTTPBudgetConfiguration(t *testing.T) {
	for _, test := range []struct {
		name, requests, streams   string
		wantRequests, wantStreams int
	}{
		{"defaults", "", "", 64, 128},
		{"minimum", "1", "1", 1, 1},
		{"maximum", "1024", "2048", 1024, 2048},
		{"configured", "48", "96", 48, 96},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("HTTP_MAX_REQUESTS", test.requests)
			t.Setenv("HTTP_MAX_STREAMS", test.streams)
			requests, streams, err := httpBudgetConfig()
			if err != nil || requests != test.wantRequests || streams != test.wantStreams {
				t.Fatalf("got %d/%d, %v", requests, streams, err)
			}
		})
	}
	for _, name := range []string{"HTTP_MAX_REQUESTS", "HTTP_MAX_STREAMS"} {
		for _, invalid := range []string{"0", "-1", "1.5", "private-value", "2049"} {
			t.Run(name+"/"+invalid, func(t *testing.T) {
				t.Setenv("HTTP_MAX_REQUESTS", "64")
				t.Setenv("HTTP_MAX_STREAMS", "128")
				t.Setenv(name, invalid)
				_, _, err := httpBudgetConfig()
				if err == nil || err.Error() != "invalid "+name {
					t.Fatalf("bad budget should fail without echoing value: %v", err)
				}
			})
		}
	}
}

func TestDatabasePoolConfigurationBounds(t *testing.T) {
	for _, value := range []string{"", "1", "2", "128", "0", "129", "-1", "private-value"} {
		t.Run(value, func(t *testing.T) {
			t.Setenv("DB_POOL_MAX_CONNS", value)
			config, err := databaseConfig("postgres://fixture@localhost/fixture", true)
			valid := value == "" || value == "2" || value == "128"
			if !valid {
				if err == nil || strings.Contains(err.Error(), value) {
					t.Fatalf("invalid pool limit was accepted or echoed: %v", err)
				}
				return
			}
			if err != nil || config.MaxConns < 1 || config.MaxConns > 128 || (value == "" && config.MaxConns != 16) {
				t.Fatalf("unexpected pool config: %v, %v", config, err)
			}
		})
	}
}

func TestMigrationOnlyAllowsPoolOne(t *testing.T) {
	t.Setenv("DB_POOL_MAX_CONNS", "1")
	config, err := databaseConfig("postgres://fixture@localhost/fixture", false)
	if err != nil || config.MaxConns != 1 {
		t.Fatalf("migration-only pool rejected: %v %v", config, err)
	}
	if _, err := databaseConfig("postgres://fixture@localhost/fixture", true); err == nil {
		t.Fatal("Process-capable mode accepted pool one")
	}
}
