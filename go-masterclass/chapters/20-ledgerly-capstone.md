# Chapter 20 — Ledgerly Fintech Backend Capstone

## Overview

Ledgerly combines the course's language, database, security, HTTP, concurrency, observability, architecture, and shipping work into a multi-tenant ledger service. The key invariant is simple to state and difficult to violate: every committed transfer has equal debit and credit postings, its account projections cannot overdraw, and retrying the same idempotency key cannot move money twice. The reference implementation is a learning system and still requires production review, threat modeling, and operational controls before handling real funds.

## Learning Objectives

- Model money as checked integer minor units with explicit currency.
- Design a tenant-scoped schema with append-only balanced ledger postings.
- Execute transfers under deterministic row locks with idempotency.
- Enforce identity, tenant membership, and role checks at each API boundary.
- Persist outbox events and publish them through NATS JetStream.
- Encrypt webhook secrets, sign deliveries, and bound retries.
- Reconcile ledger postings and account projections without rewriting history.
- Build and operate separate API and worker binaries with observable health.

## Concepts

### 1. Money has a currency and checked integer arithmetic

Never use binary floating point for a monetary amount. A value such as 0.1 cannot be represented exactly by float64, and rounding rules are part of a currency and business policy. Store a signed integer count of minor units and the ISO currency code. A transfer amount is positive; account balances can be zero or positive in this capstone. Conversion between currencies is a separate explicit operation.

~~~go
package main

import (
	"errors"
	"fmt"
	"math"
)

type Money struct { Currency string; Minor int64 }
func (m Money) Add(other Money) (Money, error) {
	if m.Currency != other.Currency { return Money{}, errors.New("currency mismatch") }
	if other.Minor > 0 && m.Minor > math.MaxInt64-other.Minor || other.Minor < 0 && m.Minor < math.MinInt64-other.Minor { return Money{}, errors.New("amount overflow") }
	return Money{Currency:m.Currency, Minor:m.Minor+other.Minor}, nil
}
func main() { total, err := (Money{"USD", 1250}).Add(Money{"USD", 275}); fmt.Printf("currency=%s minor=%d err=%v\n", total.Currency, total.Minor, err) }
~~~

Expected output: currency=USD minor=1525 err=<nil>.

Currency metadata belongs in a controlled table or registry; do not assume all currencies have two decimal places. The database stores integer amounts, and APIs accept an integer minor field with a currency code. A user-facing decimal parser should convert text with the currency exponent and reject unsupported precision.

> **Warning:** A balance read is a projection for fast access, not the authoritative audit record. Reconciliation compares it with immutable postings.
>
> **Common mistakes:** accepting floats; overflowing on addition; adding different currencies; interpreting an integer without its currency.
>
> **Idiomatic way:** keep Money small, validate at construction, return arithmetic errors, and make rounding/conversion a named policy.

#### Mid-chapter task 1 — Verify money invariants

**Description:** Review an API payload and domain value for overflow, currency mismatch, and negative transfer amounts.

**Requirements:** Accept only a supported three-letter currency; reject zero and negative transfer amounts; check both addition and subtraction boundaries; never convert implicitly.

**Example input/output:** USD 1250 plus USD 275 returns USD 1525; USD plus EUR returns a currency mismatch.

**Hint:** Check bounds before doing the arithmetic and keep transfer validation separate from a signed balance value.

**Difficulty:** Medium.

**Reference:** [Task 1 solution](../solutions/ch20/task01/README.md).

### 2. Double-entry postings and account projections

Each transfer inserts two immutable rows: one debit and one credit for the same positive minor-unit amount and currency. The debit reduces the source account projection; the credit increases the destination projection. For every transfer, debit total equals credit total. The account's current balance is a projection, and the posting rows explain how it was produced.

The sample schema's sign convention is explicit: ledger_entries.amount_minor is positive; side is debit or credit; account available_minor is updated by subtracting debits and adding credits. Transfers require both accounts to share a tenant and currency. A trigger rejects UPDATE or DELETE on ledger entries. Corrections use compensating postings in a new transfer; history is never edited.

