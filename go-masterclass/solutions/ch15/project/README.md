# Observable persistent notes API reference

This reference extends Chapter 14's pgx-backed Notes API. It validates environment configuration at startup, writes JSON slog records with request IDs, exposes Prometheus metrics, separates liveness/readiness, and creates route spans with OpenTelemetry. The trace SDK is wired without an exporter so the course can demonstrate instrumentation without requiring a collector; production must configure an OTLP exporter and sampling policy.

The module declares Go 1.23.0. It pins pgx v5.7.6, Prometheus client v1.22.0, OpenTelemetry v1.35.0, and Testcontainers v0.38.0.

Apply the schema to a disposable development database:

~~~bash
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@v4.18.3
export DATABASE_URL='postgres://course:course-test@localhost:5432/course_dev?sslmode=disable'
migrate -path ./migrations -database "$DATABASE_URL" up
~~~

Run the service and inspect its operational routes:

~~~bash
HTTP_ADDR=:8080 LOG_LEVEL=debug go run ./cmd/notes
curl -i http://localhost:8080/health
curl -i http://localhost:8080/ready
curl -s http://localhost:8080/metrics | rg 'notes_http_requests_total|notes_http_request_duration_seconds'
curl -i -X POST http://localhost:8080/v1/notes -H 'Content-Type: application/json' -d '{"title":"Quarterly close","body":"Review settlement file"}'
~~~

DATABASE_URL is required. HTTP_ADDR defaults to :8080 and LOG_LEVEL defaults to info. The API returns X-Request-ID for instrumented application routes. The metrics endpoint is not wrapped in request metrics to avoid self-observation noise.

The process parses the pool configuration without requiring an immediate successful database Ping. This lets the HTTP server keep its liveness endpoint available during a database outage; readiness performs a bounded Ping and returns 503 until PostgreSQL is reachable.

Run fast unit tests without Docker, then opt into a disposable PostgreSQL integration:

~~~bash
go test ./...
RUN_TESTCONTAINERS=1 go test ./internal/postgres -run TestRepositoryPostgres -count=1
~~~

The integration test creates a temporary PostgreSQL 16 container and applies the migration. Never point automated or local learning tests at production data. The in-memory span exporter in observability tests verifies span creation; connect a real exporter before expecting spans in a collector.
