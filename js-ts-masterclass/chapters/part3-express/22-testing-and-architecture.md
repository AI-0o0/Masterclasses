# 22 · Testing and Architecture of Express Services

## Overview

A service becomes easier to change when business decisions do not depend on Express, PostgreSQL, or a message broker. This chapter connects test levels with dependency boundaries: unit tests prove domain rules with fakes, integration tests prove adapters against real services, and end-to-end tests prove the assembled HTTP contract. It also introduces idempotency, outbox delivery, retries, circuit breakers, and small domain-driven design building blocks.

## Learning objectives

- Choose unit, integration, and end-to-end tests for the question being asked.
- Use Supertest without binding a public port and use a real PostgreSQL database for adapter tests.
- Separate route/controller, application service, domain, and adapter responsibilities.
- Apply manual dependency injection with ports and fakes.
- Explain atomic outbox writes and at-least-once delivery.
- Design bounded retries, jitter, idempotency keys, and a circuit breaker.
- Recognize fat controllers, leaked ORM entities, global singletons, and untyped DTOs.
- Budget unit, integration, and end-to-end tests by the evidence each level provides.
- Isolate test databases with rollback, truncation, per-worker databases, or Testcontainers.
- Design transaction-scoped ports so business writes and outbox rows commit together.

## Test levels and evidence

A unit test exercises one rule with deterministic collaborators. An integration test checks that an adapter speaks correctly to PostgreSQL or NATS. An end-to-end test runs the assembled HTTP application through Supertest and checks status, headers, body, and error behavior. A fake is a controlled test implementation; a stub returns configured values, while a spy records calls. Fakes should implement the same port used by production adapters.

~~~mermaid
flowchart TB
  U[unit: domain and application with fakes]
  I[integration: repository against PostgreSQL]
  E[end to end: Nest/Express app through HTTP]
  U --> I --> E
~~~

### Predict the output 1

~~~js
const checks = ["unit", "integration", "http"];
console.log(checks.length);
~~~

<details><summary>Answer</summary>

3. The three checks answer different questions and do not substitute for one another.

</details>

### Predict the output 2

~~~js
let repositoryCalls = 0;
const fake = { async find() { repositoryCalls += 1; return undefined; } };
await fake.find();
console.log(repositoryCalls);
~~~

<details><summary>Answer</summary>

1. The test controls the adapter and can observe exactly one repository call.

</details>

### Predict the output 3

~~~js
const retries = [100, 200, 400];
console.log(retries.reduce((sum, delay) => sum + delay, 0));
~~~

<details><summary>Answer</summary>

700. Exponential backoff increases delay, but a production policy also needs a maximum, jitter, cancellation, and an overall deadline.

</details>

## The architecture points inward

The HTTP layer parses input and maps results to responses. The application layer coordinates a use case. The domain layer defines business rules and value objects. Ports describe what application logic needs; adapters implement a port with PostgreSQL, an HTTP client, or an in-memory fake. Dependencies point inward so the domain does not import infrastructure.

~~~mermaid
flowchart LR
  H[Express routes/controllers] --> A[application services]
  A --> D[domain rules]
  A --> P[ports/interfaces]
  DB[PostgreSQL adapter] -.implements.-> P
  Q[queue/broker adapter] -.implements.-> P
~~~

Manual dependency injection is construction: a factory creates concrete adapters, passes them to services, and passes services to the HTTP app. This is enough for many services; a container becomes useful when module graphs and scopes are large.

> **Common misconception** Hexagonal architecture requires a framework or a large number of interfaces. It requires the dependency direction to protect application rules from infrastructure choices.

> **Idiomatic way** Create interfaces where a caller needs a replaceable capability, not for every class by reflex.

> **Interview Question** Why keep the domain framework-free? **Model answer:** It lets business rules run without HTTP, database, or framework setup, and makes the dependency direction clear.

## Idempotency and the transactional outbox

The API may commit a transfer and crash before publishing its event. If it publishes first and the database rolls back, consumers see an event for a transfer that does not exist. The outbox closes this gap: write the business change and an outbox row in one database transaction; a worker later publishes committed rows and marks them delivered.