~~~go
package main

import "fmt"

type Posting struct { AccountID, Side string; Minor int64 }
func balanced(entries []Posting) bool {
	var debits, credits int64
	for _, entry := range entries { if entry.Side == "debit" { debits += entry.Minor }; if entry.Side == "credit" { credits += entry.Minor } }
	return debits == credits && debits > 0
}
func main() {
	entries := []Posting{{"wallet-ada","debit",875},{"wallet-lee","credit",875}}
	fmt.Printf("transfer_balanced=%t\n", balanced(entries))
}
~~~

Expected output: transfer_balanced=true.

The small example omits overflow checks to keep the invariant visible; production reconciliation uses database numeric bounds and checked domain amounts. Do not update a balance before validating all constraints in the transaction.

### 3. Tenant isolation and roles are part of every query

Authentication verifies a user and token. Authorization checks a current tenant membership and permission. Every account, transfer, webhook, and audit query includes the caller's organization ID. Roles have different permission sets: admin configures the organization, operator creates accounts and transfers, auditor reads history and audit records, and customer reads only explicitly owned resources. Object ownership is checked in the same query or service operation as the data access.

> **Warning:** A UUID is an identifier, not an access-control check. Always scope object lookup to the authorized tenant and resource owner.

Access tokens are short-lived and contain user, organization, and role claims. Refresh tokens are random opaque values whose digests are stored and rotated once. If role changes must take effect immediately, check membership state in PostgreSQL or use a short token lifetime plus explicit revocation.

### 4. Transfers need a database transaction and stable locks

The transfer transaction first claims the idempotency key and validates its request fingerprint. It locks both account rows in stable ID order, confirms tenant/currency/status, rejects overdraft, writes the transfer and postings, updates projections, appends audit and outbox records, stores the idempotent response, and commits. Every money-moving request has a key scoped by tenant and route. Same key plus same payload returns the stored response; same key plus a different payload returns conflict.

If concurrent transfers race for one account, row locks serialize the balance check and update. Lock rows in a stable order to reduce deadlocks, use a bounded context, and retry only recognized serialization/deadlock failures with the same idempotency key. PostgreSQL commit is the point after which the transfer is visible.

### 5. Outbox, JetStream, and webhooks have at-least-once delivery

The transfer transaction writes an outbox row. A worker claims rows with FOR UPDATE SKIP LOCKED, publishes an event with the outbox ID as a stable message ID to NATS JetStream, and marks it published. A crash between broker acknowledgment and database acknowledgment can publish a duplicate, so consumers deduplicate. Webhook workers send signed JSON with HMAC, a timestamp, a bounded timeout, retry count, and exponential backoff. Endpoint secrets are encrypted with AES-GCM using a separately injected key. HTTPS-only validation and private-address rejection reduce SSRF risk; production DNS resolution and egress policy must also prevent rebinding and internal network access.

### 6. Reconciliation is a read-only integrity job

The worker runs reconciliation at startup and then on a 24-hour ticker. It reports transfers whose debits and credits differ, accounts whose stored projection differs from the net ledger, and pending events older than an operational threshold. A mismatch creates an alert and audit record; it does not silently patch balances or mutate postings. An operator investigates and posts a compensating correction if policy allows.

## Chapter Project — Ledgerly Enterprise Fintech Backend

### Overview and learning goals

Build a production-style HTTP API and separate worker binary for multi-tenant accounts, transfers, immutable ledger history, and event delivery. Required infrastructure is PostgreSQL with pgx, schema migrations, and NATS JetStream. The project requires unit tests, PostgreSQL integration tests, race checks, a parallel transfer invariant test, Docker Compose, CI, OpenAPI, architecture records, threat model, and runbook.

### Functional requirements

