# 26 · Nest Advanced Topics: Events, Workers, and Operations

## Overview

This chapter moves work that does not belong in the HTTP request path into event handlers and workers. It distinguishes an in-process event from a durable message and connects Nest listeners, queues, scheduled work, NATS JetStream, OpenAPI, health checks, shutdown, and tests. In a payment system, a database commit must not be confused with successful delivery to another system.

## Learning objectives

- Distinguish in-process events from durable broker messages.
- Explain at-least-once delivery and make consumers idempotent.
- Put queue and broker implementations behind a port.
- Make scheduled work callable directly from deterministic tests.
- Document, monitor, and stop a Nest service deliberately.

## Events and the durable-delivery boundary

Nest event listeners decouple work inside one process. A process exit loses work that has not been persisted. PostgreSQL and a broker do not share one transaction, so publishing after a database commit can leave a gap. The outbox pattern records the domain change and an event row in one database transaction; a worker publishes that row later.

~~~text
HTTP use case ─► database transaction ─► outbox row ─► worker ─► durable broker
                       atomic                         at least once
local EventEmitter ─► listeners in this process only; lost on process exit
~~~

Use a stable event ID as a broker deduplication ID. Still make consumers idempotent: a worker can publish successfully, lose its acknowledgement, and publish the same event again. Consumers must store a processed-event marker or make the effect naturally idempotent.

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

The first delivery records the ID; the second skips its effect. A production consumer stores this marker durably, not in a process-local Set.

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

Output: publish -> mark. The mark follows the broker acknowledgement. A crash after broker acceptance but before the database mark permits another publish. This is at-least-once delivery, so use a stable identity and deduplicate.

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

The database and broker are separate systems. Committing an outbox row with the business update leaves durable work for a later worker after a process failure.

</details>

> **Common misconception** A broker acknowledgement proves every consumer applied the event. It only confirms broker acceptance.

> **Rule of Thumb** Give an event a stable ID, tenant, type, schema version, and occurrence time. Keep transport metadata out of the domain payload.

> **Interview Question** Why use an outbox with a durable broker? **Model answer:** The database commit and broker publish are separate operations. An outbox row committed with the business update prevents a committed update from losing its publication request. Publication may repeat, so consumers deduplicate.

**Interview question:** When is a local event emitter appropriate? **Model answer:** For process-local reactions where losing pending work during shutdown is acceptable, such as a metric or cache hint. Durable business work needs an outbox or durable queue.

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

The input has three deliveries but only two unique effects. The memory broker demonstrates this behavior in tests; the JetStream adapter passes the ID as a message deduplication ID.

## Queues, retries, and acknowledgement

A worker should claim a job, record a lease or processing state, and acknowledge only after the effect is durable. Retry only failures that could succeed later. Bound attempts, use backoff with jitter, store the next-attempt time, and make exhausted work visible for inspection. An in-memory queue helps tests but loses work on process exit.

~~~text
queued ─► leased ─► effect committed ─► acknowledged
             │
             ├── transient error ─► retry time ─► queued
             └── attempt limit ─► terminal failure for review
~~~

> **Warning** Acknowledging before committing the effect creates a loss window: the process may acknowledge, then crash before the effect is durable.

### Mid-chapter task: choose the acknowledgement boundary

For a worker that applies a transfer-created event to a projection, list the operations and identify the crash window at each await. Requirements: name the durable idempotency key, explain duplicate delivery, and state when acknowledgement may happen. Hint: commit the projection and processed-event marker together. Difficulty: Hard. Reference: [acknowledgement boundary](../../solutions/ch26/tasks/acknowledgement.md).

## Scheduling, health, documentation, and shutdown

Use Nest scheduling only as a trigger; the scheduled method should call the same application service that a test can invoke directly. A scheduler trigger is not a distributed lock. Multiple replicas need a database claim or coordination method. OpenAPI describes the public HTTP contract, and URI versioning makes API versions visible to callers.

Liveness asks whether a process should be restarted. Readiness asks whether it can accept advertised work now. During graceful shutdown, mark the service unready, stop claiming jobs, drain active requests and jobs, then close database and broker connections. Add a maximum drain period so a stuck dependency cannot block termination forever.

~~~text
SIGTERM ─► mark unready ─► stop job claims ─► drain active work ─► close DB and broker
~~~

> **Common misconception** Readiness should stay successful during a required database outage. Readiness should indicate whether the service can do its advertised work.

> **Idiomatic way** Keep lifecycle hooks responsible for resource startup and shutdown. Keep the application operation callable without the scheduler.

**Interview question:** What differs between liveness and readiness? **Model answer:** Liveness says whether a process is alive enough to keep running. Readiness says whether it can serve traffic now. A dependency outage can fail readiness without requiring a restart.

### Mid-chapter task: stop a worker cleanly

Add a stop method that stops new claims and waits for active work. Requirements: an active job completes, no new job starts after stop, and repeated stop calls are safe. Hint: track the accepting state separately from active promises. Difficulty: Medium. Reference: [worker shutdown](../../solutions/ch26/tasks/worker-shutdown.md).

## Testing and chapter project

Nest tests compile a testing module and replace infrastructure with fakes. Jest is Nest's default test runner; Vitest has a different configuration and matcher API, while the testing goal remains the same. Test the callable reconciliation operation rather than waiting for a real clock schedule.

Build an events and background-jobs module with a local event listener, broker port, memory and JetStream adapters, bounded in-memory test queue, and callable reconciliation worker. The full tree, file responsibilities, signatures, build guide, and acceptance commands are in [the project specification](../../solutions/ch26/project/README.md).

The NATS package declaration currently conflicts with TypeScript exact optional-property checking. The project uses skipLibCheck to retain strict checks on source while not checking installed dependency declarations. Broker integration is unverified until run against a NATS JetStream service.

## Recap

- Local events are process-scoped; durable work needs persistence.
- The outbox writes a business change and publication request atomically.
- At-least-once delivery requires idempotent consumers.
- Acknowledge work only after durable completion.
- Ports let tests replace brokers and queues with fakes.
- Scheduled work should delegate to a callable application service.
- Readiness reports serving ability; shutdown drains work before closing dependencies.

## Self-check quiz

1. Predict the output of the duplicate-ID puzzle.
2. Why might a worker publish an event twice after awaiting the broker?
3. When may a consumer acknowledge an event?
4. How should tests trigger daily reconciliation?
5. What should readiness report if PostgreSQL is unavailable?

<details><summary>Answers</summary>

1. The effect applies once; the duplicate ID is skipped.
2. The broker can accept the event while the worker loses the acknowledgement or crashes before marking the outbox row published.
3. After the effect and deduplication record are durably committed.
4. Call the worker application method directly.
5. Not ready, if the database is required to serve that work.

</details>

## Further reading

- [Nest events](https://docs.nestjs.com/techniques/events), [scheduling](https://docs.nestjs.com/techniques/task-scheduling), [queues](https://docs.nestjs.com/techniques/queues), and [testing](https://docs.nestjs.com/fundamentals/testing)
- [Nest OpenAPI](https://docs.nestjs.com/openapi/introduction), [versioning](https://docs.nestjs.com/techniques/versioning), [health checks](https://docs.nestjs.com/recipes/terminus), and [lifecycle](https://docs.nestjs.com/fundamentals/lifecycle-events)
- [NATS JetStream concepts](https://docs.nats.io/nats-concepts/jetstream) and official @nats-io/jetstream documentation
- [PostgreSQL isolation](https://www.postgresql.org/docs/current/transaction-iso.html) and [Node.js process signals](https://nodejs.org/api/process.html#signal-events)
