# Ledgerly — fintech backend capstone reference

Ledgerly is a learning-grade, multi-tenant API and worker built with Go 1.23, PostgreSQL/pgx, and NATS JetStream. It demonstrates integer minor-unit Money, tenant-scoped users and roles, JWT plus rotating refresh tokens, idempotent account funding and transfers, immutable double-entry postings, transactional audit/outbox writes, cursor history, encrypted webhook secrets, HMAC delivery, and read-only reconciliation.

The code is intentionally small enough to study. It is not approved to hold or move real funds. Production use requires security review, formal controls, external rate limiting, migrations with version tracking, database least-privilege roles, monitored key rotation, multi-region/failure design, and legal/compliance work.

## Prerequisites and configuration

Use Go 1.23.12 or another Go 1.23 patch, Docker Engine with Compose, and a C compiler only if your local test environment needs one of the testcontainers dependencies. The Compose file includes local-only credentials. Replace them and inject high-entropy secrets through a secret manager outside development.

Required environment: DATABASE_URL, JWT_SECRET (at least 32 bytes), and WEBHOOK_ENCRYPTION_KEY (at least 32 bytes). NATS_URL defaults to nats://nats:4222 in Compose. CORS_ALLOWED_ORIGINS is an optional comma-separated exact-origin allowlist. The current design uses a single signing/encryption key per role; key IDs and overlap rotation are a stretch task.

## Run

~~~bash
make fmt
make test
make race
make coverage
make compose-up
curl -fsS http://localhost:8080/health
curl -fsS http://localhost:8080/ready
curl -fsS http://localhost:8080/metrics
make compose-down
~~~

The API applies the embedded forward migration at startup. The worker creates the JetStream LEDGERLY_EVENTS stream and retries durable outbox/webhook work. Reconciliation runs once at worker startup and every 24 hours.

## Role matrix

| Role | Account creation | Read account/history | Transfer | Register webhook | Read audit |
|---|---:|---:|---:|---:|---:|
| admin | Yes | Tenant-wide | Yes | Yes | Yes |
| operator | Yes | Tenant-wide | Yes | Yes | No |
| auditor | No | Tenant-wide | No | No | Yes |
| customer | No | Owned accounts only | Between owned accounts | No | No |

Registration creates the first admin. The demo opening-balance field creates an auditable transfer against an internal clearing account and requires an idempotency key. Funding authority is a real-money control and must be redesigned around verified settlement inputs in production.

See openapi.yaml for routes and docs/ for architecture decisions, threat model, and runbook. The integration test runs with Testcontainers: make integration. Docker/Testcontainers execution is unverified until that tagged test is run in this environment.