1. Organizations contain users through memberships with admin, operator, auditor, or customer role. Every data query is tenant-scoped.
2. POST /v1/auth/register creates a tenant and first admin; login validates Argon2id password hashes and returns a short-lived JWT plus a rotating opaque refresh token; refresh tokens are digest-only in storage.
3. POST /v1/accounts creates an account for a supported currency. GET /v1/accounts/{id} and GET /v1/accounts/{id}/balance enforce tenant and ownership rules.
4. POST /v1/transfers requires Idempotency-Key. It validates positive integer minor units and same currency, prevents overdraft, commits balanced debit and credit rows, and writes audit and outbox rows in one database transaction.
5. Replaying the same key and payload returns the prior transfer. Reusing the key with a different payload returns 409.
6. GET /v1/transfers/{id} and GET /v1/accounts/{id}/transactions use tenant-scoped cursor pagination ordered by (created_at,id).
7. POST /v1/webhooks registers an HTTPS endpoint and encrypts its signing secret at rest. Delivery signs timestamp plus body with HMAC-SHA256 and retries boundedly.
8. GET /v1/audit-logs is admin/auditor only and contains sensitive action metadata without passwords, bearer tokens, or webhook secrets.
9. GET /health is process liveness; GET /ready checks PostgreSQL and NATS; GET /metrics exposes Prometheus metrics with bounded labels.
10. The worker publishes outbox events to NATS JetStream, performs webhook delivery, and runs read-only reconciliation at startup and every 24 hours.
11. HTTP input has a byte limit, read/write timeouts, request IDs, structured logs, and tracing hooks. API and worker shut down gracefully.

### Non-functional requirements

- All monetary values use signed integer minor units and checked arithmetic; no float amount fields or implicit conversion.
- Ledger postings are append-only. Every committed transfer balances by currency and references existing accounts.
- Transfers use PostgreSQL transactions and stable row locks; idempotency uniqueness is tenant and route scoped.
- PostgreSQL uses pgx; no ORM. Migrations run before API startup and can be rolled back only where safe.
- Access tokens validate method, issuer, audience, and expiry. Refresh-token rotation is atomic. Passwords use Argon2id.
- NATS JetStream delivery is at least once with stable deduplication IDs. Webhook secrets are encrypted at rest.
- Unit tests use tables; integration tests use Testcontainers; concurrency test asserts no overdraft and balanced postings after many parallel requests. Domain/service coverage target is at least 70%.
- All modules declare Go 1.23. Dependency directives are checked before pinning.

### File structure

~~~text
capstone/ledgerly/
├── .dockerignore
├── .github/workflows/ci.yml
├── .golangci.yml
├── Dockerfile
├── Makefile
├── README.md
├── docker-compose.yml
├── go.mod
├── go.sum
├── openapi.yaml
├── cmd/
│   ├── api/main.go
│   └── worker/main.go
├── docs/
│   ├── adr/
│   │   ├── 0001-postgres-ledger.md
│   │   └── 0002-nats-jetstream.md
│   ├── architecture.md
│   ├── runbook.md
│   └── threat-model.md
├── internal/
│   ├── auth/
│   │   ├── tokens.go
│   │   └── tokens_test.go
│   ├── config/config.go
│   ├── domain/
│   │   ├── money.go
│   │   └── money_test.go
│   ├── platform/
│   │   ├── cryptobox/
│   │   │   ├── aesgcm.go
│   │   │   └── aesgcm_test.go
│   │   └── database/postgres.go
│   ├── repository/postgres/
│   │   ├── accounts.go
│   │   ├── auth.go
│   │   ├── outbox.go
│   │   ├── store.go
│   │   ├── transfers.go
│   │   └── transfers_test.go
│   ├── service/
│   │   ├── transfers.go
│   │   └── transfers_test.go
│   ├── transport/http/server.go
│   └── worker/
│       ├── outbox.go
│       ├── reconcile.go
│       └── webhooks.go
├── migrations/
│   ├── 000001_ledgerly.down.sql
│   ├── 000001_ledgerly.up.sql
│   ├── 000002_worker_leases.down.sql
│   ├── 000002_worker_leases.up.sql
│   └── embed.go
└── tests/integration/postgres_test.go
~~~

### File-by-file description


