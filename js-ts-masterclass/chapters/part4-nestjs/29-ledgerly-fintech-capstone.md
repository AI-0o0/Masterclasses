# 29 · Ledgerly: Enterprise Fintech Backend Capstone

## Overview

Ledgerly is the course capstone: a multi-tenant money movement platform built with NestJS, PostgreSQL, `pg`, Drizzle-compatible migrations, NATS JetStream, and a framework-free TypeScript domain. The system is intentionally designed around failure: requests can be retried, workers can crash after publishing, clients can time out after a commit, and two transfers can race. The implementation must preserve money and tenant invariants through those events.

This is a production-style educational system, not a licensed banking core. The engineering lessons are real: model money as integer minor units, make the ledger append-only, lock rows in a stable order, persist publication intent in the same transaction as business state, scope every query by tenant, and expose discrepancies instead of silently repairing history.

## Learning objectives

After this capstone you can:

- Explain a double-entry ledger, its sign convention, and its database invariants.
- Implement checked `bigint` money with currency metadata and safe JSON boundaries.
- Design tenant-aware schemas and prove isolation with negative tests.
- Build access and rotating refresh-token authentication with Argon2 and `jose`.
- Execute a transfer atomically with idempotency, stable row locks, postings, audit, and outbox state.
- Explain why at-least-once delivery requires consumer deduplication.
- Protect webhook delivery with encryption at rest, HMAC signatures, timeouts, retries, and SSRF checks.
- Run reconciliation that reports discrepancies without rewriting history.
- Operate API and worker processes with readiness, metrics, request context, graceful shutdown, and a deployment runbook.
- Review an enterprise change for transaction, concurrency, security, and observability risks.

## 1. Start with invariants, not controllers

Ledgerly uses the sign convention **debit decreases a customer wallet and credit increases it**. A transfer from account A to account B for 1250 USD minor units creates:

~~~text
A: debit  1250 USD
B: credit 1250 USD
sum(debits) = sum(credits)
A.balance_minor -= 1250
B.balance_minor += 1250
~~~

The account projection is a performance-oriented read model. The postings are the immutable source of transfer history. They must agree, but reconciliation never changes old postings to make a projection appear correct.

~~~mermaid
flowchart TD
  Command[Validated transfer command] --> Domain[Pure transfer policy]
  Domain --> SQL[One PostgreSQL transaction]
  SQL --> Idem[Claim tenant/route/key]
  SQL --> Locks[Lock account rows in ascending ID order]
  Locks --> Rules[Verify tenant, currency, status, funds]
  Rules --> State[Transfer + balances + postings]
  State --> Audit[Audit record]
  State --> Outbox[Outbox event]
  Audit --> Commit[Commit]
  Outbox --> Commit
  Commit --> Worker[Worker publishes later]
~~~

The critical invariant is stronger than “the endpoint returned 201”:

1. Every posted transfer has exactly one debit and one credit posting.
2. The two postings have the same positive amount and currency.
3. The posting accounts belong to the same tenant and match the transfer.
4. A customer cannot debit another customer’s account.
5. A successful transfer cannot overdraw an account.
6. A retry with the same tenant, route, key, and request hash returns the stored result.
7. A same key with a different payload is a conflict.
8. Ledger postings, audit history, and posted transfers cannot be updated or deleted by the serving role.

### Predict the output 1

~~~ts
const amount = 9007199254740993n;
console.log(amount.toString());
console.log(JSON.stringify({ amount }));
~~~

<details><summary>Answer and explanation</summary>

~~~text
9007199254740993
TypeError: Do not know how to serialize a BigInt
~~~

`bigint` preserves the exact integer, unlike an unsafe `number`. JSON has no bigint primitive, so the second statement throws. Ledgerly converts minor units to decimal strings at the HTTP boundary.

</details>

### Predict the output 2

~~~ts
const events = new Set<string>();
for (const id of ["evt-9", "evt-9"]) {
  if (events.has(id)) console.log("skip");
  else { events.add(id); console.log("apply"); }
}
~~~

<details><summary>Answer and explanation</summary>

~~~text
apply
skip
~~~

The first delivery stores the stable event ID. The second delivery is a duplicate. A process-local set demonstrates the rule but disappears on restart; a real consumer stores the ID with its effect in one durable transaction.

</details>

### Predict the output 3

~~~ts
const rows = ["a", "b"].sort();
const locks = ["account-10", "account-2"].sort();
console.log(rows.join(""), locks.join(","));
~~~

