# 26 · Nest Advanced Topics: Events, Workers, and Operations

## Overview

An HTTP handler is a poor place to do every kind of work. A request may need a fast response while reports, notifications, webhooks, reconciliation, or projection updates happen later. This chapter builds on Nest's modules, providers, lifecycle hooks, and request lifecycle from Chapter 23. It explains where in-process events end, how durable queues and the outbox pattern work, how to reason about retries and acknowledgements, and how to add caching, interceptors, scheduling, health checks, API documentation, versioning, shutdown, and realistic Nest tests.

The running example is a multi-tenant ledger service. Its API accepts transfer work; background workers publish events and run reconciliation; report reads may be cached. The sample adapters are intentionally in memory so the reference tests do not pretend to verify Redis, PostgreSQL, or NATS. Production boundaries and service tests are called out explicitly.

## Learning objectives

After this chapter you can:

- Explain the difference between an in-process event, a job queue, a broker, and an outbox.
- Describe at-least-once delivery, crash windows, deduplication, idempotency, retry policy, and acknowledgement boundaries.
- Put queue, cache, and broker dependencies behind provider tokens and override them with `Test.createTestingModule`.
- Use scheduled methods as triggers for callable application services rather than embedding business logic in cron callbacks.
- Explain how interceptors wrap handler execution and implement logging, timeout, and cache behavior with Nest/RxJS.
- Build cache keys that respect tenant boundaries, representation variation, expiry, and invalidation.
- Explain CQRS and decide when separate read/write models help versus when they add needless complexity.
- Distinguish liveness from readiness, document/version an API, and drain active work during shutdown.
- Write deterministic unit and HTTP end-to-end tests that use fake providers and state exactly what they do not verify.

## 1. Events: local notification versus durable work

A domain event describes a fact that has already happened, such as `transfer.created`. Nest's `@nestjs/event-emitter` is useful for process-local reactions: update an in-memory metric, invalidate a local cache, or notify another provider in the same process. It is not a durable queue. A process crash can lose an event, and another replica does not see the local emitter.

A broker such as NATS JetStream stores messages for consumers and can redeliver them. It still does not make the database transaction and broker publish one atomic operation. This failure window remains:

~~~mermaid
sequenceDiagram
    participant API
    participant DB as PostgreSQL
    participant N as NATS JetStream
    API->>DB: Commit transfer
    Note over API: process can crash here
    API->>N: Publish transfer.created
~~~

The outbox pattern closes the *lost-publication-request* gap: the transaction commits both the business change and an outbox row. A separate worker claims outbox rows and publishes them. The database transaction still does not include the broker; consequently a worker can publish successfully and crash before recording `published_at`. It may publish again after restart. Delivery is therefore at least once, not exactly once.

~~~mermaid
flowchart LR
  T[Transfer transaction] -->|atomic commit| D[(Transfer + outbox row)]
  D --> W[Outbox worker]
  W -->|stable event ID| B[(Durable broker)]
  B --> C[Consumer]
  C -->|effect + processed ID in one transaction| P[(Consumer database)]
~~~

Use a stable event identity and make each consumer idempotent. If consuming an event updates a database projection, persist the projection change and the processed-event marker in the same transaction. A process-local `Set` is useful for a small experiment but is not a production deduplication store.

### Predict the output 1

~~~js
const seen = new Set();
for (const id of ["transfer-8", "transfer-8"]) {
  if (seen.has(id)) console.log("duplicate", id);
  else { seen.add(id); console.log("apply", id); }
}
~~~

<details><summary>Answer and step-by-step reasoning</summary>

~~~text
apply transfer-8
duplicate transfer-8
~~~

The first loop sees an empty set, stores the ID, and applies the effect. The next loop sees that same ID and skips the effect. The trace models idempotency, but process memory disappears on restart; production consumers use a durable processed-message record or an inherently idempotent write.

</details>

### Predict the output 2

~~~js
const order = [];
async function publish() { order.push("publish"); return "ack"; }
async function markPublished() { order.push("mark"); }
await publish();
await markPublished();
console.log(order.join(" -> "));
~~~

<details><summary>Answer and step-by-step reasoning</summary>

~~~text
publish -> mark
~~~

