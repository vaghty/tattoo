package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type lifecycleServer struct {
	listen   func() error
	shutdown func(context.Context) error
	close    func() error
}

func TestRuntimeWorkerRoles(t *testing.T) {
	for _, tc := range []struct {
		role, setting string
		workers, fail bool
	}{
		{"", "", true, false},
		{"", "0", false, false},
		{"serve", "", false, false},
		{"serve", "1", false, true},
		{"worker", "", true, false},
		{"worker", "0", false, true},
	} {
		t.Run(tc.role+"/"+tc.setting, func(t *testing.T) {
			t.Setenv("APP_WORKERS_ENABLED", tc.setting)
			workers, err := runtimeWorkers(tc.role)
			if workers != tc.workers || (err != nil) != tc.fail {
				t.Fatalf("unexpected worker mode: enabled=%t, error=%v", workers, err)
			}
		})
	}
}

func TestWorkerOnlyRuntimeDrainsWithoutListener(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	runtime := newWorkerRuntime(ctx)
	workerStopped := make(chan struct{})
	runtime.start(&runtime.health.jobs, true, func(claims, _ context.Context) {
		<-claims.Done()
		close(workerStopped)
	})
	cancel()
	err := serveRuntime(ctx, nil, runtime, func() {
		select {
		case <-workerStopped:
		default:
			t.Error("resources closed before worker drained")
		}
	}, defaultShutdownBudgets)
	if err != nil {
		t.Fatal(err)
	}
}

func TestWorkerDrainDeadlineCancelsAttemptBeforeResourceClose(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	runtime := newWorkerRuntime(ctx)
	started := make(chan struct{})
	runtime.start(&runtime.health.money, true, func(_ context.Context, attempt context.Context) {
		close(started)
		<-attempt.Done()
	})
	<-started
	cancel()
	var closed atomic.Bool
	err := serveRuntime(ctx, lifecycleServer{listen: func() error { return http.ErrServerClosed }}, runtime, func() {
		if runtime.health.status()["money"] != "stopped" {
			t.Error("pool closed while cancelled attempt still owns its session")
		}
		closed.Store(true)
	}, shutdownBudgets{http: 20 * time.Millisecond, workers: 30 * time.Millisecond, cleanup: 100 * time.Millisecond})
	if !errors.Is(err, errWorkerDrain) || !closed.Load() {
		t.Fatalf("deadline did not cancel/join and close safely: %v closed=%t", err, closed.Load())
	}
}

func TestUncooperativeWorkerDoesNotEnterPoolClose(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	runtime := newWorkerRuntime(ctx)
	started, release := make(chan struct{}), make(chan struct{})
	runtime.start(&runtime.health.jobs, true, func(context.Context, context.Context) { close(started); <-release })
	<-started
	defer func() { close(release); <-runtime.done[0] }()
	cancel()
	var closed atomic.Bool
	start := time.Now()
	err := serveRuntime(ctx, lifecycleServer{listen: func() error { return http.ErrServerClosed }}, runtime, func() { closed.Store(true) }, shutdownBudgets{http: 10 * time.Millisecond, workers: 20 * time.Millisecond, cleanup: 20 * time.Millisecond})
	if !errors.Is(err, errWorkerDrain) || !errors.Is(err, errRuntimeCleanup) || closed.Load() || time.Since(start) > time.Second {
		t.Fatalf("uncooperative owner caused unsafe or unbounded close: %v closed=%t", err, closed.Load())
	}
}