<details><summary>Answer and explanation</summary>

~~~text
ab account-10,account-2
~~~

String sorting is lexicographic. Database lock order must be a clearly defined total order, generally UUID/text ascending or numeric ID ascending. Every concurrent transfer follows the same order; otherwise transfer A can lock X then wait for Y while transfer B locks Y then waits for X.

</details>

> **Common misconception** A balanced ledger means the business operation is correct. It can still be cross-tenant, wrong-currency, unauthorized, duplicated, or overdrafted. Test all invariants together.

> **Rule of Thumb** Treat an invariant as a property of every reachable database state, not merely a validation in one controller.

> **Interview Question** Why keep both postings and an account balance? **Model answer:** Postings provide an append-only audit trail and reconstructable history; the balance is a projection for efficient reads. Reconciliation detects divergence.

### Runnable experiment: Money is an integer boundary

The domain package exports `createMoney`, `addMoney`, `subtractMoney`, and `serializeMoney`. Run its tests from the repository root. They check exact bigint arithmetic, currency mismatch, overflow, serialization, and balanced posting construction. The output is test-runner output rather than a golden timing result.

### Mid-capstone task: ledger invariant analysis

Given a transfer with two credits, a posting in EUR for a USD transfer, and a projection that differs from the postings, identify which invariant fails, which database constraint or application test should catch it, and whether reconciliation should repair it. **Difficulty: Easy.** Reference answer: `solutions/ch29/tasks/ledger-invariants.md`.

## 2. Repository architecture

The repository separates policy from infrastructure. The domain package has no Nest imports, decorators, PostgreSQL imports, network calls, or environment reads. It accepts a command, creates postings, and calls a port. The platform package owns PostgreSQL and NATS adapters. The API owns HTTP/authentication/authorization. The worker owns outbox publication, webhook delivery, and scheduled reconciliation.

~~~mermaid
flowchart LR
  HTTP[Nest API] --> Contracts[contracts: Zod boundary schemas]
  HTTP --> Domain[domain: pure policies and ports]
  HTTP --> Platform[platform: pg, NATS, config, telemetry]
  Worker[Nest worker] --> Platform
  Worker --> Domain
  Platform --> Postgres[(PostgreSQL)]
  Platform --> NATS[(NATS JetStream)]
~~~

The reference implementation is under `capstone/ledgerly`. Its enterprise tree is:

~~~text
capstone/ledgerly/
├── .env.example
├── .gitignore
├── Dockerfile
├── docker-compose.yml
├── Makefile
├── README.md
├── apps/
│   ├── api/
│   │   ├── README.md
│   │   ├── package.json
│   │   ├── tsconfig.json
│   │   ├── src/
│   │   │   ├── app.module.ts
│   │   │   ├── accounts.service.ts
│   │   │   ├── auth.service.ts
│   │   │   ├── authorization.ts
│   │   │   ├── controllers.ts
│   │   │   ├── http.ts
│   │   │   ├── main.ts
│   │   │   ├── openapi.ts
│   │   │   ├── tokens.ts
│   │   │   └── webhooks.service.ts
│   │   └── test/api.e2e.test.js
│   └── worker/
│       ├── README.md
│       ├── package.json
│       ├── tsconfig.json
│       ├── src/
│       │   ├── app.module.ts
│       │   ├── main.ts
│       │   ├── outbox.worker.ts
│       │   ├── reconciliation.service.ts
│       │   ├── scheduler.ts
│       │   └── tokens.ts
│       └── test/worker.test.js
├── packages/
│   ├── contracts/
│   │   ├── package.json
│   │   ├── tsconfig.json
│   │   └── src/{index.ts,contracts.test.ts}
│   ├── domain/
│   │   ├── package.json
│   │   ├── tsconfig.json
│   │   └── src/{index.ts,ledger.ts,money.ts,transfer.ts,domain.test.ts}
│   └── platform/
│       ├── package.json
│       ├── tsconfig.json
│       ├── migrations/0001_ledgerly.sql
│       ├── migrations/0002_settlement.sql
│       └── src/{config.ts,index.ts,logger.ts,metrics.ts,migrate.ts,nats-broker.ts,pg-transfer-store.ts,platform.test.ts,request-context.ts,webhook-security.ts}
└── docs/
    ├── adr/001-boundaries.md
    ├── architecture.md
    ├── openapi.json
    ├── runbook.md
    └── threat-model.md
~~~

### File-by-file contract