~~~mermaid
sequenceDiagram
  participant API
  participant DB
  participant Worker
  participant Broker
  API->>DB: transfer + idempotency result + outbox row, same transaction
  DB-->>API: commit
  Worker->>DB: claim pending outbox row
  Worker->>Broker: publish with stable deduplication ID
  Broker-->>Worker: acknowledgement
  Worker->>DB: mark delivered
~~~

Delivery is at least once: a worker can publish successfully and crash before marking the row delivered. Consumers need a deduplication key. The HTTP idempotency key is scoped by tenant and route; store a canonical payload hash so the same key with a different command returns conflict.

### Mid-chapter task: failure timeline

Trace database commit, process crash, publish retry, and consumer deduplication. Identify the first durable fact that permits safe retry. Difficulty: Hard. Reference: [failure timeline](../../solutions/ch22/tasks/failure-timeline.md).

## Retries, circuit breakers, and domain language

Retry only transient failures with a deadline, an attempt limit, exponential backoff, and random jitter. Do not retry non-idempotent work without an idempotency mechanism. A circuit breaker temporarily rejects calls after repeated dependency failure, then probes recovery. It protects a failing dependency and prevents a large queue of doomed work; it does not make the operation successful.

Entities have identity and lifecycle. Value objects are compared by value, such as Money(currency, minorUnits). An aggregate is a consistency boundary whose rules are enforced through one transactional operation. Keep these concepts small and use them when they make a real invariant clearer.

## The testing pyramid in practice

The pyramid is a budgeting heuristic, not a quota. Unit tests are fast, deterministic, and pinpoint failures, so they should carry most business-rule coverage. Integration tests are slower and need real infrastructure, so they should prove adapter contracts: SQL correctness, constraint behavior, serialization, and transaction semantics. End-to-end tests through HTTP are the slowest and least precise about cause, so they should prove the assembled contract on a small number of critical paths. A common starting shape is many unit tests, a focused integration layer, and a thin end-to-end layer, then adjusting from evidence: if production bugs keep escaping through SQL, the integration layer is too thin regardless of ratios.

| Level | Runs against | Proves | Cannot prove | Typical cost |
|---|---|---|---|---|
| Unit | Domain and application code with fakes | Rules, branches, error decisions | SQL, HTTP shape, wiring | Milliseconds |
| Integration | Real PostgreSQL, broker, or HTTP client target | Adapter contract, constraints, transactions | Full request journey | Seconds, needs services |
| End to end | Assembled app through HTTP | Status, headers, body, auth wiring | Which internal rule failed | Slowest, most setup |

Each level catches failures the others miss. A fake repository cannot discover that a unique constraint rejects a duplicate idempotency key, because the fake only does what its author imagined. An integration test cannot discover that the route returns 200 instead of 201. A failing end-to-end test says the journey broke, not whether validation, authorization, or persistence caused it. Writing every validation case as an end-to-end test is the inverted pyramid, or ice-cream cone: slow, flaky, and hard to diagnose.

Contract tests pin the agreement between producer and consumer, such as an HTTP response schema or event payload, so either side can change internally without breaking the other silently. Property-based tests generate many inputs for a rule with an invariant, such as a transfer never changing the sum of balances, and shrink failures to a minimal case. Neither replaces the pyramid layers; they cover agreement and input-space risks that example-based tests handle poorly.

> **Interview Question** A bug escaped because a fake repository accepted a duplicate key that PostgreSQL rejects. What changes? **Model answer** Add an integration test against real PostgreSQL for the constraint, and make the fake enforce the same rule so unit tests stay honest.

## Supertest in practice: testing the assembled app

Supertest drives an Express application through real HTTP semantics without binding a public port. The enabling design decision is separating app construction from listening: `createApp(dependencies)` returns the app, and only the production entry point calls `listen`. Tests import the factory, inject fakes, and hand the app to Supertest, which binds an ephemeral port internally per request. That separation is also what makes parallel test files safe, because no test competes for a fixed port.