`publish()` runs and resolves before the next `await` continues. Only after the broker acknowledgement does the worker mark the outbox row. If the broker accepted the event but the worker crashes before the mark commits, the row can be published again. That is why the stable ID and consumer deduplication are both required.

</details>

### Predict the output 3

~~~js
let committed = false;
let brokerReceived = false;
try {
  committed = true;
  throw new Error("stopped before publish");
  brokerReceived = true;
} catch {
  console.log("database committed", committed);
  console.log("broker received", brokerReceived);
}
~~~

<details><summary>Answer and step-by-step reasoning</summary>

~~~text
database committed true
broker received false
~~~

The exception occurs after the simulated database commit and before the publish statement. Directly publishing after commit has a lost-event window. Committing an outbox row in the same transaction ensures the intent to publish survives even if the process stops at this point.

</details>

> **Common misconception** A broker acknowledgement proves that every consumer applied the event. It normally proves only that the broker accepted or stored the message according to its acknowledgement contract.

> **Rule of Thumb** Put a stable ID, tenant ID, event type, schema version, and occurrence timestamp in an event envelope. Keep transport-specific headers outside the domain payload.

> **Interview Question** Why can a transactional outbox still deliver duplicates? **Model answer:** The worker may publish successfully, then crash before committing the database update that marks the outbox row published. On recovery it retries the row. At-least-once delivery plus an idempotent consumer is the practical design.

**Interview question:** When is a local event emitter appropriate? **Model answer:** For best-effort, process-local reactions where losing pending work on process exit is acceptable. Durable business work needs persisted intent and a retrying worker.

### Runnable experiment: duplicate delivery

<!-- source-file: solutions/ch26/examples/deduplication/run.ts -->

~~~ts
const delivered = new Set<string>();
const acknowledgements = ["event-1", "event-1", "event-2"];
let applied = 0;
for (const id of acknowledgements) {
  if (delivered.has(id)) continue;
  delivered.add(id);
  applied += 1;
}
console.log("received", acknowledgements.length);
console.log("applied", applied);
~~~

Expected output:

~~~text
received 3
applied 2
~~~

The experiment distinguishes deliveries from effects. The memory broker in the project demonstrates stable-ID deduplication but is not durable; the JetStream adapter passes the ID as the broker's message ID. Broker-side duplicate detection is a useful optimization, not a substitute for consumer idempotency.

### Mid-chapter task: choose the acknowledgement boundary

For a consumer that applies `transfer.created` to a read projection, list the operations and identify the crash window at each `await`. Requirements: identify the durable idempotency key; explain what happens if the process crashes after projection update but before acknowledgement; state which writes must share one database transaction. Hint: commit the projection and processed-event marker together, then acknowledge. Difficulty: Hard. Reference: [acknowledgement boundary](../../solutions/ch26/tasks/acknowledgement.md).

## 2. Queues, retries, and worker lifecycle

A queue stores *work to perform*, whereas an event records *a fact that occurred*. A job may be retried and may carry a command such as “reconcile tenant A for business date D.” A durable queue usually has a claim/lease or visibility timeout, attempt count, next-attempt timestamp, and terminal failure state. An in-memory queue is useful for local tests but loses queued work when the process exits.

~~~text
queued -> leased -> effect committed -> acknowledged
             |
            +-- transient error -> retry time -> queued
            +-- attempt limit -> terminal failure for operator review
~~~

A worker should:

1. Claim one item (or a bounded batch) and record ownership/lease expiry.
2. Validate the payload at the boundary; a TypeScript type does not validate a broker message at runtime.
3. Apply the operation idempotently, using a stable job/event ID.
4. Acknowledge only after the durable effect commits.
5. Retry only transient failures, with bounded exponential backoff and jitter; make permanent and exhausted failures visible.
6. Stop claiming work during shutdown, wait for active work to a deadline, then close the database and broker clients.

> **Warning** Acknowledging before the effect commits can lose work: the queue removes the message, then the process crashes before the database write. Acknowledging after the commit can create a duplicate on a crash, so the effect must be idempotent.

Retries need more than a delay. Set a maximum attempt count, randomize retry delays to avoid synchronized retry storms, cap the delay, and distinguish permanent errors (invalid payload, unsupported event version) from transient errors (temporary network outage). Do not retry a payment command blindly unless its idempotency key is stable and the receiver honors it.

