package observability

import (
	"log/slog"
	"net/http"

	"go.opentelemetry.io/otel/trace"
)

type Bundle struct{}

func New(_ *slog.Logger, _ trace.Tracer) *Bundle { return &Bundle{} }

func (bundle *Bundle) Middleware(next http.Handler) http.Handler {
	// TODO: request ID, bounded metrics, structured completion log, and route span.
	return next
}

func (bundle *Bundle) MetricsHandler() http.Handler {
	// TODO: expose a private Prometheus registry with promhttp.
	return http.NotFoundHandler()
}