```ts
import assert from "node:assert/strict";
import test from "node:test";
import express, { type Express } from "express";
import request from "supertest";

type Transfer = { id: string; amountMinor: bigint };

function createApp(store: Map<string, Transfer>): Express {
  const app = express();
  app.use(express.json());
  app.post("/v1/transfers", (req, res) => {
    const key = req.get("Idempotency-Key");
    if (!key) {
      res.status(400).json({ error: "missing_idempotency_key" });
      return;
    }
    const existing = store.get(key);
    if (existing) {
      res.status(200).json({ id: existing.id, replayed: true });
      return;
    }
    const amount = (req.body as { amountMinor?: unknown }).amountMinor;
    if (typeof amount !== "string" || !/^[1-9]\d*$/.test(amount)) {
      res.status(400).json({ error: "invalid_amount" });
      return;
    }
    const transfer = { id: "transfer-1", amountMinor: BigInt(amount) };
    store.set(key, transfer);
    res.status(201).json({ id: transfer.id, replayed: false });
  });
  return app;
}

test("creates, then replays the same idempotency key", async () => {
  const app = createApp(new Map());
  await request(app)
    .post("/v1/transfers")
    .set("Idempotency-Key", "k1")
    .send({ amountMinor: "10" })
    .expect(201, { id: "transfer-1", replayed: false });
  await request(app)
    .post("/v1/transfers")
    .set("Idempotency-Key", "k1")
    .send({ amountMinor: "10" })
    .expect(200, { id: "transfer-1", replayed: true });
});

test("rejects a missing idempotency key", async () => {
  const response = await request(createApp(new Map()))
    .post("/v1/transfers")
    .send({ amountMinor: "10" })
    .expect(400);
  assert.equal(response.body.error, "missing_idempotency_key");
});
```

Why it works this way: each test builds a fresh app and store, so tests cannot leak state into each other. Assertions cover status and body together, because a correct body with a wrong status still breaks clients. The chapter project's tests use Vitest's `describe` and `expect` with the same Supertest calls; the runner choice does not change what is being proven.

Assert headers when they are contractual, such as `Location` or a request identifier echoed for tracing. Send authentication through the same header or cookie mechanism production clients use, rather than bypassing auth middleware, because middleware wiring mistakes are exactly what this level exists to catch. Keep request bodies in wire format, with bigint amounts as decimal strings, so serialization bugs surface here instead of in a client.

Common Supertest mistakes: importing a module that calls `listen` on load, which leaks a server and can hang the test process; sharing one app and store across tests, which makes replay assertions order-dependent; asserting only the status code, which lets error-shape regressions pass; and testing every validation branch through HTTP when the validator already has unit tests. Reserve this level for assembly evidence.

## Test database isolation

Integration tests need a real database and isolation from each other. The main strategies trade speed against fidelity. Wrapping each test in a transaction and rolling back is fast and clean, but code under test that commits its own transaction cannot participate, and some behavior, such as deferred constraints or sequence visibility, differs inside an uncommitted transaction. Truncating tables between tests works with committing code but is slower and must reset sequences and respect foreign keys. Giving each parallel worker its own database or schema, often created from a migrated template database, removes cross-worker interference and pairs well with either cleanup method. Testcontainers starts a disposable PostgreSQL per suite or per worker, which guarantees a known version and empty state at the cost of container startup time and a Docker dependency in CI.

```ts
type Queryable = {
  query(text: string, params?: unknown[]): Promise<{ rows: unknown[] }>;
};

async function withRollback<T>(
  db: Queryable,
  run: (tx: Queryable) => Promise<T>,
): Promise<T> {
  await db.query("BEGIN");
  try {
    return await run(db);
  } finally {
    await db.query("ROLLBACK");
  }
}

const TABLES = ["outbox", "transfers", "accounts"] as const;

async function truncateAll(db: Queryable): Promise<void> {
  await db.query(
    `TRUNCATE TABLE ${TABLES.join(", ")} RESTART IDENTITY CASCADE`,
  );
}

function assertTestDatabase(url: string): void {
  const name = new URL(url).pathname.slice(1);
  if (!name.endsWith("_test")) {
    throw new Error(`refusing to run tests against database "${name}"`);
  }
}
```

Why it works this way: `withRollback` guarantees cleanup even when the test throws, because the rollback lives in `finally`. The table list is a fixed constant, never built from input, because table names cannot be bound as query parameters and interpolating untrusted identifiers would be an injection hole. `assertTestDatabase` is a guard rail worth copying: a misconfigured `DATABASE_URL` pointing at development or production data should fail loudly before any truncate runs.

Seed data through factories that create only what the test needs, with unique values per test for constrained columns such as tenant and idempotency key. A large shared seed fixture makes tests pass for reasons nobody can see. Run migrations once per database before the suite, and treat migration correctness as its own test against an empty database. Size the connection pool for the runner's parallelism, because parallel workers each opening a large pool can exhaust the database connection limit and produce failures that look like flakiness.