- .dockerignore: excludes local secrets, VCS data, and build output from image context.
- .github/workflows/ci.yml: runs format, vet, tests, race, integration, build, lint, and vulnerability checks.
- .golangci.yml: configures the project lint selection and exclusions.
- Dockerfile: builds separate API and worker binaries and runs them as a non-root user.
- Makefile: provides format, lint, test, race, integration, coverage, build, and Compose targets.
- README.md: documents prerequisites, configuration, endpoints, roles, local run commands, and limitations.
- docker-compose.yml: starts PostgreSQL, NATS JetStream, API, and worker with local-only credentials.
- go.mod: declares module path, Go 1.23, and pinned direct dependencies; no ORM.
- go.sum: records dependency checksums; generated by Go tooling.
- openapi.yaml: describes endpoint schemas, authentication, roles, and idempotency headers.
- cmd/api/main.go: loads config, migrates, wires dependencies, and serves HTTP with signal shutdown; no SQL business rules.
- cmd/worker/main.go: connects to Postgres and JetStream, starts outbox/webhook/reconciliation workers, and cancels them on shutdown.
- docs/adr/0001-postgres-ledger.md: explains PostgreSQL transactions, immutable ledger rows, row locks, and projections.
- docs/adr/0002-nats-jetstream.md: explains JetStream and at-least-once publication with stable IDs.
- docs/architecture.md: shows service boundaries, data ownership, and transfer/event flow.
- docs/runbook.md: covers startup, backup/restore, reconciliation, key rotation, stuck outbox, and incident response.
- docs/threat-model.md: records assets, trust boundaries, abuse cases, mitigations, and residual risks.
- internal/auth/tokens.go: hashes passwords and signs/verifies access and refresh credentials; no database queries.
- internal/auth/tokens_test.go: tests password and token validation behavior.
- internal/config/config.go: parses and validates environment configuration; no handler-side lookups.
- internal/domain/money.go: defines Money and checked currency-aware arithmetic; no SQL or transport types.
- internal/domain/money_test.go: table-tests currency, overflow, subtraction, and positive transfer rules.
- internal/platform/cryptobox/aesgcm.go: encrypts and decrypts webhook secret bytes with authenticated encryption.
- internal/platform/cryptobox/aesgcm_test.go: tests encryption, decryption, and authentication failure.
- internal/platform/database/postgres.go: configures the pgx pool and applies versioned migrations under an advisory lock.
- internal/repository/postgres/accounts.go: creates accounts/funding entries and performs tenant-scoped account/history queries.
- internal/repository/postgres/auth.go: registers tenants, reads membership, and rotates digest-only refresh tokens.
- internal/repository/postgres/outbox.go: claims events/webhook deliveries and records publish/delivery outcomes.
- internal/repository/postgres/store.go: owns the pool and exposes store construction; no HTTP response logic.
- internal/repository/postgres/transfers.go: locks accounts, enforces idempotency and overdraft rules, and atomically writes transfer, postings, projection, audit, and outbox rows.
- internal/repository/postgres/transfers_test.go: tests repository-level transaction behavior using a configured test database.
- internal/service/transfers.go: validates money and actor permissions through a repository port; no SQL or JSON.
- internal/service/transfers_test.go: tests service rules with table cases and a fake repository.
- internal/transport/http/server.go: registers routes, performs strict decoding, authentication/authorization, limits, tracing, and response mapping.
- internal/worker/outbox.go: publishes durable outbox rows to JetStream with event IDs as deduplication IDs.
- internal/worker/reconcile.go: checks posting totals and account projections and schedules checks on a ticker; it never rewrites postings.
- internal/worker/webhooks.go: validates destinations, decrypts secrets in memory, signs deliveries, and retries with bounded backoff.
- migrations/000001_ledgerly.down.sql: destructive development teardown in reverse dependency order.
- migrations/000001_ledgerly.up.sql: creates tenant, auth, account, transfer, ledger, outbox, webhook, and audit schema.
- migrations/000002_worker_leases.down.sql: removes worker lease/backoff columns when rolling back version 2.
- migrations/000002_worker_leases.up.sql: adds outbox retry availability and webhook delivery lease columns to existing databases.
- migrations/embed.go: embeds and selects numbered up migrations for startup application.
- tests/integration/postgres_test.go: Testcontainers migration, account funding/replay, customer history, concurrent transfer, overdraft, idempotency, and ledger-balance checks.

