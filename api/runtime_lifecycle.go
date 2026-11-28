package main

import (
	"context"
	"errors"
	"net/http"
	"sync/atomic"
	"time"
)

type runtimeServer interface {
	ListenAndServe() error
	Shutdown(context.Context) error
	Close() error
}

type shutdownBudgets struct {
	http, workers, cleanup time.Duration
}

var defaultShutdownBudgets = shutdownBudgets{http: 10 * time.Second, workers: 30 * time.Second, cleanup: time.Second}

type workerRuntime struct {
	claims, attempts           context.Context
	stopClaims, cancelAttempts context.CancelFunc
	health                     workerHealth
	done                       []<-chan struct{}
	draining                   atomic.Bool
}

func newWorkerRuntime(parent context.Context) *workerRuntime {
	claims, stopClaims := context.WithCancel(parent)
	attempts, cancelAttempts := context.WithCancel(context.WithoutCancel(parent))
	return &workerRuntime{claims: claims, attempts: attempts, stopClaims: stopClaims, cancelAttempts: cancelAttempts}
}

func (runtime *workerRuntime) start(state *atomic.Uint32, enabled bool, run func(context.Context, context.Context)) {
	runtime.done = append(runtime.done, launchWorker(runtime.claims, state, enabled, func(claims context.Context) { run(claims, runtime.attempts) }))
}

var errWorkerDrain = errors.New("worker drain deadline exceeded")
var errRuntimeCleanup = errors.New("runtime cleanup deadline exceeded")

func waitWorkers(ctx context.Context, done []<-chan struct{}) error {
	for _, worker := range done {
		select {
		case <-worker:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}

// boundedCall also bounds callbacks that refuse cancellation. On failure the
// process must exit nonzero; it must not defer a second unbounded pool.Close.
func boundedCall(ctx context.Context, call func() error) error {
	result := make(chan error, 1)
	go func() { result <- call() }()
	select {
	case err := <-result:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Both signal and listener failure stop claims and drain already admitted work.
// HTTP and workers drain concurrently; the final cleanup shares one deadline.
func serveRuntime(ctx context.Context, server runtimeServer, runtime *workerRuntime, closeResources func(), budgets shutdownBudgets) error {
	var listenerResult <-chan error
	if server != nil {
		result := make(chan error, 1)
		listenerResult = result
		go func() { result <- server.ListenAndServe() }()
	}
	var listenError error
	select {
	case err := <-listenerResult:
		if !errors.Is(err, http.ErrServerClosed) {
			listenError = err
		}
	case <-ctx.Done():
	}
	runtime.draining.Store(true)
	runtime.stopClaims()
	httpDone := make(chan error, 1)
	if server == nil {
		close(httpDone)
	} else {
		go func() {
			shutdown, cancel := context.WithTimeout(context.Background(), budgets.http)
			err := boundedCall(shutdown, func() error { return server.Shutdown(shutdown) })
			cancel()
			if err != nil {
				cleanup, cancelCleanup := context.WithTimeout(context.Background(), budgets.cleanup)
				err = errors.Join(err, boundedCall(cleanup, server.Close))
				cancelCleanup()
			}
			httpDone <- err
		}()
	}
	drain, cancelDrain := context.WithTimeout(context.Background(), budgets.workers)
	workerError := waitWorkers(drain, runtime.done)
	cancelDrain()
	// Claims stop immediately, attempts are cancelled only after their drain
	// barrier completes or expires. Original per-attempt deadlines still apply.
	runtime.cancelAttempts()
	httpError := <-httpDone
	cleanup, cancelCleanup := context.WithTimeout(context.Background(), budgets.cleanup)
	defer cancelCleanup()
	if workerError != nil {
		workerError = errWorkerDrain
		if waitWorkers(cleanup, runtime.done) != nil {
			return errors.Join(listenError, workerError, httpError, errRuntimeCleanup)
		}
	}
	if httpError != nil {
		// A forced HTTP close does not certify handler completion. Leave the
		// pool to process exit instead of closing it under unknown ownership.
		return errors.Join(listenError, workerError, httpError)
	}
	cleanupError := boundedCall(cleanup, func() error { closeResources(); return nil })
	if cleanupError != nil {
		cleanupError = errRuntimeCleanup
	}
	return errors.Join(listenError, workerError, cleanupError)
}

// Shutdown cancels streams while ordinary admitted requests keep their request
// contexts and the HTTP grace period. The normal server's Shutdown joins them.
func withStreamLifecycle(stop context.Context, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/provider/notifications/stream" && r.URL.Path != "/v1/customer/notifications/stream" {
			next.ServeHTTP(w, r)
			return
		}
		ctx, cancel := context.WithCancel(r.Context())
		cancelOnStop := context.AfterFunc(stop, cancel)
		defer cancelOnStop()
		defer cancel()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