| File | Responsibility and exported signatures | Must not contain |
|---|---|---|
| `domain/money.ts` | `createMoney`, `addMoney`, `subtractMoney`, `serializeMoney`, `Money`, `Currency` | HTTP, SQL, floats, Nest |
| `domain/ledger.ts` | `createTransferPostings`, `isBalanced`, `Posting` | database writes |
| `domain/transfer.ts` | `TransferUseCase.execute`, `TransferStore`, `TransferFailure` | framework decorators or I/O |
| `domain/domain.test.ts` | domain and property-style invariant tests | infrastructure assumptions |
| `contracts/index.ts` | Zod schemas and inferred request types | authentication or database access |
| `platform/config.ts` | `parseConfig(process.env)` and `LedgerlyConfig` | defaults for secrets |
| `platform/pg-transfer-store.ts` | `PgTransferStore.executeAtomic(command, postings)` | HTTP status mapping |
| `platform/nats-broker.ts` | `EventBroker`, JetStream and memory implementations | business authorization |
| `platform/webhook-security.ts` | encryption, HMAC, destination validation, bounded POST | accepting private destinations |
| `platform/migrate.ts` | advisory-lock migration runner | serving requests |
| `platform/request-context.ts` | `runWithRequestContext` and `currentRequestContext` | tenant authorization decisions |
| `api/controllers.ts` | REST route handlers and status mapping | raw password/hash logic or transaction SQL |
| `api/auth.service.ts` | register/login/refresh token family rotation | returning password hashes or raw token digests |
| `api/authorization.ts` | JWT verification, principal and role guards | trusting tenant headers |
| `api/accounts.service.ts` | tenant-scoped account and cursor reads | cross-tenant queries |
| `api/webhooks.service.ts` | validate, encrypt and audit webhook registration | sending webhooks in a request transaction |
| `api/http.ts` | request ID, rate/request limits, tracing, logging, Swagger | financial state changes |
| `worker/outbox.worker.ts` | leases, publish, webhook retries, graceful drain | holding a database lock over HTTP |
| `worker/reconciliation.service.ts` | repeatable-read discrepancy report | modifying postings to “fix” totals |
| `worker/scheduler.ts` | UTC schedule trigger | reconciliation business logic |
| `platform/migrations/*.sql` | schema, triggers, roles and settlement function | destructive unreviewed production changes |
| `Dockerfile` | multi-stage non-root image | secrets in build layers |
| `docker-compose.yml` | local API/worker/Postgres/NATS topology | production credentials |
| `docs/*` | architecture, threat model, runbook, OpenAPI, ADR | undocumented operational assumptions |

## 3. PostgreSQL schema and tenant boundary

Every tenant-owned table has `tenant_id`. Tenant-aware foreign keys prevent a row from referencing an account or membership from another organization. Application predicates remain necessary: a foreign key proves existence, not that the current actor is authorized.

The primary tables are:

| Table | Important invariants | Important indexes |
|---|---|---|
| `organizations` | normalized name unique | normalized name |
| `users` | normalized email unique | normalized email |
| `memberships` | tenant/user primary key; role check | user+tenant, tenant+role |
| `refresh_tokens` | unique digest; expiry; family | active family partial index |
| `accounts` | currency/status checks; projection bounds; tenant-owner FK | tenant/owner/currency |
| `transfers` | positive amount; same-tenant/same-currency account FKs; immutable | tenant/time/id |
| `ledger_postings` | positive amount; append-only; transfer/account FKs | tenant/account/time, transfer |
| `idempotency_records` | tenant/route/key primary key; request hash | expiry |
| `audit_logs` | append-only sensitive-action history | tenant/time/id |
| `outbox_events` | stable event ID; pending lease fields | pending partial index |
| `webhooks` | encrypted secret; enabled flag | tenant/enabled |
| `webhook_deliveries` | unique webhook/event; retry state | pending retry |
| `reconciliation_runs` | one run per business date | status/time |

A simple `CHECK` cannot aggregate sibling postings. Ledgerly combines application checks, immutable triggers, deferred pair checks, restricted database roles, and reconciliation. A trigger must be tested for transaction ordering and failure behavior; a trigger that checks too early can reject the first posting before its matching second posting exists.

### Runnable database experiment

With Docker running:

~~~bash
cd capstone/ledgerly
make init
make up
~~~

`make init` creates local random values in an ignored `.env`. `make up` builds the image, starts PostgreSQL and NATS, runs the migration service, and waits for API readiness. Inspect the database role and migration ledger:

~~~bash
set -a; . ./.env; set +a
PGPASSWORD="$PG_PASSWORD" psql "postgres://postgres@127.0.0.1:${PG_PORT:-55429}/ledgerly" -c \
  "SELECT name, checksum FROM schema_versions ORDER BY name;"
~~~

The exact checksum is environment-independent for a given file, but output includes the generated checksum and is not a stored golden fixture. Never run an educational migration command against production without a reviewed backup and rollback plan.

> **Common misconception** Row-level security, foreign keys, and controller checks are interchangeable. They defend different boundaries. Ledgerly uses explicit tenant predicates and composite keys; a production deployment may add RLS as a defense in depth after testing every connection-pool/session setting.

### Mid-capstone task: tenant-boundary review

Trace `tenantId` from JWT verification to an account balance query, transfer locks, audit insertion, and outbox selection. Find one query that would still be dangerous if the controller were accidentally bypassed. Add a negative integration test where tenant A presents tenant B’s UUID. **Difficulty: Medium.** Reference answer: `solutions/ch29/tasks/tenant-review.md`.

## 4. Authentication and authorization

Passwords are hashed with Argon2id and never stored as reversible data. Access JWTs are short-lived and contain user, tenant, role, issuer, audience, issued-at, and expiry. Refresh tokens are high-entropy opaque values. Only their SHA-256 digests are stored. Rotation locks the token row, revokes the consumed token, and inserts the next token in the same transaction. Reuse of a revoked token revokes its family.

Authorization has two layers:

1. **Authentication:** verify the signature and claims, then construct a principal from verified claims.
2. **Authorization:** check role and resource ownership/tenant membership at the operation boundary.

A role guard alone cannot protect an account route: an operator may be allowed to read accounts in its tenant while a customer may read only its own account. Never accept `tenantId`, `role`, or actor identity from a request body as authoritative.

## 5. Transfer transaction and concurrency

The transfer transaction deliberately has no remote HTTP, NATS publish, password hashing, or unbounded computation inside it. Its shape is:

~~~sql
BEGIN;
-- Claim tenant + route + idempotency key and lock the record.
-- Compare the canonical request hash.
-- Lock both accounts in ascending ID order.
-- Check ownership, status, currency, and funds.
-- Insert posted transfer, debit and credit postings.
-- Update projections and versions.
-- Insert audit and outbox records.
-- Save the response for replay.
COMMIT;
~~~

The stable order avoids a common deadlock cycle. PostgreSQL still can abort a transaction for other conflicts, so retry only errors proven safe to retry and retain idempotency. A client timeout after commit is not evidence of rollback; the next request with the same key must replay the committed response.

### Failure timeline

~~~mermaid
sequenceDiagram
  participant C as Client
  participant A as API
  participant DB as PostgreSQL
  participant W as Worker
  participant N as NATS
  C->>A: transfer + key
  A->>DB: BEGIN / lock / write state
  DB-->>A: COMMIT
  A--xC: timeout after commit
  W->>DB: claim outbox
  W->>N: publish event ID
  N-->>W: ack
  W--xDB: crash before mark published
  W->>N: publish same event ID again
  N-->>W: deduplicated/accepted
  C->>A: retry same key
  A->>DB: replay stored response
~~~

At-least-once outbox delivery means a crash can produce a duplicate publish. NATS message IDs and consumer-side deduplication reduce duplicate effects, but the consumer must still be idempotent. Webhook delivery is also at least once: the destination uses `x-ledgerly-event-id` and verifies the HMAC before applying an event.

> **Interview Question** Why not publish to NATS inside the database transaction? **Model answer:** The broker and database do not share one atomic transaction. Holding a DB transaction over network I/O increases lock duration and still leaves failure windows. Persist the outbox intent, commit, then publish asynchronously.

### Mid-capstone task: failure timeline

For each crash point in the sequence, state whether the client retries, the outbox worker retries, or reconciliation reports the state. Identify the stable ID that prevents a duplicate money movement. **Difficulty: Medium.** Reference answer: `solutions/ch29/tasks/failure-timeline.md`.

## 6. Outbox, webhooks, and broker operations

The worker claims rows with `FOR UPDATE SKIP LOCKED`, converts a lease into a durable event envelope, publishes with the outbox ID as the NATS deduplication ID, and then marks the row published. It never holds the claim transaction while calling NATS. If marking published fails after publish, the lease expires and the event is attempted again.

