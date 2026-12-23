# Ledgerly Capstone Milestones

Ledgerly is deliberately scoped like a real freelance engagement: a client hands you the whole problem, not a sequence of exercises. The full scope stays as specified in Chapter 20. These milestones do not shrink it. They cut it into deliverable checkpoints, the way you would demo progress to a client and get paid in stages. Each milestone ends with something runnable and verifiable, never with "code written but nothing works yet".

Estimated total effort remains 80 to 120 focused hours. The ranges below assume the earlier chapters are done and PostgreSQL, Docker, and NATS are new but not first contact. If a milestone overruns its range by half again, stop and write down why before continuing; that note is part of the deliverable, exactly as a client update would be.

## How to use this plan

- Finish a milestone's acceptance criteria before starting the next one. Later milestones assume earlier invariants hold.
- Demo each milestone to yourself out loud, as if to a client: what works, what does not yet, what the next checkpoint proves.
- Keep the repository green at every checkpoint: go test ./... and go vet ./... pass before you call a milestone done.
- The mapping column ties each milestone back to the numbered list in Chapter 20, so nothing from the original specification is dropped.

## Milestone 1: Money and schema foundations (8 to 12 hours)

Chapter 20 steps: 1, 2, 3.

Deliverable: a module that boots, validates its configuration, connects to PostgreSQL through Compose, applies migrations, and a Money type that cannot represent an invalid amount.

Acceptance criteria:

- Money rejects currency mismatch, zero and negative transfer amounts, and addition or subtraction overflow, with table-driven tests for each boundary.
- docker compose up starts PostgreSQL; the migration runner applies versioned migrations under an advisory lock and is safe to run twice.
- Schema exists for organizations, users, memberships, currencies, and accounts, with tenant-scoped indexes from the Chapter 20 schema table.
- Missing or invalid environment configuration fails at startup with an error naming the variable, before any listener opens.

Client demo: show the test suite proving money rules, then apply migrations against an empty database live.

## Milestone 2: Identity, tenancy, and roles (12 to 18 hours)

Chapter 20 steps: 4, 5.

Deliverable: registration creates a tenant with a first admin; login returns a short-lived JWT and a rotating refresh token; every protected route enforces tenant membership and role.

Acceptance criteria:

- Passwords hashed with Argon2id; refresh tokens stored as digests only and rotated atomically, so a replayed refresh token fails.
- JWT verification checks signing method, issuer, audience, and expiry; an expired or tampered token returns 401, a valid token with the wrong role returns 403.
- Cross-tenant access returns 404 rather than leaking existence; tests cover admin, operator, auditor, and customer permission sets.
- Request IDs, strict body size limits, and one consistent error shape on every route.

Client demo: register two tenants and prove neither can see or touch the other's resources.

## Milestone 3: Accounts and balances (6 to 10 hours)

Chapter 20 steps: 6.

Deliverable: account creation for supported currencies, tenant and ownership scoped lookup, and a balance projection that starts at zero and only moves through ledger postings.

Acceptance criteria:

- Creating an account with an unsupported currency fails validation; the internal clearing account is unique per tenant and currency.
- GET account and GET balance enforce the same tenant and ownership rules as Milestone 2, including the customer read-only view.
- No endpoint can set a balance directly; the only path that changes available_minor is the transfer transaction in Milestone 4.

Client demo: create accounts in two currencies and show that balances cannot be edited through the API.

## Milestone 4: The transfer transaction (16 to 24 hours)

Chapter 20 steps: 7, 8.

Deliverable: the heart of Ledgerly. A transfer commits balanced debit and credit postings, updates projections, and writes audit and outbox rows in one PostgreSQL transaction, and retrying it cannot move money twice.

Acceptance criteria:

- POST /v1/transfers requires Idempotency-Key; same key and same payload replays the stored response, same key and different payload returns 409, and uniqueness is scoped by tenant and route.
- Account rows are locked in stable ID order; concurrent opposite-direction transfers complete without deadlock, proven by a parallel invariant test.
- Overdraft is rejected inside the transaction; after many parallel requests no non-internal account is negative and every transfer's debits equal its credits.
- Ledger entries are append-only; a direct UPDATE or DELETE against the table fails at the database level.
- Audit and outbox rows exist for every committed transfer and for no rolled-back transfer.

Client demo: fire duplicate and concurrent transfer requests and show balances, postings, and replay behavior. This is the milestone a real client would scrutinize; spend the hours here.

## Milestone 5: History and pagination (6 to 8 hours)

Chapter 20 steps: 9.

Deliverable: transfer lookup and account transaction history with stable cursor pagination that a frontend can consume.

Acceptance criteria:

- Pagination orders by (created_at, id) and remains stable while new transfers are inserted between page requests; offset pagination is not used.
- History is tenant-scoped and ownership-checked; a customer sees only explicitly owned resources.
- Page size has a documented maximum and invalid cursors return a validation error, not a 500.

Client demo: page through a seeded account history while inserting transfers, with no duplicates or gaps.

## Milestone 6: Events and webhooks (12 to 18 hours)

Chapter 20 steps: 10, 11.

Deliverable: the worker publishes outbox events to NATS JetStream with stable deduplication IDs, and delivers signed webhooks with bounded retries.

Acceptance criteria:

- The worker claims outbox rows with FOR UPDATE SKIP LOCKED; killing the worker mid-publish produces at most a duplicate with the same event ID, never a lost event.
- Webhook secrets are encrypted at rest with AES-GCM under an injected key; deliveries sign timestamp plus body with HMAC-SHA256 and a receiver can verify.
- Endpoint registration requires HTTPS and rejects private addresses; delivery has a timeout, capped attempts, and exponential backoff recorded per delivery.
- A failing endpoint does not block other endpoints or the outbox loop.

Client demo: register a webhook receiver, make a transfer, verify the signature, then break the receiver and show bounded retries.

## Milestone 7: Reconciliation and observability (8 to 12 hours)

Chapter 20 steps: 12, 13.

Deliverable: a read-only reconciliation job plus the operational surface: health, readiness, metrics, structured logs, and graceful shutdown for both binaries.

Acceptance criteria:

- Reconciliation reports unbalanced transfers, projection mismatches, and stale pending events; it never mutates postings or balances, proven by a test that injects a mismatch in a scratch database.
- GET /health is liveness only; GET /ready checks PostgreSQL and NATS; GET /metrics exposes Prometheus metrics with bounded label cardinality.
- API and worker shut down gracefully on SIGTERM within a deadline, draining in-flight work.
- Logs carry request IDs and never contain passwords, bearer tokens, or webhook secrets.

Client demo: corrupt a projection in a scratch copy, run reconciliation, and show the alert without silent repair.

## Milestone 8: Hardening and handover (12 to 18 hours)

Chapter 20 steps: 14, 15.

Deliverable: the handover package a freelancer owes at the end: tests, CI, documentation, and rehearsed failure procedures.

Acceptance criteria:

- Unit, Testcontainers integration, concurrency, and race suites pass; domain and service coverage is at least 70 percent.
- go vet, lint, and govulncheck run in CI on the same commands documented for local use.
- OpenAPI describes endpoints, roles, and the idempotency header accurately against the running service.
- Dockerfile and Compose build both binaries as non-root; the full stack passes the Chapter 20 acceptance commands from a clean checkout.
- Architecture records, threat model, and runbook exist and match the implementation; backup restore, stuck outbox, and key rotation procedures have been rehearsed at least once.
- The README states plainly that this is a learning system requiring production review before handling real funds.

Client demo: clean checkout, one command to a running stack, then a failure drill from the runbook.

## Scope guardrails

These milestones preserve the full Chapter 20 specification. If time runs short, the honest freelance move is to renegotiate scope in writing, for example deferring webhooks to a phase two, not to quietly drop idempotency, tenant scoping, or reconciliation. The invariants in Milestone 4 are the product; everything else is negotiable sequencing.
