# Chapter 26 learner project: advanced Nest workers and request policies

Build the Chapter 26 reference service from the specification in [`../../solutions/ch26/project/README.md`](../../solutions/ch26/project/README.md). You are responsible for implementing the contract; use the chapter's examples to understand the concepts, not as a substitute for writing the project.

## Required outcomes

Your project must demonstrate:

- Local event delivery and a clear boundary between in-process events and durable work.
- A queue port and callable reconciliation operation, with stable tenant/date job IDs.
- At-least-once messaging reasoning: crash windows, acknowledgements, idempotency, retry bounds, and terminal failures.
- Logging, timeout, and opt-in cache interceptors, including the warning that timeouts are not cancellation.
- A cache policy that cannot reuse one tenant's private response for another tenant; no financial-balance caching without explicit consistency and invalidation design.
- CQRS command/query separation plus a concise decision record explaining whether it is worthwhile for this service.
- URI versioning, OpenAPI, liveness/readiness semantics, and a shutdown/drain policy.
- Jest tests using `Test.createTestingModule()`, `overrideProvider()` for queue/cache ports, and Supertest for at least one versioned HTTP route.

## Constraints

Use strict TypeScript, ESM, Nest's default Jest tooling, and explicit provider tokens for interfaces. Use memory adapters for deterministic tests. Do not report Redis/BullMQ, PostgreSQL, or NATS as verified unless you ran integration tests against those services. Do not cache writes/errors, log secrets, or claim a cron expression coordinates replicas.

## Build order

Follow the 12 milestones in the reference specification: define ports; write memory adapters; wire local events; implement the callable worker; add the cron trigger; implement interceptors; add tenant-aware cache metadata and policy; add CQRS decision; configure docs/versioning/health; override provider tokens in tests; test worker drain; then add optional service-backed integration tests.

## Acceptance

Run the typecheck, test, lint, format, and build commands in the reference specification from the repository root. Record the actual test count and output. In the current recorded environment, Redis/PostgreSQL/Docker are not available and NATS is not running, so those service-backed checks must be marked **written, unverified in this environment**.

## Stretch

1. Add BullMQ with bounded concurrency and retry/backoff policies.
2. Add an outbox-backed cache invalidation flow with a documented stale-data budget.
3. Add Terminus checks for Postgres and NATS, then test ready/unready behavior against real dependencies.