### Predict the output: duplicate job request

~~~js
const ids = new Set();
function enqueue(id) {
  if (ids.has(id)) return "already queued";
  ids.add(id);
  return "queued";
}
console.log(enqueue("reconcile:tenant-a:2026-12-23"));
console.log(enqueue("reconcile:tenant-a:2026-12-23"));
~~~

<details><summary>Answer and step-by-step reasoning</summary>

~~~text
queued
already queued
~~~

The queue's stable job ID makes duplicate scheduling idempotent within this queue's identity scope. A durable queue must persist that uniqueness, and the actual reconciliation operation should also be safe to retry. Queue deduplication alone does not protect against duplicate work after expiry, deletion, or a second queue implementation.

</details>

In Nest, keep the scheduled trigger, job queue adapter, and application operation separate. The schedule should calculate the business date in an explicitly chosen timezone and enqueue or invoke an application service. It should not hold a database transaction open or contain report SQL. A cron expression is not a distributed lock: every replica may run it. Use a durable unique job key, database advisory lock, or another coordination mechanism when only one cluster-wide run is allowed.

The project exposes a `ReconciliationWorker.requestRun(tenantId, date)` method and a scheduled wrapper. Tests call the method directly instead of waiting for midnight. Its `stop()` method rejects new requests and waits for active operations. A production worker additionally needs a finite drain deadline and a policy for work that does not finish before that deadline: leave the lease to expire or explicitly release it for retry, then close resources.

### Mid-chapter task: failure timeline

Write a timeline for a worker that publishes an outbox message and then updates its row. Include failures before publish, after broker acceptance, before the row update commits, and after the row update. For each point state whether the message is lost, retried, or possibly duplicated. Difficulty: Medium. Reference: [acknowledgement boundary](../../solutions/ch26/tasks/acknowledgement.md).

## 3. Nest interceptors: logging, timeout, and cache

An interceptor wraps a handler's execution. Nest calls an interceptor before the handler; `next.handle()` returns an RxJS `Observable` for the handler result. Operators can observe, transform, time-limit, cache, or recover from that observable. The `finalize` operator runs when it completes, errors, or is unsubscribed. This is why an interceptor is suitable for cross-cutting behavior, while guards decide whether a request may proceed and pipes validate/transform arguments.

~~~mermaid
sequenceDiagram
    participant N as Nest
    participant L as Logging interceptor
    participant T as Timeout interceptor
    participant H as Handler
    N->>L: intercept(context, next)
    L->>T: next.handle()
    T->>H: invoke handler
    H-->>T: Observable result
    T-->>L: result or timeout error
    L-->>N: finalize log
~~~

Global interceptor order is the order in which Nest applies them. Interceptors nest like function wrappers: the first interceptor is outermost on the way in and its `finalize` happens after inner work unwinds. Keep ordering intentional. The deterministic experiment models this nesting.

<!-- source-file: solutions/ch26/examples/interceptor-order/run.ts -->

~~~ts
const trace: string[] = [];
const interceptor = async (name: string, next: () => Promise<unknown>) => {
  trace.push(`${name}:before`);
  try {
    return await next();
  } finally {
    trace.push(`${name}:after`);
  }
};
const timeout = (next: () => Promise<unknown>) => interceptor("timeout-guard", next);
const logging = (next: () => Promise<unknown>) => interceptor("logging", next);
const handler = async () => {
  trace.push("handler");
  return { status: "ok" };
};
const result = await timeout(() => logging(handler));
console.log(trace.join(" -> "));
console.log((result as { status: string }).status);
~~~

Expected output:

~~~text
timeout-guard:before -> logging:before -> handler -> logging:after -> timeout-guard:after
ok
~~~

The real Nest interceptors use RxJS rather than nested `async` functions. The experiment isolates the wrapper shape: the outer before-step happens first and the outer after-step happens last.

### Logging interceptor

A logging interceptor can record method, route template, request ID, outcome, and duration. Prefer a structured logger (the course uses Pino in earlier chapters) and log a route template instead of an arbitrary full URL, which may contain sensitive query parameters. Do not log authorization headers, cookies, password fields, raw request bodies, or payment secrets. Add the request ID from trusted request context rather than accepting an unvalidated value as a log-tracing authority.

