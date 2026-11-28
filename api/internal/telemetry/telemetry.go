// Package telemetry exports bounded, privacy-safe HTTP signals via OTLP.
package telemetry

import (
	"context"
	"errors"
	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	"log/slog"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

var duration, _ = otel.Meter("vaghty.http").Float64Histogram("http.server.request.duration", metric.WithUnit("s"), metric.WithExplicitBucketBoundaries(.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10, 30))

// Setup is optional. A collector outage never gates database readiness or HTTP.
func Setup(ctx context.Context, service string) (func(context.Context) error, error) {
	if os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") == "" {
		return func(context.Context) error { return nil }, nil
	}
	ratio := 0.05
	if raw := os.Getenv("OTEL_TRACES_SAMPLER_ARG"); raw != "" {
		n, err := strconv.ParseFloat(raw, 64)
		if err != nil || n < 0 || n > 1 {
			return nil, errors.New("invalid telemetry sample ratio")
		}
		ratio = n
	}
	res, err := resource.New(ctx, resource.WithFromEnv(), resource.WithAttributes(attribute.String("service.name", service)))
	if err != nil {
		return nil, err
	}
	traces, err := otlptracehttp.New(ctx, otlptracehttp.WithTimeout(2*time.Second))
	if err != nil {
		return nil, err
	}
	tp := sdktrace.NewTracerProvider(sdktrace.WithResource(res), sdktrace.WithSampler(sdktrace.ParentBased(sdktrace.TraceIDRatioBased(ratio))), sdktrace.WithBatcher(traces, sdktrace.WithMaxQueueSize(512), sdktrace.WithMaxExportBatchSize(128), sdktrace.WithBatchTimeout(5*time.Second), sdktrace.WithExportTimeout(2*time.Second)))
	metrics, err := otlpmetrichttp.New(ctx, otlpmetrichttp.WithTimeout(2*time.Second))
	if err != nil {
		_ = tp.Shutdown(ctx)
		return nil, err
	}
	mp := sdkmetric.NewMeterProvider(sdkmetric.WithResource(res), sdkmetric.WithReader(sdkmetric.NewPeriodicReader(metrics, sdkmetric.WithInterval(15*time.Second), sdkmetric.WithTimeout(2*time.Second))))
	logs, err := otlploghttp.New(ctx, otlploghttp.WithTimeout(2*time.Second))
	if err != nil {
		_ = mp.Shutdown(ctx)
		_ = tp.Shutdown(ctx)
		return nil, err
	}
	lp := sdklog.NewLoggerProvider(sdklog.WithResource(res), sdklog.WithProcessor(sdklog.NewBatchProcessor(logs, sdklog.WithMaxQueueSize(512), sdklog.WithExportMaxBatchSize(128), sdklog.WithExportInterval(5*time.Second), sdklog.WithExportTimeout(2*time.Second))))
	slog.SetDefault(slog.New(fanout{slog.NewJSONHandler(os.Stdout, nil), otelslog.NewHandler(service, otelslog.WithLoggerProvider(lp))}))
	otel.SetTracerProvider(tp)
	otel.SetMeterProvider(mp)
	otel.SetTextMapPropagator(propagation.TraceContext{})
	meter := otel.Meter("vaghty.runtime")
	heap, _ := meter.Int64ObservableGauge("go.memory.heap", metric.WithUnit("By"))
	goroutines, _ := meter.Int64ObservableGauge("go.goroutines")
	_, _ = meter.RegisterCallback(func(ctx context.Context, o metric.Observer) error {
		var memory runtime.MemStats
		runtime.ReadMemStats(&memory)
		o.ObserveInt64(heap, int64(memory.HeapAlloc))
		o.ObserveInt64(goroutines, int64(runtime.NumGoroutine()))
		return nil
	}, heap, goroutines)
	return func(ctx context.Context) error {
		return errors.Join(lp.Shutdown(ctx), mp.Shutdown(ctx), tp.Shutdown(ctx))
	}, nil
}

func Start(ctx context.Context) (context.Context, trace.Span) {
	// Do not accept client sampling decisions or attach raw URLs/headers/IDs.
	return otel.Tracer("vaghty.http").Start(ctx, "HTTP", trace.WithSpanKind(trace.SpanKindServer))
}
func Finish(ctx context.Context, span trace.Span, method, route string, status int, elapsed time.Duration) {
	attrs := []attribute.KeyValue{attribute.String("http.request.method", method), attribute.String("http.route", route), attribute.Int("http.response.status_code", status)}
	span.SetName(route)
	span.SetAttributes(attrs...)
	if status >= http.StatusInternalServerError {
		span.SetStatus(codes.Error, "server error")
	}
	duration.Record(ctx, elapsed.Seconds(), metric.WithAttributes(attrs...))
	span.End()
}

// Keep local Docker logs available when the collector is unavailable.
type fanout struct{ local, remote slog.Handler }

func (h fanout) Enabled(ctx context.Context, l slog.Level) bool {
	return h.local.Enabled(ctx, l) || h.remote.Enabled(ctx, l)
}
func (h fanout) Handle(ctx context.Context, r slog.Record) error {
	var a, b error
	if h.local.Enabled(ctx, r.Level) {
		a = h.local.Handle(ctx, r.Clone())
	}
	if h.remote.Enabled(ctx, r.Level) {
		b = h.remote.Handle(ctx, r.Clone())
	}
	return errors.Join(a, b)
}
func (h fanout) WithAttrs(a []slog.Attr) slog.Handler {
	return fanout{h.local.WithAttrs(a), h.remote.WithAttrs(a)}
}
func (h fanout) WithGroup(g string) slog.Handler {
	return fanout{h.local.WithGroup(g), h.remote.WithGroup(g)}
}