func TestHTTPShutdownDeadlineForcesCloseAndSkipsPool(t *testing.T) {
	listenError := errors.New("synthetic listener failure")
	runtime := newWorkerRuntime(context.Background())
	release := make(chan struct{})
	defer close(release)
	var forced, poolClosed atomic.Bool
	server := lifecycleServer{
		listen:   func() error { return listenError },
		shutdown: func(context.Context) error { <-release; return nil },
		close:    func() error { forced.Store(true); return nil },
	}
	start := time.Now()
	err := serveRuntime(context.Background(), server, runtime, func() { poolClosed.Store(true) }, shutdownBudgets{http: 20 * time.Millisecond, workers: 50 * time.Millisecond, cleanup: 20 * time.Millisecond})
	if !errors.Is(err, context.DeadlineExceeded) || !errors.Is(err, listenError) || !forced.Load() || poolClosed.Load() || time.Since(start) > time.Second {
		t.Fatalf("HTTP deadline did not bound/force close: %v force=%t pool=%t", err, forced.Load(), poolClosed.Load())
	}
}

func TestResourceCleanupHasOneFiniteAttempt(t *testing.T) {
	runtime := newWorkerRuntime(context.Background())
	release := make(chan struct{})
	defer close(release)
	var closes atomic.Int32
	start := time.Now()
	err := serveRuntime(context.Background(), lifecycleServer{listen: func() error { return http.ErrServerClosed }}, runtime, func() { closes.Add(1); <-release }, shutdownBudgets{http: 10 * time.Millisecond, workers: 20 * time.Millisecond, cleanup: 20 * time.Millisecond})
	if !errors.Is(err, errRuntimeCleanup) || closes.Load() != 1 || time.Since(start) > time.Second {
		t.Fatalf("cleanup was unbounded or repeated: %v calls=%d", err, closes.Load())
	}
}

func TestHTTPDrainCancelsStreamAndFinishesOrdinaryRequest(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	runtime := newWorkerRuntime(ctx)
	streamStarted, streamEnded := make(chan struct{}), make(chan struct{})
	ordinaryStarted, finishOrdinary := make(chan struct{}), make(chan struct{})
	var finishOnce sync.Once
	var active atomic.Int32
	var ordinaryCancelled atomic.Bool
	handler := withStreamLifecycle(runtime.claims, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		active.Add(1)
		defer active.Add(-1)
		if r.URL.Path == "/v1/provider/notifications/stream" {
			w.WriteHeader(200)
			w.(http.Flusher).Flush()
			close(streamStarted)
			<-r.Context().Done()
			close(streamEnded)
			return
		}
		close(ordinaryStarted)
		select {
		case <-finishOrdinary:
		case <-r.Context().Done():
			ordinaryCancelled.Store(true)
		}
		w.WriteHeader(204)
	}))
	server := httptest.NewServer(handler) // Ephemeral test listener, never the app.
	t.Cleanup(func() { cancel(); finishOnce.Do(func() { close(finishOrdinary) }); server.Close() })
	client := server.Client()
	client.Timeout = 2 * time.Second
	clientDone := make(chan error, 2)
	for _, path := range []string{"/v1/provider/notifications/stream", "/v1/provider/home"} {
		go func() {
			response, err := client.Get(server.URL + path)
			if err == nil {
				_, err = io.Copy(io.Discard, response.Body)
				response.Body.Close()
			}
			clientDone <- err
		}()
	}
	<-streamStarted
	<-ordinaryStarted
	var closed atomic.Bool
	result := make(chan error, 1)
	go func() {
		result <- serveRuntime(ctx, lifecycleServer{
			listen:   func() error { <-runtime.claims.Done(); return http.ErrServerClosed },
			shutdown: server.Config.Shutdown, close: server.Config.Close,
		}, runtime, func() {
			if active.Load() != 0 {
				t.Error("pool closed before HTTP handlers completed")
			}
			closed.Store(true)
		}, shutdownBudgets{http: time.Second, workers: time.Second, cleanup: 100 * time.Millisecond})
	}()
	cancel()
	select {
	case <-streamEnded:
	case <-time.After(time.Second):
		t.Fatal("shutdown did not cancel the live stream")
	}
	if closed.Load() || ordinaryCancelled.Load() {
		t.Fatal("ordinary request lost its graceful completion opportunity")
	}
	finishOnce.Do(func() { close(finishOrdinary) })
	if err := <-result; err != nil || !closed.Load() || ordinaryCancelled.Load() {
		t.Fatalf("HTTP drain failed: %v closed=%t", err, closed.Load())
	}
	for range 2 {
		if err := <-clientDone; err != nil {
			t.Fatal(err)
		}
	}
}