Avoid logging only “request started” and “request completed” with no outcome: include success/error and duration. Avoid logging an exception twice if the exception filter and interceptor both own error reporting. The reference interceptor demonstrates lifecycle placement; a service should inject its configured logger instead of creating an unrelated logger per request.

~~~mermaid
sequenceDiagram
    participant R as Request
    participant I as LoggingInterceptor
    participant H as Handler
    R->>I: method, route, request ID
    I->>H: next.handle()
    alt success
      H-->>I: value
      I->>I: finalize: outcome=success, duration
    else error
      H-->>I: error
      I->>I: finalize: outcome=error, duration
    end
~~~

> **Common misconception** A logging interceptor should dump the entire request and response. That can leak credentials, personal data, and payment details; log a minimal allowlisted set of fields.

### Predict the output: logging finalization

~~~js
const log = [];
try {
  log.push("start");
  throw new Error("dependency failed");
} finally {
  log.push("finish");
}
~~~

<details><summary>Answer and step-by-step reasoning</summary>

The snippet throws `Error: dependency failed`, so it has no normal console output. The `finally` body still appends `finish` before the error propagates. An interceptor's `finalize` operator has the analogous cleanup/logging role: it runs on completion, error, or unsubscription. It does not convert the error into success.

</details>

> **Interview Question** Why use `finalize` for duration logging? **Model answer:** It runs for all terminal paths—success, error, and cancellation—so request duration isn't omitted when a handler fails.

> **Interview Question** What should a request log avoid? **Model answer:** Secrets and unnecessary personal or financial details, including authorization headers, cookies, passwords, raw bodies, and tokens.

> **Interview Question** Why log route templates instead of raw URLs? **Model answer:** Raw URLs may contain identifiers, tokens, or user-controlled query values and create unbounded metric/log cardinality. A route template is safer and more aggregatable.

### Mid-chapter task: logging policy

Write an allowlist for a transfer endpoint's structured request log. Include request ID, route template, status, duration, and a safe outcome classification; exclude token, idempotency secret material, and body fields. Explain which layer owns exception logging. Difficulty: Medium. Reference: document the policy in your project ADR.

## Timeout interceptor: a response deadline is not cancellation


A timeout bounds how long a handler may take before the HTTP layer fails the request. In RxJS, `timeout({ each: ms })` errors if the source does not emit within the interval. Map that specific `TimeoutError` to a deliberate HTTP response (often 504 for a gateway timeout, depending on service semantics) in an exception filter; do not turn every error into a timeout response. A timeout only stops waiting at the HTTP boundary. It does not necessarily cancel database queries or side effects already running. Propagate an `AbortSignal` or use driver-level query timeouts where cancellation is required.

A timeout also does not make writes safe to repeat. The client might receive a timeout after a transfer has committed but before the response arrives. Write endpoints still require idempotency keys.

### Caching interceptor

Caching is safest for reads whose result can be reused. In the example, a method is opted in with `@Cacheable(ttlMs)`, then `CacheInterceptor` builds a key from tenant, HTTP method, URL, and `Accept`, checks the `CachePort`, runs the handler on a miss, and stores its successful value for a TTL. The injected cache port keeps Redis or an in-memory fake outside the interceptor's policy.

<!-- source-file: solutions/ch26/examples/cache-policy/run.ts -->

~~~ts
const cache = new Map<string, unknown>();
const tenant = "tenant-a";
const request = { method: "GET", path: "/v1/accounts/7", accept: "application/json" };
const key = `${tenant}:${request.method}:${request.path}:${request.accept}`;
cache.set(key, { balanceMinor: "2500" });
console.log("same tenant", cache.has(key));
console.log("other tenant", cache.has(`tenant-b:${request.method}:${request.path}:${request.accept}`));
console.log("post is cacheable", ["GET", "HEAD"].includes("POST"));
~~~

Expected output:

~~~text
same tenant true
other tenant false
post is cacheable false
~~~

A cache key is part of the authorization boundary. For tenant data, use the verified tenant identity, never a tenant ID supplied only by a query parameter. Include every representation input that can change the response (for example locale or a relevant `Accept` value). If a cacheable private route lacks a verified tenant principal, bypass caching or reject the request; never fall back to a shared `public` key. The minimal reference route is deliberately public and illustrative, not a model for caching financial balances.

