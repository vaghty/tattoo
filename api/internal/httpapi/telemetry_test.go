package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestTelemetryRedactsRequestAndPreservesStreaming(t *testing.T) {
	captureRequests(t)
	previous := otel.GetTracerProvider()
	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSampler(sdktrace.AlwaysSample()), sdktrace.WithSpanProcessor(recorder))
	otel.SetTracerProvider(provider)
	t.Cleanup(func() { otel.SetTracerProvider(previous) })
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/resources/{id}", func(w http.ResponseWriter, r *http.Request) {
		if err := http.NewResponseController(w).Flush(); err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte("private-body"))
	})
	request := httptest.NewRequest("GET", "/v1/resources/private-resource?token=private-token", nil)
	request.Header.Set("Authorization", "Bearer private-authorization")
	request.Header.Set("Cookie", "session=private-cookie")
	// A supplied sampling decision must not force a trusted remote parent.
	request.Header.Set("traceparent", "00-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa-bbbbbbbbbbbbbbbb-01")
	result := httptest.NewRecorder()
	Middleware(mux).ServeHTTP(result, request)
	spans := recorder.Ended()
	if result.Code != 200 || !result.Flushed || len(spans) != 1 {
		t.Fatalf("response/spans: %d %v %d", result.Code, result.Flushed, len(spans))
	}
	span := spans[0]
	if span.Name() != "GET /v1/resources/{id}" || span.Parent().IsValid() {
		t.Fatalf("unbounded name or untrusted parent: %s", span.Name())
	}
	raw, _ := json.Marshal(span.Attributes())
	if strings.Contains(string(raw), "private-") || strings.Contains(string(raw), "token") {
		t.Fatalf("PII entered span: %s", raw)
	}
}
