# Chapter 23 — Ledgerly Enterprise Fintech Backend

## Title and Overview

Ledgerly is the capstone: a multi-tenant money movement backend with an append-only double-entry ledger, PostgreSQL transactions, NATS JetStream delivery, signed webhooks, authentication, auditability, reconciliation, and operational controls. The design decisions below are fixed. The capstone specification is complete, but implementation and infrastructure checks that require crates.io, Docker, PostgreSQL, NATS, or external services are written, unverified in this environment.

## Learning Objectives

After this capstone you can...

- Model money as checked signed integer minor units with currency metadata.
- Keep domain policy free of I/O and async-runtime dependencies.
- Build a tenant-scoped, append-only double-entry ledger.
- Execute transfers atomically with stable account locking and idempotency.
- Separate API, service, repository, platform, and worker responsibilities.
- Publish outbox events at least once and deliver signed webhooks safely.
- Design authentication, audit, reconciliation, observability, and deployment controls.

## Fixed decisions

- Broker: NATS JetStream through async-nats.
- Web: Axum and Tokio.
- Database: PostgreSQL through SQLx, no ORM, migrations with sqlx migrate, and committed offline query metadata.
- Webhook secrets are encrypted at rest; payloads use HMAC-SHA256 signatures.
- Daily reconciliation runs on an in-process worker timer and can be triggered on demand in tests.
- The domain crate has no I/O dependency and no async-runtime dependency.

## Domain contract

Money is a signed integer number of minor units plus currency metadata. Positive means value owned by an account; negative means an overdraft or liability only where the account policy permits it. Funding is an explicit operation that credits a customer account from a controlled funding account; no implicit currency conversion exists. checked_add and checked_sub return typed errors for overflow or currency mismatch and never panic.

Every transfer creates equal total debits and credits in one currency. Accounts are locked in ascending UUID order inside one database transaction. The transaction checks tenant scope, idempotency payload hash, account status, currency equality, and overdraft policy before inserting postings, the idempotency result, audit row, and outbox event.

## Required endpoints

1. GET /health returns process health.
2. GET /ready checks PostgreSQL and NATS.
3. GET /metrics returns Prometheus metrics.
4. POST /v1/auth/register, /login, and /refresh implement access tokens and rotating refresh tokens stored as digests.
5. POST /v1/accounts creates an account; GET account and balance read tenant-scoped data.
6. POST /v1/transfers requires Idempotency-Key; GET transfer reads one transfer.
7. GET /v1/accounts/{id}/transactions uses a stable timestamp and id cursor.
8. POST /v1/webhooks creates a validated destination with encrypted secret material.
9. GET /v1/audit-logs is restricted to auditor and admin roles.

## Database schema

```sql
create table organizations (
    id uuid primary key,
    name text not null,
    created_at timestamptz not null
);
create table users (
    id uuid primary key,
    email citext not null unique,
    password_hash text not null,
    created_at timestamptz not null
);
create table memberships (
    organization_id uuid not null references organizations(id),
    user_id uuid not null references users(id),
    role text not null check (role in ('admin','operator','auditor','customer')),
    primary key (organization_id, user_id)
);
create table accounts (
    id uuid primary key,
    organization_id uuid not null references organizations(id),
    currency char(3) not null,
    balance_minor bigint not null default 0,
    allow_overdraft boolean not null default false,
    status text not null check (status in ('open','frozen','closed')),
    created_at timestamptz not null
);
create table transfers (
    id uuid primary key,
    organization_id uuid not null references organizations(id),
    debit_account_id uuid not null references accounts(id),
    credit_account_id uuid not null references accounts(id),
    amount_minor bigint not null check (amount_minor > 0),
    currency char(3) not null,
    created_at timestamptz not null
);
create table postings (
    id uuid primary key,
    transfer_id uuid not null references transfers(id),
    account_id uuid not null references accounts(id),
    amount_minor bigint not null check (amount_minor <> 0),
    currency char(3) not null,
    created_at timestamptz not null
);
create table idempotency_keys (
    organization_id uuid not null references organizations(id),
    route text not null,
    key text not null,
    request_hash bytea not null,
    response jsonb not null,
    created_at timestamptz not null,
    primary key (organization_id, route, key)
);
create table outbox_events (
    id uuid primary key,
    organization_id uuid not null references organizations(id),
    event_type text not null,
    payload jsonb not null,
    published_at timestamptz,
    attempts integer not null default 0,
    next_attempt_at timestamptz not null
);
create table audit_logs (
    id uuid primary key,
    organization_id uuid not null references organizations(id),
    actor_user_id uuid references users(id),
    action text not null,
    entity_type text not null,
    entity_id uuid,
    metadata jsonb not null,
    created_at timestamptz not null
);
create index accounts_tenant_idx on accounts(organization_id, id);
create index postings_account_cursor_idx on postings(account_id, created_at desc, id desc);
create index outbox_pending_idx on outbox_events(next_attempt_at) where published_at is null;
create index audit_tenant_cursor_idx on audit_logs(organization_id, created_at desc, id desc);
```