Do not cache writes, errors, authorization failures, or responses that vary by user unless the key includes the complete safe identity scope. Be careful with `Set-Cookie`, `Authorization`, `Cache-Control`, `Vary`, conditional requests, and downstream HTTP caches. Invalidate or version cached entries after mutations. TTL is a maximum staleness bound, not a correctness guarantee. A stale account balance or authorization decision can be a security/financial defect, so do not cache those without an explicit consistency and invalidation design.

> **Common misconception** “The URL is the cache key.” The same URL can return different data for different tenants, principals, locales, or accepted representations.

> **Rule of Thumb** Start with no cache. Cache an explicitly opted-in, safe read only after identifying its scope, invalidation event, TTL, and acceptable stale-data window.

### Predict the output: cache key scope

~~~js
const key = (tenant, path) => `${tenant}:${path}`;
console.log(key("tenant-a", "/accounts/7") === key("tenant-b", "/accounts/7"));
console.log(key("tenant-a", "/accounts/7") === key("tenant-a", "/accounts/7"));
~~~

<details><summary>Answer and step-by-step reasoning</summary>

~~~text
false
true
~~~

The tenant ID participates in the key, so otherwise-identical paths in separate organizations do not collide. This only works if the tenant value came from a verified authentication/membership boundary. A tenant string from untrusted input does not establish authorization.

</details>

> **Interview Question** Why might a timeout interceptor still leave a database query running? **Model answer:** RxJS timing out unsubscribes from the response observable, but cancellation depends on the handler and database driver. The application must propagate cancellation or use database-side timeouts; an HTTP timeout alone only bounds how long the caller waits.

> **Interview Question** Where should cache invalidation happen? **Model answer:** At a well-defined write boundary after durable commit, ideally via a versioned key or a durable event/outbox if invalidation must survive process failure. Do not invalidate before commit and then assume the write succeeded.

## 4. CQRS: separate commands and queries only when it helps

Command Query Responsibility Segregation separates operations that change state (commands) from operations that return data (queries). A command handler enforces invariants and coordinates a transaction. A query handler reads a projection shaped for a particular screen or report. CQRS does *not* require microservices, event sourcing, separate databases, or a message broker. It can be as small as separate `CreateTransfer` and `GetTransferSummary` application classes over one PostgreSQL database.

<!-- source-file: solutions/ch26/examples/cqrs-separation/run.ts -->

~~~ts
const queries = new Map<string, { id: string; status: string; version: number }>([
  ["transfer-1", { id: "transfer-1", status: "settled", version: 3 }],
]);
function getTransfer(id: string) {
  return queries.get(id);
}
console.log("query", getTransfer("transfer-1")?.status);
const command = { type: "transfer.cancel", transferId: "transfer-1" };
console.log("command", command.type);
console.log("query state unchanged", getTransfer("transfer-1")?.version);
~~~

Expected output:

~~~text
query settled
command transfer.cancel
query state unchanged 3
~~~

The snippet models the distinction: reading returns a projection; constructing a command does not mutate it. A real command handler validates the command, checks current state, persists the transition atomically, and emits a durable event if other projections need updating.

### When CQRS helps

- Read and write models have meaningfully different shapes or performance needs.
- A complex domain benefits from explicit command boundaries and invariant ownership.
- Read-heavy workloads need denormalized projections, and the team can operate their update pipeline.
- The application already needs event-driven projection updates and accepts eventual consistency explicitly.

### When CQRS is overkill

- A small CRUD service has one simple model and ordinary indexed queries are adequate.
- Separate handlers only add indirection without clearer policies or test seams.
- The team cannot explain how projections recover, rebuild, or handle duplicate/out-of-order events.
- The product requires immediate read-after-write consistency but the proposed separate projection is eventually consistent.

CQRS is an organizational pattern, not an excuse to duplicate business rules. The command side owns invariants; query projections are disposable/read-optimized views. For money-moving commands, the database transaction and idempotency boundary remain explicit. Do not split a transfer into an eventually consistent debit command followed by an unrelated credit command.

> **Interview Question** Does CQRS require event sourcing? **Model answer:** No. Commands and queries can be separated in application code while both use the same relational database. Event sourcing is a different persistence choice that stores state transitions as the primary record.

