# Chapter 26 project: Nest advanced worker foundations

Build a Nest module that handles domain events, schedules reconciliation work, abstracts a durable job queue and NATS JetStream broker, exposes API documentation, and supports graceful shutdown.

## Functional requirements

1. Publish a transfer-created local event and handle it with an event listener.
2. Deduplicate memory broker publication by stable event ID.
3. Enqueue a reconciliation job once by stable tenant/date ID.
4. Provide a Nest schedule entry point and an on-demand reconciliation method.
5. Provide a JetStream adapter with a stable message ID and an in-memory broker for tests.
6. Enable URI API versioning, OpenAPI, and Nest shutdown hooks in the app composition root.

## Non-functional requirements

Use interfaces at broker and job boundaries, bound retries and concurrency in real workers, acknowledge broker messages only after durable handling, and drain the worker before shutdown. Redis, NATS, and PostgreSQL service integration are not contacted by this project test; those adapters remain unverified here.

## File structure

```text
ch26-nest-advanced/
├── package.json
├── tsconfig.json
├── src/
│   ├── app.module.ts
│   ├── http-documentation.ts
│   ├── jobs.ts
│   ├── listener.ts
│   ├── main.ts
│   ├── messaging.ts
│   └── scheduler.ts
└── test/
    └── advanced.test.js
```

## File-by-file contract

- package.json: Nest advanced integrations, NATS split client, Jest, and scripts.
- tsconfig.json: strict NodeNext and decorator metadata settings.
- src/messaging.ts: DomainEvent, Broker, local publisher, memory deduplicating broker, and JetStream adapter. It must not own database transactions.
- src/listener.ts: transfer-created event consumer. It must be idempotent for externally delivered events.
- src/jobs.ts: Job, JobQueue, memory queue, and reconciliation use case. It must not hide unbounded concurrency.
- src/scheduler.ts: daily schedule trigger only. It must not contain reconciliation SQL.
- src/app.module.ts: composes event, scheduler, and worker providers.
- src/http-documentation.ts: versioning and Swagger setup. It must not alter domain behavior.
- src/main.ts: application bootstrap, OpenAPI setup, and shutdown hook enablement.
- test/advanced.test.js: tests event delivery and in-memory deduplication. It must not connect to Redis, NATS, or Postgres.

## Build guide

1. Define the Broker and JobQueue ports.
2. Implement memory adapters and test deduplication first.
3. Add the local EventEmitter2 module for in-process events.
4. Add the daily scheduler as a trigger that enqueues work instead of running a long report inline.
5. Add a BullMQ adapter when Redis is available; preserve the same queue port and job ID policy.
6. Add JetStream streams/consumers and stable publish IDs; test acknowledgements and redelivery against NATS.
7. Add OpenAPI, versioning, health indicators, and shutdown draining.

## Acceptance criteria

```bash
npm install
npm run typecheck
npm test
npm run lint
npm run format:check
npm run build
```

All commands pass with two Jest tests. Real Redis/BullMQ, NATS JetStream, and service health integrations are written as extensions and unverified in this environment.

## Stretch goals

- Implement a BullMQ queue adapter with retry/backoff and a Redis integration test.
- Add a NATS durable pull consumer that acknowledges only after database commit.
- Add cache invalidation, timeout/logging interceptors, and a Terminus readiness check.
