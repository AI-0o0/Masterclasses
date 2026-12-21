package observability

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestMiddlewareRecordsRequestMetricsLogAndSpan(t *testing.T) {
	var logs bytes.Buffer
	exporter := tracetest.NewInMemoryExporter()
	provider := trace.NewTracerProvider(trace.WithSyncer(exporter))
	t.Cleanup(func() { _ = provider.Shutdown(context.Background()) })
	bundle := New(slog.New(slog.NewJSONHandler(&logs, nil)), provider.Tracer("test"))
	mux := http.NewServeMux()
	mux.Handle("POST /v1/notes/{id}", bundle.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if RequestID(r.Context()) == "" {
			t.Error("request ID missing from context")
		}
		w.WriteHeader(http.StatusCreated)
	})))
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/v1/notes/42", nil))
	if response.Code != http.StatusCreated || response.Header().Get("X-Request-ID") == "" {
		t.Fatalf("response = %d, request ID %q", response.Code, response.Header().Get("X-Request-ID"))
	}
	metrics := httptest.NewRecorder()
	bundle.MetricsHandler().ServeHTTP(metrics, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	wantMetric := "notes_http_requests_total{code=\"201\",method=\"POST\",route=\"POST /v1/notes/{id}\"} 1"
	if !strings.Contains(metrics.Body.String(), wantMetric) {
		t.Fatalf("bounded route metric missing: %s", metrics.Body.String())
	}
	if strings.Contains(metrics.Body.String(), "route=\"POST /v1/notes/42\"") {
		t.Fatal("raw note ID leaked into metric labels")
	}
	if !strings.Contains(logs.String(), response.Header().Get("X-Request-ID")) || strings.Contains(logs.String(), "/42") {
		t.Fatalf("request log missing ID or contains raw path: %s", logs.String())
	}
	if spans := exporter.GetSpans(); len(spans) != 1 || spans[0].Name != "POST /v1/notes/{id}" {
		t.Fatalf("exported spans = %#v", spans)
	}
}
