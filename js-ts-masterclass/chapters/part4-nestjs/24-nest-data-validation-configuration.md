# 24 · Nest: Data, Validation and Configuration

## Overview

Nest's class-based DTOs work with decorator-driven validation and transformation. Configuration should fail before the app accepts traffic, database clients should be providers with explicit lifecycle ownership, and repositories should return application-facing data rather than leak ORM rows. This chapter connects those concerns without hiding transaction boundaries behind controllers.

## Learning objectives

- Validate configuration at startup with a schema and inject parsed values.
- Explain why Nest commonly uses DTO classes with class-validator and class-transformer.
- Configure ValidationPipe whitelist, forbidNonWhitelisted, and transform behavior.
- Inject a Drizzle/PostgreSQL adapter through a token while keeping domain code independent.
- Pass transaction scope through application services and repositories.
- Map storage records to response DTOs and implement bounded cursor pagination.
- Compare a class DTO with a custom Zod pipe.

## Startup configuration fails fast

ConfigModule can call a validation function before dependent modules initialize. A schema parses environment strings and returns transformed values. The function should not open sockets. Keep a required production database URL and provide defaults only where a safe development default exists.

~~~mermaid
flowchart LR
  E[environment strings] --> V[Zod validate + transform]
  V -->|valid typed config| C[ConfigService]
  V -->|invalid| X[startup fails before listen]
~~~

### Predict the output 1

~~~js
const rawPort = "4300";
console.log(typeof rawPort, Number(rawPort));
~~~

<details><summary>Answer</summary>

string 4300. The environment variable remains a string until startup parsing transforms it.

</details>

### Predict the output 2

~~~js
const dto = { title: "  Reconciliation  " };
console.log(dto.title.trim());
~~~

<details><summary>Answer</summary>

Reconciliation. A class-transformer transform can normalize input before validators and handlers consume it.

</details>

### Predict the output 3

~~~js
const allowed = new Set(["title"]);
const inputKeys = ["title", "isAdmin"];
console.log(inputKeys.filter((key) => !allowed.has(key)).join(","));
~~~

<details><summary>Answer</summary>

isAdmin. With whitelist and forbidNonWhitelisted, an unknown property is rejected rather than silently passed to the handler.

</details>

## DTO classes and runtime validation

TypeScript interfaces and types are erased. class-validator decorators are attached to a runtime class so Nest can inspect validation metadata. class-transformer can turn a plain JSON object into a class instance and normalize values. A global ValidationPipe with transform, whitelist, and forbidNonWhitelisted makes the policy consistent across routes.

There is a tradeoff: classes carry runtime metadata but make transport contracts more framework-shaped. A Zod pipe is an alternative when a schema-first model is preferred; z.infer can share the parsed type between runtime and compile time. In either case, the network value remains untrusted until parsed.

> **Common misconception** A DTO decorator validates every object with that shape. It runs only when a validation pipe or explicit validator actually processes the class instance.

> **Interview Question** Why is a class needed for class-validator? **Model answer:** The decorators attach runtime metadata to a constructor; an erased interface cannot provide a constructor to inspect.

## Persistence providers and transaction boundaries

Create the pg Pool and Drizzle instance in an outer platform provider. Export a database token and inject it into a repository adapter. Own pool shutdown through a lifecycle provider and call end once during application shutdown. The domain package should not import Nest, Drizzle, or pg.

For multi-step work, define a unit-of-work or transaction port. The application service begins the transaction, passes a transaction handle to repositories, performs invariant checks, then commits. Avoid hidden per-method transactions that make two repository calls commit separately. Keep remote awaits outside a transaction whenever possible because they extend lock duration and couple database availability to another service.

### Mid-chapter task: DTO boundary

Add a transfer DTO with bounded currency, positive decimal-string minor units, and an optional memo. Prove that an unknown property is rejected and malformed money never reaches the service. Difficulty: Medium. Reference: [Chapter 24 project](../../solutions/ch24/project/README.md).

## Response mapping and pagination

Do not return an ORM entity directly. It may expose internal columns, driver-specific values, bigint values that JSON cannot serialize, or fields that were never intended as API contract. Map to an explicit response DTO. For ledger history, query within a tenant and use a stable cursor such as (created_at, id) with a fixed sort direction and bounded page size.

### Mid-chapter task: transaction boundary review

Review a service that performs a remote risk-score request after locking account rows. Move the remote work before the transaction or define a reservation workflow, then test the failure timeline. Difficulty: Hard. Reference: [Chapter 24 project](../../solutions/ch24/project/README.md).

## Chapter project: Nest data, validation, and configuration

Complete the [project specification](../../solutions/ch24/project/README.md). It verifies the HTTP DTO boundary and injectable repository port. The real PostgreSQL/Drizzle adapter and migrations are an explicitly unverified extension without DATABASE_URL.

## Recap

- Validate and transform configuration before listening.
- Runtime DTO validation needs a class or schema that exists in JavaScript.
- whitelist strips unknown fields; forbidNonWhitelisted rejects them; transform creates/transforms DTO instances.
- Inject database adapters through outer-layer provider tokens.
- Keep transaction ownership explicit across service and repository calls.
- Map persistence rows to response DTOs.
- Tenant-filtered cursor pagination needs stable ordering.
- Keep external awaits outside locks and long database transactions.

## Self-check quiz

1. Why can an interface not be the runtime target of class-validator?
2. What does forbidNonWhitelisted add beyond whitelist?
3. Why should a pool be closed through an owned lifecycle boundary?
4. Why map ORM entities to response DTOs?
5. What is dangerous about awaiting an external service while account rows are locked?

<details><summary>Answers</summary>

1. Interfaces are erased and have no runtime constructor metadata.
2. It rejects unknown fields rather than silently removing them.
3. Explicit ownership prevents leaked connections and duplicate shutdown behavior.
4. It protects the public contract and avoids exposing internal fields or unserializable values.
5. It lengthens lock duration, increases contention, and couples transaction completion to network latency or failure.

</details>

## Further reading

- Nest configuration, validation, database integration, and lifecycle event docs.
- class-validator, class-transformer, Zod, Drizzle ORM, node-postgres, PostgreSQL transactions, and Express docs.
- TypeScript Handbook, Node.js docs, javascript.info, and the ECMAScript specification.