Decision reasoning: use rollback isolation when code accepts a transaction handle, truncation plus a per-worker database when code commits internally, and Testcontainers when CI must prove a specific PostgreSQL version. Never point tests at a shared development database, and never mock the database for adapter tests whose purpose is proving SQL behavior.

> **Common misconception** An in-memory database substitute proves the PostgreSQL adapter works. Dialect differences in constraints, types, locking, and error codes are exactly what integration tests exist to expose.

## Hexagonal architecture in practice

In practice the architecture is a folder layout plus a dependency rule. Domain code holds entities, value objects, and rules, and imports nothing from Express, an ORM, or a driver. The application layer holds use-case services and the ports they need, named by capability, such as `TransferRepository`, not by technology. Adapters implement ports: a PostgreSQL repository, an HTTP client, an in-memory fake. The HTTP layer is also an adapter, translating requests into commands and errors into status codes. A composition root, usually `main.ts`, constructs concrete adapters and wires them together; it is the one place allowed to know every concrete class.

```text
src/
  domain/        transfer.ts, money.ts          (no framework imports)
  application/   transfer-service.ts, ports.ts
  adapters/
    http/        routes.ts, error-mapper.ts
    postgres/    transfer-repository.ts, outbox.ts
    memory/      fake-repository.ts             (tests and local runs)
  main.ts        composition root: build adapters, inject, listen
```

The transaction boundary is where naive hexagonal designs fail. The chapter project's reference service calls `repository.insert` and then `outbox.append` as separate port calls. With in-memory fakes that is fine, but against PostgreSQL those two writes must commit together, and two independent port calls cannot guarantee it. The fix is to make the unit of work a port itself, so the application service receives transaction-scoped ports:

```ts
type Transfer = Readonly<{
  id: string;
  tenantId: string;
  idempotencyKey: string;
  amountMinor: bigint;
}>;

interface TransferTx {
  findByKey(tenantId: string, key: string): Promise<Transfer | undefined>;
  insert(transfer: Transfer): Promise<void>;
  appendOutbox(event: { id: string; type: string }): Promise<void>;
}

interface UnitOfWork {
  run<T>(work: (tx: TransferTx) => Promise<T>): Promise<T>;
}

class TransferService {
  constructor(private readonly uow: UnitOfWork) {}

  async execute(command: {
    tenantId: string;
    idempotencyKey: string;
    amountMinor: bigint;
  }): Promise<{ transfer: Transfer; replayed: boolean }> {
    if (command.amountMinor <= 0n) throw new Error("amount must be positive");
    return this.uow.run(async (tx) => {
      const existing = await tx.findByKey(command.tenantId, command.idempotencyKey);
      if (existing) return { transfer: existing, replayed: true };
      const transfer: Transfer = {
        id: "transfer-1",
        tenantId: command.tenantId,
        idempotencyKey: command.idempotencyKey,
        amountMinor: command.amountMinor,
      };
      await tx.insert(transfer);
      await tx.appendOutbox({ id: transfer.id, type: "transfer.created" });
      return { transfer, replayed: false };
    });
  }
}

class MemoryUnitOfWork implements UnitOfWork {
  private readonly transfers = new Map<string, Transfer>();
  readonly events: Array<{ id: string; type: string }> = [];

  async run<T>(work: (tx: TransferTx) => Promise<T>): Promise<T> {
    const tx: TransferTx = {
      findByKey: async (tenantId, key) =>
        this.transfers.get(`${tenantId}:${key}`),
      insert: async (transfer) => {
        this.transfers.set(`${transfer.tenantId}:${transfer.idempotencyKey}`, transfer);
      },
      appendOutbox: async (event) => {
        this.events.push(event);
      },
    };
    return work(tx);
  }
}

const uow = new MemoryUnitOfWork();
const service = new TransferService(uow);
const command = { tenantId: "tenant-a", idempotencyKey: "k1", amountMinor: 10n };
console.log((await service.execute(command)).replayed);
console.log((await service.execute(command)).replayed, uow.events.length);
```

Expected output

```text
false
true 1
```