### Mid-chapter task: choose the simplest architecture

For a small ledger service with 12 tables, list three read endpoints and two write commands. Decide whether separate handlers are useful, whether separate read storage is justified, and what consistency each endpoint promises. Identify one point at which CQRS would become worthwhile. Difficulty: Medium. Reference: create your decision record alongside the project; compare it with the tradeoffs above.

## 5. Scheduling, health, OpenAPI, versioning, and shutdown

Scheduling is a trigger, not a job system. `@Cron` invokes a provider method inside each running process. If three API replicas run the same schedule, all three may invoke it. Use a unique durable job identity or distributed coordination when a cluster-wide singleton run is required. Keep the actual use case directly callable so unit tests do not sleep until the clock reaches a particular time.

API versioning makes supported contract changes visible. Nest's URI versioning places the version in the path (for example, `/v1/reports/summary`). OpenAPI describes the public contract and lets tooling generate clients or validate schema drift. It is documentation, not runtime validation: DTO pipes and guards still enforce input and access policy. Ensure documentation does not expose internal schemas or endpoints accidentally.

Liveness and readiness answer different operational questions:

- **Liveness:** is this process alive enough that the orchestrator should keep it running? It usually should not fail just because PostgreSQL is temporarily unavailable; otherwise dependency outages can trigger restart storms.
- **Readiness:** can this instance serve its advertised work now? It should check required dependencies such as PostgreSQL or the broker, with bounded timeouts.

During graceful shutdown, first stop advertising readiness and stop accepting new work. Then stop claiming queue items, drain active HTTP requests and jobs up to a configured deadline, and close broker/database resources. A stuck downstream must not keep the process alive forever. If the deadline expires, leave unacknowledged durable work recoverable by lease expiry or explicit release.

~~~text
SIGTERM -> mark unready -> stop accepting/claiming -> drain active work -> close DB and broker -> exit
~~~

> **Common misconception** Readiness should keep returning success during a required database outage. If the service cannot do its advertised work without that database, it is not ready.

> **Idiomatic way** Use Nest lifecycle hooks for resource startup/shutdown, a scheduler provider only for triggering, and an application method for the operation itself.

### Mid-chapter task: stop a worker cleanly

Implement or inspect `stop()` so that it stops new work, waits for active work, and is safe when called more than once. Add a test where a job is blocked on a deferred promise: call `stop()`, verify it remains pending, release the job, then verify stop resolves and subsequent work is rejected. State how a production deadline changes the behavior. Difficulty: Medium. Reference: [worker shutdown](../../solutions/ch26/tasks/worker-shutdown.md).

## 6. Testing advanced Nest code

Nest's `Test.createTestingModule()` builds the same provider graph used by the application, but in a test-controlled module. `overrideProvider(TOKEN).useValue(fake)` replaces one dependency before the module is compiled. This allows a test to exercise the real use case while replacing Redis, NATS, timers, or databases. The override must use the actual injection token: overriding a concrete class will not replace a provider injected through a symbol token.

For HTTP end-to-end tests:

1. Build a testing module that imports the real application module or a test-focused module.
2. Override external provider tokens (`CACHE_PORT`, `JOB_QUEUE`, database, broker) before `.compile()`.
3. Create a Nest application; use `app.init()` without listening on a public port.
4. Exercise routes through Supertest using `app.getHttpServer()`.
5. Close the app/module in `finally` or test cleanup so timers and connections do not leak.
6. Keep assertions explicit about what is fake. A fake cache test does not prove Redis atomicity, expiry, eviction, or cluster behavior.

The Chapter 26 reference tests verify local event delivery, in-memory broker deduplication, a queue-token override, a cache-token override through a versioned HTTP route, and timeout-interceptor behavior. The test uses a fake cache and queue; it does not connect to NATS or Redis. A production project should also add contract/integration tests against a real broker/cache, redelivery tests, health dependency tests, and shutdown deadline tests.

### Predict the output: override versus production provider

~~~js
const provider = { name: "real" };
const testOverride = { name: "fake" };
const selected = testOverride ?? provider;
console.log(selected.name);
~~~

<details><summary>Answer and step-by-step reasoning</summary>

~~~text
fake
~~~