Webhook secrets are encrypted using AES-256-GCM with a key supplied by configuration. Payloads are signed with HMAC-SHA256 over the exact bytes sent. Destination validation requires HTTPS, disallows credentials and redirects, resolves DNS, and rejects private/reserved IPv4 ranges. The actual POST pins the resolved address for the request to reduce DNS rebinding risk; production deployments should also account for IPv6, proxy behavior, egress firewalls, and DNS policy.

Retry policy includes timeout, attempt count, exponential backoff, jitter, last error, and terminal `dead_at`. A 400 response is usually permanent; a 429, 5xx, timeout, or network failure is generally retryable. The policy must be explicit and observable.

## 7. Audit, reconciliation, and observability

Sensitive actions produce an audit record in the same transaction where possible. Audit history is append-only. Logs use request IDs and tenant context but must redact passwords, refresh tokens, webhook secrets, and authorization headers. Metrics use bounded labels (`currency`, `outcome`), never user IDs or arbitrary URLs. Traces should carry a transfer ID only when policy permits and should not contain secrets.

Reconciliation runs at UTC business-date boundaries under `REPEATABLE READ`. It compares:

- account projections to signed posting sums;
- debit and credit totals by tenant and currency;
- completed transfers with exactly two postings;
- pending transfers and stale leases;
- outbox and webhook terminal failures;
- unexpected system/clearing account balances.

A discrepancy produces a report and alert. An operator investigates and records a correction as a new domain event; history is not silently edited.

## 8. Deployment and operations

The capstone Compose stack has separate API, worker, migration, PostgreSQL, and NATS roles. The image is multi-stage, runs as `node`, drops Linux capabilities, uses a read-only filesystem, and receives secrets at runtime. The migration service is a one-shot job with an advisory lock. API and worker use different database roles. The API must be ready only after database and broker checks pass; liveness should describe process health, not every dependency outage.

Shutdown order:

1. mark the process unready;
2. stop accepting new HTTP work or outbox claims;
3. finish in-flight requests/jobs within the grace period;
4. flush logs and metrics where required;
5. drain NATS and close pools;
6. exit zero on normal termination.

The grace period must exceed the application drain deadline plus propagation and close-time budget. A forced kill can leave an outbox lease, which is safe only because the lease expires and the operation is idempotent.

## 9. Required API surface

| Method | Route | Security and behavior |
|---|---|---|
| GET | `/health` | process liveness |
| GET | `/ready` | database and broker readiness |
| GET | `/metrics` | Prometheus text; protect at ingress |
| POST | `/v1/auth/register` | creates organization/admin; Argon2 |
| POST | `/v1/auth/login` | access + rotating refresh token |
| POST | `/v1/auth/refresh` | token-family rotation/reuse detection |
| POST | `/v1/accounts` | tenant account; explicit funding policy |
| GET | `/v1/accounts/:id` | tenant/ownership authorization |
| GET | `/v1/accounts/:id/balance` | string minor units |
| POST | `/v1/transfers` | `Idempotency-Key`; atomic transfer |
| GET | `/v1/transfers/:id` | tenant-scoped transfer read |
| GET | `/v1/accounts/:id/transactions` | stable cursor pagination |
| POST | `/v1/webhooks` | admin/operator; encrypted secret |
| GET | `/v1/audit-logs` | admin/auditor only |

## 10. Capstone milestones

1. Build pure `Money`, checked arithmetic, currency mismatch, and JSON string boundaries.
2. Implement domain posting construction and invariant/property tests.
3. Apply schema migrations, append-only triggers, composite tenant foreign keys, roles, and migration checksums.
4. Add organization, user, membership, and negative tenant-isolation tests.
5. Add Argon2 login, short access tokens, digest refresh storage, rotation, reuse detection, and audit events.
6. Add account creation and an explicit external-funding/settlement workflow.
7. Implement transfer locking in stable order, overdraft prevention, status/currency/ownership checks, postings, projections, audit, and outbox.
8. Implement idempotency hash/replay/mismatch tests and client-timeout reasoning.
9. Add cursor history ordered by `(created_at,id)` with tenant filtering.
10. Add NATS JetStream and in-memory broker adapters, leases, deduplication, and worker shutdown.
11. Add encrypted webhooks, HMAC signatures, destination validation, timeout, bounded retries, and secret versioning.
12. Add reconciliation, discrepancy reports, audit queries, request IDs, metrics, tracing hooks, health, and readiness.
13. Add container security, migration job, Compose, OpenAPI, CI, architecture docs, threat model, and runbook.
14. Run the final quality gate: unit, property, integration, e2e, concurrent transfers, coverage, build, Docker, and recovery tests.

