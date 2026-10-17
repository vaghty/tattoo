package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"vaghty.com/barbers/internal/httpapi"
	"vaghty.com/barbers/internal/readcache"
	"vaghty.com/barbers/migrations"
)

func TestReadinessKeepsReplicaAvailableDuringCacheLoss(t *testing.T) {
	checks := readinessChecks{
		database: func(context.Context) error { return nil },
		schema:   func(context.Context) error { return nil },
		cache:    func(context.Context) error { return errors.New("redis://secret@private-host") },
	}
	handler := routesWithReadiness(checks.check, t.TempDir())
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest("GET", "/v1/ready", nil))
	if response.Code != 200 {
		t.Fatalf("cache loss removed a database-ready replica: got %d body %s", response.Code, response.Body.String())
	}
	var status readinessStatus
	if err := json.Unmarshal(response.Body.Bytes(), &status); err != nil {
		t.Fatal(err)
	}
	if status.Status != "ready" || status.Cache != "degraded" || status.Database != "ready" || status.Schema != "ready" {
		t.Fatalf("unexpected readiness: %+v", status)
	}
}

func TestRuntimeReadinessDependencyFailuresAndLiveness(t *testing.T) {
	for _, test := range []struct {
		name, database, schema, cache string
		code                          int
	}{
		{"healthy", "ready", "ready", "ready", 200},
		{"database unavailable", "unavailable", "unchecked", "ready", 503},
		{"schema unavailable", "ready", "unavailable", "ready", 503},
		{"cache degraded", "ready", "ready", "degraded", 200},
	} {
		t.Run(test.name, func(t *testing.T) {
			calls, schemaCalls := 0, 0
			checks := readinessChecks{
				database: func(context.Context) error {
					calls++
					if test.database != "ready" {
						return errors.New("postgres://operator:private@db-internal")
					}
					return nil
				},
				schema: func(context.Context) error {
					schemaCalls++
					if test.schema == "unavailable" {
						return errors.New("private migration detail")
					}
					return nil
				},
				cache: func(ctx context.Context) error {
					deadline, ok := ctx.Deadline()
					if !ok || time.Until(deadline) > 75*time.Millisecond {
						t.Error("cache probe has no short deadline")
					}
					if test.cache == "degraded" {
						return errors.New("redis://private@cache-internal")
					}
					return nil
				},
				workers: func() map[string]string {
					return map[string]string{"jobs": "running", "money": "disabled", "campaign": "stopped"}
				},
			}
			handler := routesWithReadiness(checks.check, t.TempDir())
			live := httptest.NewRecorder()
			handler.ServeHTTP(live, httptest.NewRequest("GET", "/v1/health", nil))
			if live.Code != 200 || live.Body.String() != "{\"status\":\"ok\"}\n" || calls != 0 {
				t.Fatal("liveness depends on dependencies")
			}
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest("GET", "/v1/ready", nil))
			var body map[string]any
			if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			expectedStatus := "ready"
			if test.code != 200 {
				expectedStatus = "unavailable"
			}
			if response.Code != test.code || body["status"] != expectedStatus || body["database"] != test.database || body["schema"] != test.schema || body["cache"] != test.cache {
				t.Fatalf("unexpected readiness: %d %v", response.Code, body)
			}
			if len(body) != 5 || len(body["workers"].(map[string]any)) != 3 || response.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("health exposed unexpected fields or is cacheable: %v", body)
			}
			if test.schema == "unchecked" && schemaCalls != 0 {
				t.Fatal("schema was checked despite database failure")
			}
		})
	}
}

func TestWorkerHealthReportsLifecycleOnly(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	workers := &workerHealth{}
	launchWorker(ctx, &workers.money, false, func(context.Context) { t.Error("disabled worker ran") })
	launchWorker(ctx, &workers.jobs, true, func(ctx context.Context) { <-ctx.Done() })
	if status := workers.status(); status["jobs"] != "running" || status["money"] != "disabled" || status["campaign"] != "disabled" {
		t.Fatal(status)
	}
	cancel()
	deadline := time.After(time.Second)
	for workers.status()["jobs"] != "stopped" {
		select {
		case <-deadline:
			t.Fatal("worker exit not reported")
		case <-time.After(time.Millisecond):
		}
	}
}

