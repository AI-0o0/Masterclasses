# Chapter 26 project: Nest advanced worker and request-boundary module

## Overview and learning goals

Build a NestJS module that demonstrates local domain events, a queue port, scheduled triggers, NATS JetStream publication boundaries, graceful worker draining, cache policy, logging/timeout/cache interceptors, CQRS command/query separation, API versioning, OpenAPI, health semantics, and provider-overridden Jest tests. Infrastructure is replaceable through ports; memory fakes do not pretend to verify Redis or NATS behavior.

After the project, you should be able to separate process-local notifications from durable work; design idempotent queue/event handling; override queue and cache tokens in Nest tests; reason about interceptors, cache scope, CQRS tradeoffs, readiness, versioning, and shutdown; and exercise a route with Supertest without exposing a public listener.

## Functional requirements

1. Publish a `transfer.created` local event and deliver it to a listener.
2. Deduplicate in-memory broker publication by stable event ID; document why this is test-only and why consumers remain idempotent.
3. Enqueue reconciliation at most once per tenant/date job ID.
4. Provide a cron trigger and directly callable worker method; no business SQL in the trigger.
5. Provide a JetStream adapter with a stable message ID, clearly marked unverified without NATS.
6. Implement `CachePort`, `MemoryCache`, `@Cacheable(ttlMs)`, and an interceptor. Cache only explicit reads; requests without verified tenant context bypass private caching.
7. Implement logging and timeout interceptors; explain that timeout is not guaranteed cancellation and logs must not leak secrets.
8. Expose a versioned report and health route; distinguish liveness from real readiness probes.
9. Provide command/query examples and a short CQRS decision note. Do not add event sourcing or a second database.
10. Use `Test.createTestingModule()` and `overrideProvider()` for queue/cache tokens; test the versioned route with Supertest and a fake trusted tenant context.
11. Stop accepting jobs during shutdown and await active work. Explain a production drain deadline.

## Non-functional requirements

Use ESM and strict TypeScript with NodeNext imports. Keep adapters behind explicit tokens. Production queues need bounded retries/concurrency, stable IDs, and a durable lease. Acknowledge only after durable effects and processed-event identity commit. Cache keys include verified tenant scope and response representation inputs; never derive authorization from query strings. Do not cache writes, errors, or balances without explicit invalidation and staleness guarantees. Tests use fakes and must not claim to verify external services or multi-replica scheduling.

## File structure

```text
ch26-nest-advanced/
├── package.json
├── tsconfig.json
├── README.md
├── src/
│   ├── app.module.ts
│   ├── cache.ts
│   ├── controllers.ts
│   ├── cqrs.ts
│   ├── health.ts
│   ├── http-documentation.ts
│   ├── interceptors.ts
│   ├── jobs.ts
│   ├── listener.ts
│   ├── main.ts
│   ├── messaging.ts
│   └── scheduler.ts
└── test/
    └── advanced.test.js
```

In this repository the learner-facing copy lives in `projects/ch26-nest-advanced/README.md`, while this file is the reference specification under `solutions/ch26/project/README.md`. The reference solution tree matches the source/test entries above; `dist/` is generated.

## File-by-file contract

