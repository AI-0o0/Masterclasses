# Chapter 15 — Configuration, Logging and Observability

## Overview

Production behavior depends on configuration validated before traffic arrives, logs that explain requests without leaking secrets, and signals that show whether a service is healthy. This chapter adds those capabilities to a PostgreSQL-backed notes API. You will distinguish liveness from readiness, keep metric labels bounded, and add OpenTelemetry spans that follow request context.

## Learning Objectives

- Load and validate environment configuration once at startup.
- Use structured slog records with request IDs and safe fields.
- Expose Prometheus counters and latency histograms without unbounded labels.
- Separate process liveness from dependency readiness.
- Create OpenTelemetry spans and propagate context through handlers.
- Explain what belongs in logs, metrics, and traces.

## Concepts

### 1. Configuration is validated at the boundary

Environment variables are an input format. Read them at startup, apply explicit defaults, validate the whole configuration, and inject the resulting value. Do not repeatedly call os.Getenv inside handlers. Errors should name a missing setting without echoing credentials or a complete connection string.

~~~go
package main

import (
	"errors"
	"fmt"
	"strings"
)

type Config struct { Address, DatabaseURL string }

func loadConfig(getenv func(string) string) (Config, error) {
	address := strings.TrimSpace(getenv("HTTP_ADDR"))
	if address == "" { address = ":8080" }
	databaseURL := strings.TrimSpace(getenv("DATABASE_URL"))
	if databaseURL == "" { return Config{}, errors.New("DATABASE_URL is required") }
	return Config{Address: address, DatabaseURL: databaseURL}, nil
}

func main() {
	config, err := loadConfig(func(key string) string {
		if key == "DATABASE_URL" { return "postgres://notes:local@localhost/notes" }
		return ""
	})
	if err != nil { panic(err) }
	fmt.Printf("address=%s database_configured=%t\n", config.Address, config.DatabaseURL != "")
}
~~~

Expected output:

~~~text
address=:8080 database_configured=true
~~~

Validate ports, URLs, durations, and required secrets before opening listeners. A testable loader accepts an environment lookup function, so tests need not mutate process-global state.

> **Why Go does it this way:** explicit structs make dependencies visible and keep environment parsing out of domain and transport code.
>
> **Common mistakes:** silently accepting malformed durations; logging DATABASE_URL; reading environment variables per request.
>
> **Idiomatic way:** parse once, return a useful error, validate once, and inject a Config value.

#### Mid-chapter task 1 — Validate a service environment

**Description:** Load HTTP_ADDR, DATABASE_URL, and LOG_LEVEL.

**Requirements:** Default address to :8080 and level to info; reject a missing database URL and unknown log level; never include the URL in errors.

**Example input/output:** With only DATABASE_URL set, output is address=:8080 level=info.

**Hint:** Accept a lookup function and use a switch for level names.

**Difficulty:** Easy.

**Reference:** [Task 1 solution](../solutions/ch15/task01/README.md).

### 2. Structured logs and request IDs

Logs are event records, not prose dumps. slog emits JSON with stable keys and levels. A request ID lets an operator find records for one HTTP request. Generate or validate it at the boundary, return it in a header, and attach it to request context. Log route patterns rather than raw paths so user-supplied IDs do not become noisy or sensitive fields.

~~~go
package main

import (
	"context"
	"log/slog"
	"os"
)

type requestIDKey struct{}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	ctx := context.WithValue(context.Background(), requestIDKey{}, "req-7f3a")
	logger.InfoContext(ctx, "note created", "request_id", ctx.Value(requestIDKey{}), "note_id", 42)
}
~~~

Expected output (JSON key order can vary):

~~~text
{"time":"...","level":"INFO","msg":"note created","request_id":"req-7f3a","note_id":42}
~~~

Context values are for request-scoped data crossing API boundaries, not optional parameters or mutable bags. Never record passwords, tokens, request bodies, or secret-bearing URLs.