Why it works this way: the service states what must be atomic, and each adapter decides how. The PostgreSQL unit of work begins a transaction, builds transaction-scoped repository and outbox objects over one client, commits on success, and rolls back on throw. The memory version satisfies the same port for unit tests. Note the honest limit of the fake: it cannot roll back partial writes, so atomicity itself is proven only by the integration test against PostgreSQL. Naming what a fake cannot prove is part of using fakes well.

Error translation follows the same discipline. The domain raises domain errors with stable codes, and the HTTP adapter maps them to status codes and a public error shape; database error codes and stack traces stop at the adapter boundary. Request bodies are parsed into commands at the edge, domain objects never carry HTTP or ORM fields, and responses are built from explicit DTOs so adding a column cannot silently leak it to clients.

> **Common misconception** Every class needs an interface for the architecture to count as hexagonal. Ports exist where a capability must be replaceable across a boundary, such as persistence, messaging, time, or an external service. Interfaces around pure internal helpers add indirection without protection.

> **Interview Question** Where should concrete adapters be constructed? **Model answer** In a composition root at the application edge, which wires adapters into services and services into the HTTP app. Domain and application code receive ports and never construct infrastructure.

### Task: review a leaking controller

Review a controller that imports a Drizzle table and returns an ORM row directly. List the boundaries it violates and propose ports, DTOs, and tests that correct it. Difficulty: Medium. Reference: [layer review task](../../solutions/ch22/tasks/layer-review.md).

## Common architecture mistakes and guarding the boundaries

The recurring mistakes are recognizable. A fat controller validates, authorizes, queries, computes, and formats in one handler, so no rule can be tested without HTTP. An anemic domain holds only fields while services manipulate it from outside, so invariants have no home. A global singleton client hides dependencies from signatures and blocks substitution. Leaked ORM entities couple the API contract to the schema. An interface per class with one implementation each multiplies files without creating a real seam.

Guard boundaries mechanically, because review attention fades. A lint rule can forbid adapter imports inside domain and application code, an architecture test can assert domain modules import no framework packages, and a contract test can compare the HTTP error shape against the published schema. These cheap checks turn an architectural decision into an enforceable fact.

## Chapter project: hexagonal transfer service

Complete the [project specification](../../solutions/ch22/project/README.md). The reference solution injects repository and outbox ports with memory adapters. A real PostgreSQL integration test and Testcontainers path are documented but remain unverified without configured services.

## Recap

- Unit, integration, and end-to-end tests prove different boundaries.
- Supertest can test an app without exposing a port.
- Ports let application code depend on capabilities rather than drivers.
- Outbox rows make database changes and event intent atomic.
- At-least-once delivery requires consumer deduplication.
- Idempotency keys require scope and payload-mismatch handling.
- Retries need limits, jitter, cancellation, and idempotent operations.
- Keep domain rules small and independent from transport and storage.

## Self-check quiz

1. Predict the number of repository calls in the fake experiment.
2. Why does an outbox row share the transaction with the business write?
3. Why can an outbox worker deliver the same event twice?
4. What information distinguishes a replay from a mismatched idempotency request?
5. When should a circuit breaker reject a call immediately?

<details><summary>Answers</summary>

1. One.
2. So the committed domain change and the intent to publish cannot disagree.
3. It may publish and then crash before recording the broker acknowledgement in the database.
4. The scope/key lookup plus a stored canonical request hash.
5. When the breaker is open after the configured failure threshold, until its recovery probe policy allows a trial.

</details>

## Extended self-check

1. What can an integration test prove that a fake repository cannot?
2. Why must app construction be separated from `listen` for Supertest?
3. When is rollback isolation the wrong strategy?
4. Why does a unit of work port beat separate repository and outbox calls?

<details><summary>Answers</summary>

1. Real SQL behavior: constraints, types, locking, transactions, and driver error codes.
2. Tests inject fresh dependencies per test and avoid competing for a fixed port or leaking a server.
3. When the code under test commits its own transaction, or the behavior being proven only appears after commit.
4. It lets the service state what must be atomic while each adapter implements the transaction, so the business write and outbox row commit or roll back together.

</details>

## Further reading

- Express 5 and Supertest docs; Vitest docs; PostgreSQL transaction docs.
- OpenTelemetry docs and the transactional outbox pattern.
- Martin Fowler on bounded contexts, Node.js docs, TypeScript Handbook, javascript.info, and the ECMAScript specification.