## Chapter project specification

### Requirements

Implement the full Ledgerly repository described above. Money amounts are bigint minor units internally and strings in JSON. No implicit currency conversion is allowed. The domain cannot import Nest or I/O. PostgreSQL is the source of transactional truth; raw SQL is required for locking-critical transfer paths. Drizzle may be used for typed noncritical queries and migration tooling. NATS JetStream is the production broker and an in-memory broker is required for tests.

### Non-functional requirements

Validate all untrusted input at runtime. Use parameterized SQL, least-privilege roles, bounded request bodies, rate limiting, structured logs, request IDs, metrics with bounded cardinality, OpenTelemetry hooks, graceful shutdown, retries with jitter, timeouts, and no secrets in logs/images. Test failure paths, not only the happy path. Target at least 70% domain/application coverage.

### Acceptance commands

~~~bash
make -C capstone/ledgerly init
npm run typecheck --workspaces
npm run lint --workspaces
npm run format:check --workspaces
npm test --workspaces
npm run build --workspaces
make -C capstone/ledgerly up
curl --fail http://127.0.0.1:3029/health
curl --fail http://127.0.0.1:3029/ready
make -C capstone/ledgerly down
~~~

Expected health responses are JSON with `status: "ok"` and `status: "ready"`. Docker/PostgreSQL/NATS commands must be reported from actual runs. A test that uses the memory broker does not prove JetStream operation.

### Stretch goals

- Add PostgreSQL row-level security and compare it with explicit tenant predicates.
- Add a dedicated settlement service and signed provider receipt ingestion.
- Add a consumer-side inbox table and replay tooling for dead-letter events.

## Recap

- Enterprise financial correctness starts with invariants and failure analysis.
- Domain policy stays pure while adapters own I/O and framework integration.
- Tenant IDs belong in schema keys, predicates, authorization context, tests, and logs.
- Money is checked bigint minor units with explicit currency metadata.
- Transfers lock accounts in stable order and commit business state, audit, idempotency, and outbox together.
- Outbox and webhook delivery are at least once; stable IDs and idempotent consumers are mandatory.
- Reconciliation reports history inconsistencies without rewriting history.
- Separate migration, API, worker, and database roles reduce operational blast radius.
- Readiness, bounded shutdown, observability, and runbooks are part of correctness.

## Self-check quiz

1. What are the debit and credit postings for a 250 EUR transfer from A to B?
2. Why does idempotency scope include route and tenant, not only the key?
3. What happens if the worker crashes after NATS acknowledges but before `published_at` is written?
4. Why must the webhook POST pin a validated destination instead of validating one DNS lookup and letting `fetch` resolve later?
5. Why does reconciliation report rather than update a mismatched account balance?

<details><summary>Answers</summary>

1. Debit A 250 EUR and credit B 250 EUR; both totals equal and A decreases while B increases under Ledgerly’s convention.
2. The same client key can safely be reused on different routes or by different tenants; scoping prevents collisions and cross-tenant replay.
3. The lease eventually expires and the event can publish again. The stable event ID and idempotent consumer make the duplicate safe.
4. DNS can return a private address or change between validation and connection. Pinning the validated address reduces rebinding risk; egress controls remain defense in depth.
5. Editing history hides evidence and can destroy auditability. The system records a discrepancy and requires a controlled correction event or operator procedure.

</details>

## Further reading

- [PostgreSQL transactions and isolation](https://www.postgresql.org/docs/current/transaction-iso.html), [explicit locking](https://www.postgresql.org/docs/current/explicit-locking.html), constraints, triggers, roles, and `pg_advisory_xact_lock`
- [NATS JetStream](https://docs.nats.io/nats-concepts/jetstream), message deduplication, consumers, acknowledgements, and retention
- [NestJS](https://docs.nestjs.com/), [Swagger](https://docs.nestjs.com/openapi/introduction), [terminus](https://docs.nestjs.com/recipes/terminus), and lifecycle hooks
- [OWASP SSRF prevention](https://cheatsheetseries.owasp.org/cheatsheets/Server_Side_Request_Forgery_Prevention_Cheat_Sheet.html)
- [Transactional outbox](https://microservices.io/patterns/data/transactional-outbox.html), [idempotent consumer](https://microservices.io/post/microservices/patterns/2020/10/16/idempotent-consumer.html), and [OpenTelemetry](https://opentelemetry.io/docs/)
- Chapters 15, 19, 20, 21, 22, 24, 25, 26, 27, and 28 of this course