Database triggers reject updates or deletes on transfers and postings. Application code also exposes no mutation method for an existing posting. Balance projections are checked against posting sums during reconciliation.

## Transfer sequence

```mermaid
sequenceDiagram
    participant C as Client
    participant A as API
    participant S as Service
    participant D as PostgreSQL
    participant W as Outbox worker
    participant N as NATS JetStream
    C->>A: POST transfer + Idempotency-Key
    A->>S: authenticated tenant request
    S->>D: begin transaction
    S->>D: lock accounts in UUID order
    S->>D: check idempotency hash and overdraft
    S->>D: insert transfer, postings, audit, outbox
    D-->>S: commit
    S-->>A: stable response
    A-->>C: transfer id
    W->>D: claim pending outbox row
    W->>N: publish event with deduplication id
    N-->>W: acknowledgement
    W->>D: mark published
```

## Full repository tree

```text
capstone/ledgerly/
├── Cargo.toml
├── Cargo.lock
├── rust-toolchain.toml
├── Dockerfile
├── docker-compose.yml
├── Makefile
├── deny.toml
├── openapi.yaml
├── migrations/
│   ├── 0001_core.sql
│   └── 0002_immutable_ledger.sql
├── crates/
│   ├── domain/{Cargo.toml,src/lib.rs,src/money.rs,src/ledger.rs,src/tenant.rs,tests/}
│   ├── service/{Cargo.toml,src/lib.rs,src/transfer_service.rs,src/auth_service.rs,tests/}
│   ├── repository/{Cargo.toml,src/lib.rs,src/postgres.rs,src/ports.rs,tests/}
│   ├── platform/{Cargo.toml,src/lib.rs,src/config.rs,src/db.rs,src/telemetry.rs,src/errors.rs}
│   ├── api/{Cargo.toml,src/main.rs,src/routes.rs,src/state.rs,src/middleware.rs,tests/}
│   └── worker/{Cargo.toml,src/main.rs,src/outbox.rs,src/webhooks.rs,src/reconciliation.rs}
├── sqlx-data.json
└── docs/
    ├── architecture.md
    ├── threat-model.md
    ├── runbook.md
    └── adr/0001-crate-split.md
```

## File-by-file description