### Database schema

| Table | Important columns and constraints | Important indexes |
|---|---|---|
| organizations | id UUID primary key, name, created_at | primary key |
| users | id UUID primary key, normalized email unique, password_hash, disabled_at | unique lower(email) |
| memberships | organization_id, user_id, role check, primary key (organization_id,user_id) | (user_id,organization_id) |
| currencies | code primary key, minor_exponent check 0–4, enabled | primary key |
| accounts | id, organization_id FK, currency FK, owner_user_id FK, available_minor, allow_overdraft, is_internal, status; non-internal accounts cannot be negative; internal clearing account is unique per tenant/currency | (organization_id,id), (organization_id,owner_user_id,created_at,id), partial internal-currency unique index |
| transfers | id, organization_id, from/to account FKs, currency, amount_minor > 0, kind transfer/funding, status, created_at; from != to | (organization_id,created_at DESC,id DESC), (organization_id,from_account_id,created_at DESC,id DESC) |
| ledger_entries | transfer_id FK, account_id FK, side in debit/credit, amount_minor > 0, currency, created_at; immutable trigger blocks UPDATE/DELETE | (transfer_id,side), (account_id,created_at DESC,id DESC) |
| idempotency_keys | organization_id, route, key, request_hash, response_json, transfer_id; unique (organization_id,route,key) | unique constraint |
| refresh_tokens | digest primary key, user_id, expires_at, consumed_at | (user_id,expires_at) |
| outbox_events | id UUID, organization_id, event_type, payload JSONB, created_at, available_at, published_at, attempts, last_error | partial index on unpublished created_at,id |
| webhook_endpoints | id, organization_id, HTTPS URL, encrypted_secret, active, created_at | (organization_id,active) |
| webhook_deliveries | outbox_id, endpoint_id, attempts, next_attempt_at, locked_until, delivered_at, last_status | partial due-delivery index |
| audit_logs | id, organization_id, actor_user_id, action, target_id, request_id, created_at, metadata JSONB | (organization_id,created_at DESC,id DESC) |

Tenant filtering is required even where IDs are globally unique. The ledger entry trigger makes updates and deletes fail, including during ordinary operation. Store request hashes and response bytes for idempotency. The integration tests must verify the schema directly rather than trusting an ORM model.

### Transfer sequence

~~~mermaid
sequenceDiagram
    participant Client
    participant API
    participant Service
    participant PG as PostgreSQL
    participant Worker
    participant NATS as JetStream
    Client->>API: POST transfer + Idempotency-Key + JWT
    API->>Service: verified principal + validated Money
    Service->>PG: BEGIN; claim scoped idempotency key
    Service->>PG: lock accounts in stable order
    PG-->>Service: tenant, currency, balances
    Service->>PG: debit/credit, balance projections, transfer
    Service->>PG: audit + outbox + response snapshot
    Service->>PG: COMMIT
    PG-->>API: committed transfer
    API-->>Client: 201 transfer ID
    Worker->>PG: claim outbox rows SKIP LOCKED
    Worker->>NATS: publish with stable event ID
    NATS-->>Worker: acknowledged
    Worker->>PG: mark published
~~~

### Milestones

