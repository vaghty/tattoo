package main

import (
	"context"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestReadiness(t *testing.T) {
	for _, healthy := range []bool{true, false} {
		handler := routes(func(context.Context) error {
			if healthy {
				return nil
			}
			return errors.New("private connection details")
		}, t.TempDir())
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest("GET", "/v1/ready", nil))
		expected := 200
		if !healthy {
			expected = 503
		}
		if response.Code != expected {
			t.Fatalf("got %d, want %d", response.Code, expected)
		}
		if response.Body.String() != "{\"status\":\"ready\"}\n" && response.Body.String() != "{\"status\":\"unavailable\"}\n" {
			t.Fatal("unexpected public response")
		}
	}
}

func TestStaticAndAPIRouting(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "index.html"), []byte("home"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "fonts"), 0700); err != nil {
		t.Fatal(err)
	}
	handler := routes(func(context.Context) error { return errors.New("offline") }, root)
	for _, test := range []struct {
		path   string
		status int
	}{{"/", 200}, {"/fonts/", 404}, {"/.env", 404}, {"/missing", 404}, {"/v1/missing", 404}, {"/v1/health", 200}} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest("GET", test.path, nil))
		if response.Code != test.status {
			t.Errorf("%s: got %d, want %d", test.path, response.Code, test.status)
		}
	}
}