> **Non-idiomatic:** fmt.Printf a free-form message with user data and parse it later.
>
> **Idiomatic:** emit named fields with slog and include the request ID in a completion event.
>
> **Go Proverb:** A little copying is better than a little dependency.

#### Mid-chapter task 2 — Add a request ID safely

**Description:** Add middleware that assigns an ID, returns it in a header, and logs one completion event.

**Requirements:** Use a private context-key type; log method, route pattern, status, duration, and request ID; never log raw path or body.

**Example input/output:** GET /v1/notes/42 logs route GET /v1/notes/{id} and returns X-Request-ID.

**Hint:** ServeMux sets Request.Pattern for matched routes.

**Difficulty:** Medium.

**Reference:** [Task 2 solution](../solutions/ch15/task02/README.md).

### 3. Prometheus metrics need bounded labels

Counters record totals; histograms capture distributions such as latency. Labels must come from small, known sets. A raw path, account ID, email, or request ID creates a time series for every distinct value. Use the ServeMux route pattern and finite status values instead.

~~~go
package main

import (
	"fmt"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	registry := prometheus.NewRegistry()
	requests := prometheus.NewCounterVec(prometheus.CounterOpts{Name: "notes_http_requests_total", Help: "Completed HTTP requests."}, []string{"method", "route", "code"})
	registry.MustRegister(requests)
	requests.WithLabelValues("GET", "GET /health", "200").Inc()
	fmt.Printf("route=%s metrics_handler=%t\n", "GET /health", promhttp.HandlerFor(registry, promhttp.HandlerOpts{}) != nil)
}
~~~

Expected output:

~~~text
route=GET /health metrics_handler=true
~~~

A histogram supports latency distributions and service-level objectives. Do not create one series per user. Export through promhttp and protect the endpoint according to the deployment threat model.

> **Warning:** A request_id metric label creates effectively one time series per request.
>
> **Why Go does it this way:** collectors are registered objects and exposition is an HTTP handler, so instrumentation and routing stay explicit.
>
> **Idiomatic way:** reuse a small collector set, use route templates, and test labels and exposition.

#### Mid-chapter task 3 — Bound metric cardinality

**Description:** Review labels for a transfer API request counter.

**Requirements:** Keep method, route template, and status; remove user ID, request ID, and raw URL; explain why remaining labels are bounded.

**Example input/output:** /v1/transfers/abc is logged with its request ID; the metric route is /v1/transfers/{id}.

**Hint:** IDs belong in logs/traces, not metric dimensions.

**Difficulty:** Medium.

**Reference:** [Task 3 solution](../solutions/ch15/task03/README.md).

### 4. Liveness and readiness answer different questions

Liveness answers whether the process should be restarted. It should not fail just because PostgreSQL is temporarily unavailable. Readiness answers whether the instance can receive traffic and may check critical dependencies with a short deadline.

~~~go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func readyHandler(check func(context.Context) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 500*time.Millisecond)
		defer cancel()
		if err := check(ctx); err != nil { http.Error(w, "not ready", http.StatusServiceUnavailable); return }
		w.WriteHeader(http.StatusNoContent)
	}
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("GET /ready", readyHandler(func(context.Context) error { return nil }))
	fmt.Println("health and readiness routes registered")
}
~~~

Expected behavior:

~~~text
health and readiness routes registered
GET /health -> 200 {"status":"ok"}
GET /ready when a dependency check fails -> 503 Service Unavailable
~~~

Keep health responses small and avoid exposing dependency details. Do not make liveness depend on a remote service unless process restart is the appropriate recovery action.

> **Why Go does it this way:** a readiness check is an ordinary handler dependency, so it can be replaced with a fake in tests and receives the request context deadline.
>
> **Common mistakes:** making liveness fail on database outages; returning a detailed connection error to public callers; letting readiness block without a deadline.
>
> **Idiomatic way:** keep liveness local, make readiness bounded and dependency-aware, and return a generic 503 when a required dependency is unavailable.

### 5. OpenTelemetry spans carry operation context