1. Define Money and currency rules; test overflow and mismatched currency.
2. Create the module, validated environment config, Compose services, and migration runner.
3. Add organization, user, membership, currency, and account schema with tenant indexes.
4. Implement registration/login, Argon2id, JWT verification, refresh digest storage, and rotation.
5. Implement role and tenant middleware, request IDs, strict body limits, and consistent errors.
6. Add account creation, lookup, balance projection, and ownership rules.
7. Implement transfer transaction with stable row locks, overdraft check, double-entry rows, audit, and outbox.
8. Add scoped idempotency, request fingerprint mismatch, and stored replay response.
9. Add transaction lookup and (timestamp, UUID) cursor pagination.
10. Configure NATS JetStream and build a claim/publish/ack outbox loop with deduplication IDs.
11. Add encrypted webhook registration, HMAC signatures, SSRF validation, timeout, and capped retries.
12. Add read-only reconciliation for per-transfer posting equality and account projection consistency.
13. Add Prometheus, health/readiness, trace spans, slog request fields, and graceful shutdown for both binaries.
14. Add unit, Testcontainers, concurrency, fuzz/property, coverage, lint, and vulnerability checks.
15. Add OpenAPI, Docker/Compose, CI, architecture decisions, threat model, and runbook; rehearse failure scenarios.

### Step-by-step build guide

Start with the Money type and schema before the HTTP handlers. Make one transaction invariant work at a time. Use a fake repository to test service permissions, then use PostgreSQL integration tests to establish that constraints, locks, and idempotency survive concurrency. Add broker and webhook work only after the outbox is durable. Keep a local demo organization separate from production initialization. Add each operational endpoint as soon as its dependency is wired.

### Acceptance criteria

~~~bash
go test ./...
go test -race ./...
go test -tags=integration ./tests/integration
go test ./internal/domain ./internal/service -cover
go vet ./...
docker compose up --build -d --wait
curl -fsS http://localhost:8080/health
curl -fsS http://localhost:8080/ready
curl -fsS http://localhost:8080/metrics
docker compose down
~~~

The complete reference is in [capstone/ledgerly](../capstone/ledgerly/README.md), with the learner-facing project notes in the [Chapter 20 reference project](../solutions/ch20/project/README.md). PostgreSQL integration is run with Testcontainers when Docker works; otherwise mark it unverified in this environment and record the error. The default test suite must remain deterministic and must not rely on public network access.

### Stretch goals

- Add tenant-level transaction limits and dual approval for high-value transfers.
- Add key IDs, overlapping JWT key rotation, and encrypted backup/restore drills.
- Add a consumer service that deduplicates JetStream messages and reconciles delivery lag.

## Recap

- Money is a currency plus checked integer minor units.
- A transfer is committed with exactly balanced immutable postings.
- Every query is scoped to tenant and object ownership.
- Stable row locking, idempotency, and the database transaction prevent duplicate or overdrawing transfers.
- The outbox gives recoverable at-least-once publishing; consumers deduplicate stable IDs.
- Webhook secrets are encrypted at rest and signatures are verifiable.
- Reconciliation detects discrepancies and never silently edits the ledger.
- Health, readiness, metrics, logs, traces, and graceful shutdown are part of the service contract.

## Self-check quiz

1. Why must Money carry a currency with its integer amount?
2. What does the ledger entry immutability trigger protect?
3. Why do two transfer requests lock accounts in the same order?
4. What should a service return when an idempotency key is reused with a different request body?
5. Why can a JetStream event appear twice even after the broker acknowledged it?

<details><summary>Answers</summary>

1. An amount without a currency is ambiguous, and currencies can have different exponents; cross-currency addition must be rejected.
2. Auditability: corrections append compensating entries rather than erasing history.
3. A stable lock order reduces deadlocks between concurrent opposite-direction transfers.
4. A conflict, without executing a second money movement.
5. The worker may crash after broker acknowledgment but before marking the outbox row published; consumers need stable-ID deduplication.

</details>

## Further reading

- [Go documentation](https://go.dev/doc/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- [Go Blog](https://go.dev/blog/)
- [Go Proverbs](https://go-proverbs.github.io/)
- [pgx](https://pkg.go.dev/github.com/jackc/pgx/v5)
- [NATS JetStream Go API](https://pkg.go.dev/github.com/nats-io/nats.go/jetstream)
- [Prometheus Go client](https://pkg.go.dev/github.com/prometheus/client_golang/prometheus)
- [OpenTelemetry Go](https://pkg.go.dev/go.opentelemetry.io/otel)
