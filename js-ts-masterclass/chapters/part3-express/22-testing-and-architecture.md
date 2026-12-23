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

## Further reading

- Express 5 and Supertest docs; Vitest docs; PostgreSQL transaction docs.
- OpenTelemetry docs and the transactional outbox pattern.
- Martin Fowler on bounded contexts, Node.js docs, TypeScript Handbook, javascript.info, and the ECMAScript specification.