The test chooses the fake dependency in place of the real provider. Nest's override API does this at module-compilation time, before the dependent provider is instantiated. It does not mutate the production provider or prove the real adapter works.

</details>

### Project: Nest advanced worker and request-boundary module

Complete the [Chapter 26 project specification](../../solutions/ch26/project/README.md). The project exercises local event delivery, queue and cache ports, retry/acknowledgement reasoning, worker shutdown, tenant-safe cache policy, interceptor composition, CQRS decision-making, a versioned HTTP endpoint, and provider-overridden Jest tests. It deliberately uses memory adapters for deterministic tests; NATS JetStream and Redis/BullMQ integration remain separate environment-dependent work.

## Recap

- Local events are process-scoped; durable work needs persisted intent and a retrying consumer.
- An outbox makes database state and publication intent atomic, but publishing remains at least once.
- Consumers make effects and deduplication records atomic, then acknowledge.
- Queue retries need stable identities, bounded attempts, backoff/jitter, and visible terminal failures.
- Scheduling triggers a callable use case; it is not a distributed lock or durable queue.
- Interceptors wrap handler observables; logging, timeout, and cache behavior are cross-cutting policies with different failure semantics.
- Cache keys must include authorization scope and representation inputs; stale financial data needs explicit consistency rules.
- CQRS separates command and query responsibilities; it does not require event sourcing or separate databases.
- Readiness checks serving ability; liveness checks process health; shutdown stops intake and drains work before closing dependencies.
- `Test.createTestingModule` provider overrides produce useful tests but do not verify the real infrastructure adapter.

## Self-check quiz

1. Predict the output of the duplicate-ID experiment. Why is a process-local set not sufficient for a production consumer?
2. The broker accepts a message, then the worker crashes before updating the outbox row. What delivery behavior should the consumer expect, and what makes it safe?
3. Why should an HTTP timeout not be treated as proof that a write did not happen?
4. What information must a tenant-scoped cache key include, and where must the tenant identity come from?
5. What does `overrideProvider(JOB_QUEUE).useValue(fake)` verify, and what does it leave unverified?

<details><summary>Answers</summary>

1. It prints `received 3` and `applied 2`; production deduplication must survive process restart, so store the processed ID durably with the effect.
2. The outbox worker may publish again: at-least-once delivery. The consumer makes its effect idempotent and commits its processed-ID record atomically with the effect.
3. The handler or database operation may continue and commit after the client times out. The client may retry, so writes need an idempotency key and cancellation must be explicit.
4. Include verified tenant scope, method/path, and relevant representation inputs such as `Accept` or locale. The tenant comes from authenticated authorization context, not an untrusted query parameter.
5. It tests code against the queue port using a fake provider. It does not verify persistence, locking, retries, Redis/BullMQ behavior, broker delivery, or production service configuration.

</details>

## Further reading

- [Nest events](https://docs.nestjs.com/techniques/events), [queues](https://docs.nestjs.com/techniques/queues), and [task scheduling](https://docs.nestjs.com/techniques/task-scheduling)
- [Nest interceptors](https://docs.nestjs.com/interceptors), [caching](https://docs.nestjs.com/techniques/caching), and [exception filters](https://docs.nestjs.com/exception-filters)
- [Nest testing](https://docs.nestjs.com/fundamentals/testing), especially testing modules and provider overrides
- [Nest OpenAPI](https://docs.nestjs.com/openapi/introduction), [versioning](https://docs.nestjs.com/techniques/versioning), [health checks](https://docs.nestjs.com/recipes/terminus), and [lifecycle events](https://docs.nestjs.com/fundamentals/lifecycle-events)
- [NATS JetStream concepts](https://docs.nats.io/nats-concepts/jetstream), [Nest BullMQ integration](https://docs.nestjs.com/techniques/queues), and the official Redis/BullMQ documentation
- [Transactional outbox pattern](https://microservices.io/patterns/data/transactional-outbox.html), [CQRS pattern](https://martinfowler.com/bliki/CQRS.html), and [PostgreSQL transaction isolation](https://www.postgresql.org/docs/current/transaction-iso.html)
- [RxJS timeout](https://rxjs.dev/api/operators/timeout), [finalize](https://rxjs.dev/api/operators/finalize), and [Node.js process signals](https://nodejs.org/api/process.html#signal-events)