| File or group | Required responsibility and signatures | Must not contain |
|---|---|---|
| Workspace manifests and lockfiles | Declare edition 2024, inspected rust-version, members, and pinned binary dependencies. | Unreviewed dependency features or hand-edited lock entries. |
| domain/src/money.rs | Currency, Money, checked_add, checked_sub, and typed arithmetic errors. | I/O, async, database, or logging dependencies. |
| domain/src/ledger.rs | Posting, Transfer, balance invariant, and append-only domain rules. | SQL or broker calls. |
| domain/src/tenant.rs | OrganizationId, UserId, Role, membership authorization predicates. | HTTP extraction. |
| service/src/transfer_service.rs | Transfer command, idempotency policy, and a service method using repository ports. | SQL strings or framework handlers. |
| service/src/auth_service.rs | Registration, login, refresh rotation, and role checks through ports. | Password storage implementation details. |
| repository/src/ports.rs | Async traits for accounts, transfers, outbox, audit, users, and transactions. | Concrete web response types. |
| repository/src/postgres.rs | SQLx implementations, transactions, row locks, migrations, and tenant predicates. | Domain policy duplicated from service. |
| platform/src/config.rs | Typed environment configuration and validation. | Request-specific mutable state. |
| platform/src/db.rs | PostgreSQL pool and health check construction. | Business decisions. |
| platform/src/telemetry.rs | tracing subscriber, request IDs, metrics, and OpenTelemetry hooks. | Secrets or unbounded labels. |
| platform/src/errors.rs | Shared error mapping and safe public error shape. | Raw database details in responses. |
| api/src/routes.rs | Required routes, extractors, validation, response mapping, and limits. | Ledger arithmetic or direct SQL. |
| api/src/middleware.rs | Authentication, request IDs, size limits, rate limits, and timeout layers. | Role decisions that belong in service. |
| api/src/state.rs | Shared application state and dependency wiring. | Global mutable singletons. |
| api/src/main.rs | Config load, tracing setup, pool/broker setup, router startup, graceful shutdown. | Endpoint business logic. |
| worker/src/outbox.rs | Claim, publish at least once, deduplication id, retry, and mark published. | Silent event loss. |
| worker/src/webhooks.rs | Destination validation, encrypted secret use, HMAC signing, bounded retry and timeout. | SSRF-unsafe arbitrary requests. |
| worker/src/reconciliation.rs | Daily and on-demand checks with reports; no history rewriting. | Silent balance repair. |
| migrations/*.sql | Tables, constraints, indexes, immutable triggers, and migration order. | Destructive history edits. |
| sqlx-data.json | Committed offline query metadata generated by SQLx. | Stale metadata presented as current. |
| Dockerfile and compose | Multi-stage non-root API/worker image plus Postgres and NATS services. | Production secrets committed to source. |
| Makefile and CI workflow | Local quality commands and CI gates. | Marking blocked services as passed. |
| openapi.yaml | Required endpoints, schemas, auth, errors, and idempotency header. | Undocumented sensitive fields. |
| docs/architecture.md | Mermaid architecture diagram and dependency direction. | Circular layer dependencies. |
| docs/adr/0001-crate-split.md | Justification for domain, service, repository, platform, API, and worker split. | A generic template without tradeoffs. |
| docs/threat-model.md | Assets, trust boundaries, abuse cases, mitigations, residual risks. | Assumptions that secrets are harmless. |
| docs/runbook.md | Health, readiness, migration, incident, reconciliation, key rotation, and rollback procedures. | Instructions that rewrite ledger history. |

## Milestones

1. Domain Money: implement currency metadata, signed minor units, checked arithmetic, and property tests.
2. Schema: write migrations, constraints, indexes, immutable triggers, and offline query metadata.
3. Tenant model: organizations, users, memberships, roles, and tenant predicates.
4. Authentication: password hashing, access JWTs, refresh digest storage, rotation and replay detection.
5. Accounts and funding: account lifecycle, currency policy, funding workflow, and balance projection.
6. Transfers and locking: stable UUID lock order, overdraft checks, balanced postings, and transaction boundaries.
7. Idempotency: tenant and route scope, request hash comparison, replayed response, mismatch rejection.
8. History: stable timestamp and id cursor pagination with tenant filtering and deterministic ordering.
9. Outbox and broker: claim rows, publish at least once, deduplication IDs, retry and shutdown behavior.
10. Webhooks: encrypted secrets, rotation, HMAC signatures, SSRF destination validation, bounded retries and timeouts.
11. Audit and reconciliation: sensitive action log, per-currency sums, posting totals, projections, and incomplete operation reports.
12. Telemetry and deployment: request IDs, spans, metrics, health/readiness, Docker, compose, CI, and runbook.
13. Final quality gate: fmt, clippy, unit/property tests, real Postgres integration, parallel transfer balance test, audit/deny, OpenAPI review, and coverage target.

## Mid-capstone tasks

### Ledger invariant analysis

Given a transfer with one debit and one credit, prove that the sum of postings per currency is zero and identify which database constraint and service test enforce it.

### Failure timeline

Analyze a crash after database commit but before NATS acknowledgement. Explain why the outbox row remains pending, how deduplication prevents double effects, and what the operator observes.

### Tenant-boundary review

Review every account, transfer, posting, audit, webhook, and idempotency query. Demonstrate that an identifier from organization A cannot read or mutate organization B data, even when the caller knows the UUID.

## Acceptance checklist

- [ ] Money uses signed integer minor units, checked arithmetic, and no floating point.
- [ ] Domain has no I/O or async-runtime dependency.
- [ ] Every transfer has balanced immutable postings.
- [ ] Account locks use stable ordering and overdrafts are prevented.
- [ ] Idempotency is tenant- and route-scoped and rejects payload mismatches.
- [ ] Cursor history is stable and tenant filtered.
- [ ] Outbox publishing is at least once with deduplication IDs.
- [ ] Webhook secrets are encrypted at rest and payloads are HMAC-signed.
- [ ] SSRF validation, bounded retries, timeouts, and secret rotation are tested.
- [ ] Sensitive actions are audited.
- [ ] Reconciliation reports anomalies without modifying history.
- [ ] Health, readiness, metrics, graceful shutdown, request IDs, and spans work.
- [ ] Unit, property, integration, and concurrency tests pass against the required services.
- [ ] Docker, compose, CI, deny, audit, OpenAPI, threat model, and runbook are reviewed.
- [ ] Coverage target of at least 70 percent is met for domain and service crates.

## Further reading

- The Rust Book, Rustonomicon, Cargo Book, Rust API Guidelines, and Rust Design Patterns.
- Axum, Tokio, SQLx, async-nats, tracing, Prometheus, argon2, jsonwebtoken, secrecy, and tower-http documentation after registry access returns.