func TestDrainingReadinessPreservesProcessAndWorkerSignals(t *testing.T) {
	checks := readinessChecks{
		database: func(context.Context) error { return nil },
		schema:   func(context.Context) error { return nil },
		cache:    func(context.Context) error { return nil },
		workers: func() map[string]string {
			return map[string]string{"jobs": "running", "money": "disabled", "campaign": "stopped"}
		},
		draining: func() bool { return true },
	}
	handler := routesWithReadiness(checks.check, t.TempDir())
	ready, live := httptest.NewRecorder(), httptest.NewRecorder()
	handler.ServeHTTP(ready, httptest.NewRequest("GET", "/v1/ready", nil))
	handler.ServeHTTP(live, httptest.NewRequest("GET", "/v1/health", nil))
	if ready.Code != 503 || live.Code != 200 || checks.check(context.Background()).Workers["jobs"] != "running" || live.Body.String() != "{\"status\":\"ok\"}\n" {
		t.Fatal("drain confused process liveness, readiness or worker lifecycle", ready.Code, live.Code)
	}
}

func (s lifecycleServer) ListenAndServe() error { return s.listen() }
func (s lifecycleServer) Shutdown(ctx context.Context) error {
	if s.shutdown != nil {
		return s.shutdown(ctx)
	}
	return nil
}
func (s lifecycleServer) Close() error {
	if s.close != nil {
		return s.close()
	}
	return nil
}

func TestListenerFailureDrainsAdmittedWorkerBeforeResources(t *testing.T) {
	runtime := newWorkerRuntime(context.Background())
	started, claimsStopped, finish := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var finishOnce sync.Once
	var cancelledEarly atomic.Bool
	runtime.start(&runtime.health.jobs, true, func(claims, attempts context.Context) {
		close(started)
		<-claims.Done()
		close(claimsStopped)
		select {
		case <-finish:
		case <-attempts.Done():
			cancelledEarly.Store(true)
		}
	})
	t.Cleanup(func() {
		runtime.stopClaims()
		finishOnce.Do(func() { close(finish) })
		runtime.cancelAttempts()
		select {
		case <-runtime.done[0]:
		case <-time.After(time.Second):
			t.Error("test worker leaked")
		}
	})
	listenError := errors.New("synthetic listener failure")
	server := lifecycleServer{listen: func() error { <-started; return listenError }}
	var closed, closedEarly atomic.Bool
	result := make(chan error, 1)
	go func() {
		result <- serveRuntime(context.Background(), server, runtime, func() {
			closed.Store(true)
			if runtime.health.status()["jobs"] != "stopped" {
				closedEarly.Store(true)
			}
		}, shutdownBudgets{http: 50 * time.Millisecond, workers: time.Second, cleanup: 50 * time.Millisecond})
	}()
	select {
	case <-claimsStopped:
	case err := <-result:
		t.Fatalf("listener failure returned without stopping/joining its admitted worker: %v; resource closed=%t", err, closed.Load())
	case <-time.After(time.Second):
		t.Fatal("listener failure did not stop claims")
	}
	if cancelledEarly.Load() || runtime.attempts.Err() != nil {
		t.Fatal("stopping claims cancelled an admitted attempt before drain")
	}
	finishOnce.Do(func() { close(finish) })
	if err := <-result; !errors.Is(err, listenError) {
		t.Fatal("listener failure was lost", err)
	}
	if !closed.Load() || closedEarly.Load() {
		t.Fatal("resources closed before worker ownership ended")
	}
}
