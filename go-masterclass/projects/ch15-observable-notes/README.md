# Observable persistent notes API starter

Build on the Chapter 14 notes project. Implement validated startup configuration, JSON slog records with request IDs, Prometheus request metrics, separate liveness/readiness, and OpenTelemetry route spans. The source is intentionally incomplete; compare requirements with the Chapter 15 project section and use the reference only after attempting each milestone.

The module is pinned to Go 1.23.0, pgx v5.7.6, Prometheus client v1.22.0, OpenTelemetry v1.35.0, and Testcontainers v0.38.0.

Apply the SQL migration to a disposable development database before running the service. Set DATABASE_URL, with optional HTTP_ADDR (default :8080) and LOG_LEVEL (default info). Do not use production credentials or databases.

~~~bash
go test ./...
go build ./...
~~~

Enable the disposable PostgreSQL integration only when Docker is available:

~~~bash
RUN_TESTCONTAINERS=1 go test ./internal/postgres -run TestRepositoryPostgres -count=1
~~~
