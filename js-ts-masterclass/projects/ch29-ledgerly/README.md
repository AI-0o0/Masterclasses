# Chapter 29 project — Ledgerly

Build an enterprise-style, multi-tenant fintech ledger with NestJS and strict TypeScript.

## Goal

Implement a production-shaped money-movement backend whose correctness survives retries, concurrent transfers, worker crashes, and partial delivery. The reference implementation is in `capstone/ledgerly`; learners should implement the same public contracts independently before comparing solutions.

## Required architecture

- `packages/domain`: framework-free checked `bigint` money, balanced postings, transfer policy, ports, and property-style tests.
- `packages/contracts`: runtime schemas for every untrusted HTTP payload.
- `packages/platform`: PostgreSQL/`pg`, checksummed migrations, least-privilege roles, NATS JetStream, webhook security, metrics, and request context.
- `apps/api`: Nest HTTP edge, authentication, authorization, rate/request limits, health/readiness, OpenAPI, and tenant-scoped reads.
- `apps/worker`: outbox leases and at-least-once publication, webhook delivery, retries, graceful shutdown, and UTC reconciliation.

## Functional requirements

1. Store money as checked integer minor units internally and decimal strings over JSON; reject overflow, non-positive amounts, and currency mismatches.
2. Model organizations, users, memberships, roles, accounts, transfers, immutable postings, idempotency records, audit logs, outbox events, webhooks, deliveries, and reconciliation runs.
3. Put `tenant_id` on every tenant-owned row and enforce composite tenant-aware foreign keys plus tenant predicates in every query.
4. Hash passwords with Argon2id. Issue short-lived access JWTs and rotate opaque refresh tokens stored only as digests; detect token-family reuse.
5. Execute transfers in one PostgreSQL transaction: claim tenant/route/key idempotency, compare a canonical request hash, lock accounts in stable order, validate ownership/status/currency/funds, write projections, postings, audit, outbox, and the replay response.
6. Return the stored response on an identical retry and a conflict on a payload mismatch.
7. Publish outbox events at least once with stable event IDs and consumer deduplication. Do not hold database locks across network calls.
8. Encrypt webhook secrets at rest, sign exact payload bytes with HMAC-SHA256, validate HTTPS destinations against SSRF, use timeouts, bounded exponential retry, jitter, and rotation.
9. Reconcile projections, posting totals, incomplete transfers, and delivery state under repeatable read. Report discrepancies; never rewrite ledger history.
10. Provide `/health`, `/ready`, `/metrics`, auth, account, transfer, history, webhook, and audit routes with authorization and OpenAPI documentation.

## Non-functional requirements

Use strict ESM TypeScript, parameterized SQL, separate API/worker/migration roles, bounded input and metrics labels, request IDs, structured redacted logs, tracing hooks, graceful shutdown, Docker Compose, CI, architecture/threat/runbook documentation, and tests for failure paths. Target at least 70% domain/application coverage.

## Milestones

1. Money and posting invariants.
2. Schema, migrations, immutable triggers, and role permissions.
3. Tenant membership and negative isolation tests.
4. Password/JWT/refresh rotation and reuse detection.
5. Account and explicit funding/settlement workflow.
6. Atomic locking transfer and projection updates.
7. Idempotency replay and mismatch behavior.
8. Cursor transaction history.
9. Outbox, JetStream, leases, and deduplication.
10. Webhooks, signatures, SSRF checks, retries, and rotation.
11. Reconciliation, audit, health, metrics, and shutdown.
12. Containers, OpenAPI, runbook, integration, concurrency, and recovery checks.

## Acceptance

```bash
make -C capstone/ledgerly init
npm run typecheck --workspaces --if-present
npm run lint --workspaces --if-present
npm run format:check --workspaces --if-present
npm run test --workspaces --if-present
npm run build --workspaces --if-present
make -C capstone/ledgerly integration
make -C capstone/ledgerly spec
```

The integration command requires Docker/PostgreSQL/NATS. Verify tenant isolation, identical replay, mismatch conflict, concurrent transfers, refresh rotation, webhook delivery, reconciliation discrepancy reporting, migration checksums, readiness, and graceful shutdown. Record unavailable external-service checks explicitly rather than treating unit tests as integration evidence.

## Stretch goals

Add PostgreSQL row-level security, a durable inbox table, signed settlement-provider receipts, dead-letter replay tooling, and a formal load test for lock contention.
