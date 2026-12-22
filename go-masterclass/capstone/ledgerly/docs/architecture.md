# Ledgerly architecture

The API owns authentication, authorization, strict input decoding, and request-to-service translation. The service owns money invariants. PostgreSQL is the source of truth for tenants, projections, immutable postings, idempotency, audit, and outbox. The worker owns event publication, webhooks, and read-only reconciliation.

~~~mermaid
flowchart LR
  C[Client] --> H[HTTP transport]
  H --> S[Application service]
  S --> R[pgx repositories]
  R --> P[(PostgreSQL)]
  P --> O[Outbox rows]
  W[cmd/worker] --> P
  W --> J[(NATS JetStream)]
  W --> E[HTTPS webhook destinations]
  W --> RC[Read-only reconciliation]
  H --> M[Prometheus metrics]
  H --> T[OpenTelemetry spans]
~~~

Every tenant-owned repository query receives organization_id. The transfer transaction locks account UUIDs in sorted order and writes account projections, transfer, debit/credit postings, idempotency response, audit record, and outbox event before commit. No downstream HTTP or NATS call occurs inside that transaction.

The memory boundary is not the production boundary: PGX pool connections are bounded; NATS and HTTP delivery have deadlines. API liveness is process-local; readiness depends on PostgreSQL and NATS. Metrics use a fixed method/route/status label set. Request IDs belong to logs and audit context, never metric labels.