Metrics tell you how often and how long; logs explain events; traces show a request path across components. Start a span at a meaningful boundary and pass its returned context to database or downstream calls. Using context.Background inside repository work severs the trace.

~~~go
package main

import (
	"context"
	"fmt"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

func main() {
	ctx, span := otel.Tracer("notes-api").Start(context.Background(), "notes.list")
	defer span.End()
	span.SetAttributes(attribute.Int("notes.limit", 25))
	fmt.Printf("span_started=%t operation=notes.list\n", ctx != nil)
}
~~~

Expected output:

~~~text
span_started=true operation=notes.list
~~~

The API defaults to a no-op provider until an SDK is installed. Production also needs an exporter and sampling policy. Keep sensitive values out of attributes.

> **Common mistakes:** forgetting span.End; discarding returned context; attaching sensitive values; assuming an SDK without an exporter makes spans visible.
>
> **Why Go does it this way:** tracing is passed through context alongside cancellation and deadlines, so API boundaries can propagate it without global request state.
>
> **Idiomatic way:** start spans at meaningful boundaries, propagate context, record safe attributes, and configure exporters at the process boundary.

## Chapter project — Observable persistent notes API

### Overview and learning goals

Extend the Chapter 14 PostgreSQL notes API with validated environment configuration, JSON slog output, request IDs, Prometheus count and latency metrics, readiness checks, and OpenTelemetry spans. Reinforce startup validation, injection, context propagation, and bounded operational data.

### Functional requirements

1. Read HTTP_ADDR, DATABASE_URL, and LOG_LEVEL once at startup; apply defaults and reject invalid values.
2. Preserve notes create, list, get, update, and delete endpoints.
3. GET /health returns 200 while the process is alive.
4. GET /ready returns 204 only when a bounded PostgreSQL Ping succeeds; otherwise return 503.
5. GET /metrics exposes a request counter and duration histogram.
6. Return X-Request-ID and include it in a structured completion log.
7. Metric labels are method, ServeMux route pattern, and status. Never use raw path or identifiers as labels.
8. Start an OpenTelemetry span per matched route and pass its context to repository calls.

### Non-functional requirements

- Preserve the 64 KiB request limit, strict JSON decoding, server timeouts, and graceful shutdown.
- Use slog JSON output; never log credentials, bodies, or full database URLs.
- Readiness has a deadline no longer than one second.
- Unit tests need no PostgreSQL; opt-in Testcontainers integration remains available.
- Keep collectors in one registry; avoid package-global mutable collectors.

### File structure

~~~text
observable-notes/
├── go.mod
├── go.sum
├── README.md
├── cmd/notes/main.go
├── internal/config/config.go
├── internal/config/config_test.go
├── internal/httpapi/server.go
├── internal/httpapi/server_test.go
├── internal/notes/model.go
├── internal/observability/observability.go
├── internal/observability/observability_test.go
├── internal/postgres/repository.go
├── internal/postgres/repository_test.go
├── migrations/000001_create_notes.up.sql
├── migrations/000001_create_notes.down.sql
├── queries/notes.sql
└── sqlc.yaml
~~~

### File-by-file description

- go.mod pins pgx, Prometheus, OpenTelemetry API/SDK, and Testcontainers at Go 1.23-compatible versions; it must not add an ORM.
- go.sum stores checksums and must not be hand-edited.
- README.md documents settings, migrations, metrics, readiness, tracing, and commands; it must not contain credentials.
- cmd/notes/main.go loads config, configures slog and tracer provider, opens PostgreSQL, wires dependencies, and shuts down on signals; it must not parse settings per request.
- internal/config/config.go defines and validates environment input; it must not open connections or log secrets.
- internal/config/config_test.go tests defaults and rejected settings; it must not depend on global environment state.
- internal/httpapi/server.go defines routes, health/readiness/metrics handlers, JSON validation, and safe responses; it must not construct SQL or choose labels from raw paths.
- internal/httpapi/server_test.go uses a fake repository to test health, readiness, and notes behavior; it must not require Docker.
- internal/notes/model.go defines Note, Repository, readiness contract, and errors; it must not import transport, metrics, or PostgreSQL packages.
- internal/observability/observability.go owns registry, collectors, request IDs, request logs, and route spans; it must not log bodies or add high-cardinality labels.
- internal/observability/observability_test.go verifies IDs, route labels, exposition, and span creation; it must not need an external collector.
- internal/postgres/repository.go implements queries with pgxpool and bounded Ping; it must not know HTTP statuses or logger setup.
- internal/postgres/repository_test.go runs integration only when explicitly enabled; it must not connect to production.
- migrations/000001_create_notes.up.sql creates the table and index; it must not add telemetry schema.
- migrations/000001_create_notes.down.sql reverses a disposable migration; it must not be treated as safe production rollback.
- queries/notes.sql contains explicit parameterized SQL; it must not interpolate user values.
- sqlc.yaml configures PostgreSQL query generation with pgx/v5; it must not replace review of generated behavior.

### Step-by-step build guide

1. Define Config and a testable loader; validate address, database URL presence, and log level.
2. Configure JSON slog from the validated level.
3. Create a Prometheus registry, counter, and histogram with method, route, and status labels.
4. Add request-ID middleware and status capture without logging raw paths.
5. Start/end route spans and pass context into repository calls.
6. Add /health and /ready; bound readiness and call repository Ping.
7. Expose /metrics with promhttp and verify observations after a request.
8. Wire provider, metrics, logger, repository, and server from cmd/notes.
9. Add fake-based tests and an in-memory span exporter.
10. Run opt-in PostgreSQL integration and graceful-shutdown checks.

### Acceptance criteria

- Go 1.23 build, vet, test, and race checks pass.
- /health stays 200 without a database; /ready is 503 on fake failure and 204 on success.
- Requests return X-Request-ID; completion logs include method, route, status, duration, and ID.
- /metrics includes count and histogram and excludes IDs from labels.
- A test span is exported in-memory and repository calls receive request context.
- Notes CRUD and opt-in PostgreSQL integration still pass.

### Stretch goals

- Add an OTLP exporter configured by environment and a bounded service resource.
- Add a database-pool saturation gauge with an alerting note.
- Test traceparent propagation across a local HTTP client call.

**Reference solution:** [Observable notes API](../solutions/ch15/project/README.md).

## Recap

- Parse environment input once and inject typed config.
- Use JSON slog records with stable, safe fields.
- Use request IDs for log/response correlation.
- Keep metric labels finite and based on route templates.
- Separate liveness from dependency readiness.
- Pass request context through repository and tracing boundaries.
- An SDK needs an exporter and sampling policy before traces are useful.

## Self-check quiz

1. Why should handlers not call os.Getenv directly?
2. Which values belong in metric labels, and which belong only in logs or traces?
3. What should liveness do when PostgreSQL is temporarily unavailable?
4. Why must derived span context reach repository calls?
5. What is still needed after adding an OpenTelemetry SDK provider?

<details>
<summary>Answers</summary>

1. Startup parsing centralizes validation and makes dependencies explicit.
2. Bounded method, route template, and status suit labels; identifiers are unbounded and belong in logs/traces when safe.
3. Liveness stays successful if the process runs; readiness fails so traffic is withheld.
4. The context carries trace identity and cancellation/deadline downstream.
5. An exporter, resource identity, and intentional sampling policy make spans visible and useful.

</details>

## Further reading

- [12-Factor App: Config](https://12factor.net/config)
- [Go slog package](https://pkg.go.dev/log/slog)
- [Prometheus Go client](https://pkg.go.dev/github.com/prometheus/client_golang/prometheus)
- [Prometheus instrumentation practices](https://prometheus.io/docs/practices/instrumentation/)
- [OpenTelemetry Go documentation](https://opentelemetry.io/docs/languages/go/)
- [OpenTelemetry Go API](https://pkg.go.dev/go.opentelemetry.io/otel)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)
- [Go Proverbs](https://go-proverbs.github.io/)