func TestRuntimeReadinessPostgresLifecycle(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("real Postgres needs TEST_DATABASE_URL")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := migrations.Apply(ctx, db); err != nil {
		t.Fatal(err)
	}
	checks := readinessChecks{
		database: db.Ping,
		schema:   func(ctx context.Context) error { return migrations.Check(ctx, db) },
		cache:    func(context.Context) error { return errors.New("cache outage fixture") },
	}
	assertReadiness := func(wantCode int, database, schema string) {
		t.Helper()
		response := httptest.NewRecorder()
		routesWithReadiness(checks.check, t.TempDir()).ServeHTTP(response, httptest.NewRequest("GET", "/v1/ready", nil))
		var body readinessStatus
		if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if response.Code != wantCode || body.Database != database || body.Schema != schema || body.Cache != "degraded" {
			t.Fatalf("unexpected real-DB readiness: %d %+v", response.Code, body)
		}
	}
	assertReadiness(200, "ready", "ready")
	// An isolated search path hides the migration manifest without modifying any
	// applied checksum, shared table, or schema in the disposable fixture.
	missingConfig := db.Config()
	missingConfig.ConnConfig.RuntimeParams["search_path"] = "pg_catalog"
	missingSchema, err := pgxpool.NewWithConfig(ctx, missingConfig)
	if err != nil {
		t.Fatal(err)
	}
	defer missingSchema.Close()
	checks.schema = func(ctx context.Context) error { return migrations.Check(ctx, missingSchema) }
	assertReadiness(503, "ready", "unavailable")
	checks.schema = func(ctx context.Context) error { return migrations.Check(ctx, db) }
	assertReadiness(200, "ready", "ready")
	db.Close()
	assertReadiness(503, "unavailable", "unchecked")
}

type unavailableReadCache struct{}

func (unavailableReadCache) Get(context.Context, string) *redis.StringCmd {
	return redis.NewStringResult("", errors.New("cache unavailable"))
}

func (unavailableReadCache) Set(context.Context, string, interface{}, time.Duration) *redis.StatusCmd {
	return redis.NewStatusResult("", errors.New("cache unavailable"))
}

func TestCacheLossRetainsHTTPAdmissionAndRecovers(t *testing.T) {
	cache := &readcache.Cache{Backend: unavailableReadCache{}}
	entered, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	releaseWork := func() { releaseOnce.Do(func() { close(release) }) }
	defer func() { releaseWork(); <-done }()
	loads := 0
	handler := httpapi.Budget(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/health" {
			w.WriteHeader(200)
			return
		}
		_, err := cache.Load(r.Context(), "provider:1:rev:1", time.Second, func(ctx context.Context) ([]byte, error) {
			loads++
			if loads > 1 {
				return []byte("another fresh database read"), nil
			}
			close(entered)
			select {
			case <-release:
				return []byte("fresh database read"), nil
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		})
		if err != nil {
			w.WriteHeader(503)
			return
		}
		w.WriteHeader(200)
	}), 1, 1)
	first := httptest.NewRecorder()
	go func() {
		defer close(done)
		handler.ServeHTTP(first, httptest.NewRequest("GET", "/v1/provider/home", nil))
	}()
	<-entered
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest("GET", "/v1/provider/home", nil))
	if response.Code != 503 || response.Header().Get("Retry-After") != "1" || loads != 1 {
		t.Fatal("cache fallback bypassed HTTP admission", response.Code, loads)
	}
	live := httptest.NewRecorder()
	handler.ServeHTTP(live, httptest.NewRequest("GET", "/v1/health", nil))
	if live.Code != 200 {
		t.Fatal("overload removed process liveness")
	}
	releaseWork()
	<-done
	if first.Code != 200 {
		t.Fatal("admitted cache fallback did not complete", first.Code)
	}
	recovered := httptest.NewRecorder()
	handler.ServeHTTP(recovered, httptest.NewRequest("GET", "/v1/provider/home", nil))
	if recovered.Code != 200 || loads != 2 {
		t.Fatal("request admission did not recover", recovered.Code, loads)
	}
}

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