| File                        | Responsibility and signatures                                                                                       | Must not contain                                          |
| --------------------------- | ------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------- |
| `package.json`              | ESM metadata; `typecheck`, `test`, `lint`, `format:check`, `build`; pinned Nest/RxJS/NATS/Jest                      | Secrets or unverified service claims                      |
| `tsconfig.json`             | Strict NodeNext, decorator metadata, source maps, `dist` output                                                     | Runtime business behavior                                 |
| `README.md`                 | This contract, milestones, commands, environment limits                                                             | Hidden implementations or credentials                     |
| `src/app.module.ts`         | `AppModule`; providers, controllers, token aliases, global interceptors                                             | Business SQL or environment secrets                       |
| `src/cache.ts`              | `CachePort.get/set/delete`, `CACHE_PORT`, `CACHE_TTL_METADATA`, `Cacheable(ttlMs)`, `MemoryCache`                   | Production Redis claims or untrusted tenant authorization |
| `src/controllers.ts`        | `ReportController.summary()`, `HealthController.live()`                                                             | Persistence, auth implementation, financial balance route |
| `src/cqrs.ts`               | `TransferReadModel.findById`, `GetTransferSummary.execute`, `TransferCommandPort.execute`, `CreateTransfer.execute` | Transport details, SQL or duplicated invariants           |
| `src/health.ts`             | Readiness-route seam and dependency-check explanation                                                               | Claims that a static demo proves service health           |
| `src/http-documentation.ts` | `configureHttpDocumentation(app)` enables URI versioning and Swagger                                                | Domain rules                                              |
| `src/interceptors.ts`       | `LoggingInterceptor`, `TimeoutInterceptor`, `CacheInterceptor`                                                      | Authorization decisions, secret logging, write caching    |
| `src/jobs.ts`               | `Job`, `JobQueue`, `JOB_QUEUE`, `MemoryJobQueue`, `ReconciliationWorker.requestRun/execute/stop`                    | Unbounded fire-and-forget work or durability claims       |
| `src/listener.ts`           | `TransferListener.handle(event)` for local event                                                                    | Durable-consumer guarantees                               |
| `src/main.ts`               | Bootstrap, OpenAPI, shutdown hooks, listen                                                                          | Business logic                                            |
| `src/messaging.ts`          | `DomainEvent`, `Broker`, `LocalEventPublisher`, `MemoryBroker`, `JetStreamBroker`, `createJetStreamBroker`          | Database transaction handling                             |
| `src/scheduler.ts`          | Daily schedule invokes callable worker method                                                                       | Reconciliation SQL or distributed lock claims             |
| `test/advanced.test.js`     | Event, dedup, provider override, cache/HTTP, TTL, timeout, shutdown tests                                           | Claims about services not started by tests                |

## Build milestones

1. Define `Broker`, `JobQueue`, and `CachePort` interfaces and injection tokens.
2. Implement memory adapters; test duplicate IDs, TTL, and tenant key isolation.
3. Wire the local event module and listener; document the loss-on-process-exit property.
4. Add a queue token and directly callable reconciliation worker.
5. Add the cron trigger and a stable tenant/date queue identity.
6. Implement logging and timeout interceptors; reason about completion, error, unsubscription, cancellation, and error mapping.
7. Add `@Cacheable` metadata and cache only an explicit safe GET, with verified tenant and representation inputs.
8. Add command/query classes and write a decision note saying whether the separation pays for itself here.
9. Configure URI versioning/OpenAPI and describe liveness versus dependency-backed readiness.
10. Override `JOB_QUEUE` and `CACHE_PORT` in `Test.createTestingModule`; exercise the versioned route with Supertest.
11. Test repeated shutdown and a blocked active job; document how the deadline leaves unfinished durable work recoverable.
12. Run Redis/BullMQ/NATS integration tests only in a service-enabled environment and record commands/versions.

## Acceptance criteria

```bash
npm run typecheck --workspace solutions/ch26/project
npm test --workspace solutions/ch26/project
npm run lint --workspace solutions/ch26/project
npm run format:check --workspace solutions/ch26/project
npm run build --workspace solutions/ch26/project
```

Tests cover event dispatch, broker duplicate suppression, queue override, cache override and a versioned HTTP request, TTL expiry, timeout behavior, and worker draining. No test may claim to verify Redis/BullMQ persistence, NATS redelivery, PostgreSQL readiness, or cluster-wide scheduling unless it connects to those real services.

**Environment status:** NATS binary is obtainable but no server is running; Docker and PostgreSQL are unavailable in the latest recorded environment check. Those integration paths are **written, unverified in this environment**.

## Stretch goals

- Add BullMQ with bounded concurrency, backoff/jitter, max attempts, and Redis integration tests.
- Add a durable NATS pull consumer that commits its idempotent database effect before acknowledgement; test process-crash redelivery.
- Add Redis cache invalidation via an outbox event and document the staleness budget.
- Add Terminus readiness probes for PostgreSQL and NATS with bounded timeouts and dependency-down tests.
- Add a timeout exception filter and propagate cancellation/query timeouts downstream.
- Compare a CRUD service to a CQRS projection and document projection recovery cost.
