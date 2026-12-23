# 19 · Databases with Express

## Overview

This chapter moves an API from process memory to a relational database. It begins with SQL because the database, not an ORM, enforces durable invariants. Then it introduces pg and Drizzle, connection pools, transactions, locks, migration discipline, and repository boundaries. These ideas matter when requests race, processes restart, and money must not be duplicated or lost.

## Learning objectives

- Model relational data with keys, constraints, indexes, and explicit tenant ownership.
- Use parameterized SQL and explain how it prevents SQL injection.
- Explain connection pools, transactions, isolation, row locks, and deadlocks.
- Choose offset or cursor pagination based on workload and consistency needs.
- Recognize N+1 queries and read an EXPLAIN plan at a high level.
- Use Drizzle for typed queries while keeping raw SQL available for locking-critical paths.
- Keep services independent from a concrete repository implementation.

## Relational modeling starts with invariants

A table stores rows with a defined identity. A primary key uniquely identifies a row; a foreign key ensures a reference points to a row; NOT NULL, CHECK, and UNIQUE constraints make invalid states harder to persist. An index is an access path that speeds selected queries while increasing write and storage cost.

~~~sql
CREATE TABLE accounts (
  tenant_id uuid NOT NULL,
  id uuid NOT NULL,
  currency char(3) NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
  balance_minor bigint NOT NULL DEFAULT 0 CHECK (balance_minor >= 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id)
);

CREATE INDEX accounts_tenant_created_idx
  ON accounts (tenant_id, created_at DESC, id DESC);
~~~

The composite primary key and every query predicate carry the tenant identifier. This makes an accidental cross-tenant lookup more difficult and lets related tables use composite foreign keys.

> **Common misconception** An ORM model is the database schema. The deployed schema is the result of migrations; model code alone does not prove that production has matching constraints.

> **Idiomatic way** Put core invariants in constraints as well as application checks. Application checks improve error messages; database constraints protect every writer.

## Parameters, pools, and query plans

Never build SQL by concatenating request strings. Send query text and values separately; PostgreSQL parses the statement, then binds values as data. A pool reuses a bounded set of database connections. A client acquired for a transaction must be released in finally, including after rollback.

~~~ts
const result = await pool.query(
  "SELECT id, title FROM notes WHERE tenant_id = $1 AND id = $2",
  [tenantId, noteId],
);
~~~

EXPLAIN describes the selected plan; EXPLAIN ANALYZE executes the query and reports measured work. A sequential scan is not automatically bad for a small table. Compare estimated and actual rows, loops, and buffers against a realistic dataset before adding an index.

### Mid-chapter task: detect N+1

Replace a route that queries transactions once per account with a bounded set-based query. Add a test that counts database calls. Difficulty: Medium. Reference: [N+1 task](../../solutions/ch19/tasks/n-plus-one.md).

## Transactions, isolation, and row locks

A transaction groups statements into one commit-or-rollback unit. Under PostgreSQL Read Committed, each statement sees a snapshot taken when that statement begins. SELECT ... FOR UPDATE locks selected rows until the transaction ends, making competing transfers wait before they inspect and change those accounts.

For a transfer, sort account identifiers before locking. If one request locks A then B while another locks B then A, each can wait for the other and PostgreSQL detects a deadlock. Stable order reduces this cycle. Keep the transaction short: do not call remote HTTP, wait on a queue, hash a large file, or perform user interaction while locks are held.

~~~mermaid
sequenceDiagram
  participant API
  participant DB as PostgreSQL
  API->>DB: BEGIN
  API->>DB: SELECT accounts in stable id order FOR UPDATE
  DB-->>API: locked rows and balances
  API->>API: check tenant, currency, and available funds
  API->>DB: insert transfer, postings, idempotency, audit, outbox
  API->>DB: COMMIT
  DB-->>API: durable result
~~~

### Predict the output 1

~~~js
const accountIds = ["acct-z", "acct-a"];
console.log([...accountIds].sort().join(","));
~~~

<details><summary>Answer</summary>

acct-a,acct-z. Sorting a copy gives every competing operation the same lock order without mutating the caller array.

</details>

Step by step: spread copies the IDs; default string sorting orders them lexicographically; join prints the order.

### Predict the output 2

~~~js
let committed = false;
try { committed = true; throw new Error("connection lost"); }
catch { committed = false; }
console.log(committed ? "COMMIT" : "ROLLBACK");
~~~

<details><summary>Answer</summary>

ROLLBACK. The catch path resets the state after the error. A transaction wrapper must roll back when work fails before rethrowing.

</details>

Step by step: the body sets the flag, then throws. Control jumps to catch, which sets it to false. The final conditional selects rollback.

### Predict the output 3

~~~js
const debit = -750n;
const credit = 750n;
console.log((debit + credit).toString());
~~~

<details><summary>Answer</summary>

0. Double-entry postings use signed amounts whose sum is zero within the transfer currency.

</details>

Step by step: bigint addition is exact; the debit and credit cancel; toString gives display text.

### Runnable experiment

<!-- source-file: solutions/ch19/examples/transaction/run.ts -->
~~~ts
const transaction = [
  "BEGIN",
  "SELECT id, balance_minor FROM accounts WHERE id IN ($1, $2) ORDER BY id FOR UPDATE",
  "INSERT INTO ledger_entries (transfer_id, account_id, amount_minor) VALUES ($3, $1, $4), ($3, $2, $5)",
  "UPDATE accounts SET balance_minor = balance_minor + $4 WHERE id = $1",
  "UPDATE accounts SET balance_minor = balance_minor + $5 WHERE id = $2",
  "COMMIT",
];
console.log(transaction.join("\n"));
~~~

Expected output:

~~~text
BEGIN
SELECT id, balance_minor FROM accounts WHERE id IN ($1, $2) ORDER BY id FOR UPDATE
INSERT INTO ledger_entries (transfer_id, account_id, amount_minor) VALUES ($3, $1, $4), ($3, $2, $5)
UPDATE accounts SET balance_minor = balance_minor + $4 WHERE id = $1
UPDATE accounts SET balance_minor = balance_minor + $5 WHERE id = $2
COMMIT
~~~

This is a deterministic trace of the intended statement order. In production, use one checked-out pg client for every statement, roll back on an error, and release in finally.

> **Warning** Do not report a transfer as complete before commit succeeds. If the connection drops during commit, the outcome may be unknown to the caller; an idempotency record lets a retry discover the committed result.

> **Interview Question** What does FOR UPDATE protect? **Model answer:** It takes row locks on selected rows until transaction end so concurrent writers cannot pass the same read-then-write check simultaneously.

> **Interview Question** Why sort IDs before locking multiple accounts? **Model answer:** A consistent lock order reduces deadlock cycles when concurrent operations touch the same rows.

> **Interview Question** When is Serializable useful? **Model answer:** When an invariant spans reads and writes that lower isolation cannot safely serialize; callers must retry the whole transaction after a serialization failure.

### Task: stable account locking

Write SQL for a transfer that locks two accounts in ascending ID order, checks currency and available balance, writes balanced postings, and commits. Explain how opposite order can deadlock. Difficulty: Hard. Reference: [locking task](../../solutions/ch19/tasks/locking.md).

## Streams and database backpressure

Large query results should not always become one large in-memory array. A stream hands chunks to a consumer. Backpressure is the signal that the consumer is slower than the producer; a correct pipeline pauses or slows production instead of accumulating an unbounded queue.

~~~mermaid
flowchart LR
  A[database cursor] -->|row chunks| B[Readable]
  B --> C[Transform]
  C -->|write returns false| D[Writable buffer full]
  D -->|drain| C
~~~

### Predict the output 1

~~~js
const rows = ["r1", "r2"];
console.log(rows.length);
~~~

<details><summary>Answer</summary>

2. An array materializes both rows immediately; this is fine for a bounded page and risky for an unbounded export.

</details>

### Predict the output 2

~~~js
const accepted = [true, false, true];
console.log(accepted.filter(Boolean).length);
~~~

<details><summary>Answer</summary>

2. The middle write backpressures. A stream producer must wait for capacity instead of assuming every write was accepted.

</details>

### Predict the output 3

~~~js
const events = ["data", "pause", "drain", "data"];
console.log(events.join(" -> "));
~~~

<details><summary>Answer</summary>

data -> pause -> drain -> data. The producer stops while the destination is full and resumes when the consumer signals room.

</details>

Why it works this way: finite memory requires producers to respect consumer capacity. Node stream APIs coordinate this with write return values, drain, and pipeline error propagation.

> **Common misconception** Streams guarantee constant memory regardless of code. A caller can still defeat backpressure by buffering every chunk in an array.

> **Interview Question** What does write returning false mean? **Model answer:** The writable buffer reached its high-water mark; wait for drain before writing more.

## Drizzle and repository boundaries

Drizzle provides a TypeScript schema and typed query builder while keeping SQL concepts recognizable. Use drizzle-kit migrations, review generated SQL, and keep raw parameterized SQL for paths where lock order or query shape must be explicit.

Prisma prioritizes a schema-driven client and developer workflow. TypeORM is a decorator-oriented ORM with identity-map and entity patterns. Kysely is a typed SQL query builder, not a full ORM. Drizzle keeps the SQL surface relatively direct with schema-derived types. Choose by team needs; none removes the need to understand constraints, query plans, and transactions.

The repository port belongs to the application boundary. Controllers call services; services depend on interfaces; adapters implement those interfaces using Drizzle or pg. This makes unit tests fast and lets the database change without importing Express into the domain.

## Chapter project: repository-first notes service

Complete the [project specification](../../solutions/ch19/project/README.md). The reference workspace uses an in-memory adapter for deterministic tests. A real PostgreSQL adapter and service integration checks are an extension and must be marked unverified when no DATABASE_URL is configured.

## Recap

- Constraints make invalid rows harder to store; migrations define deployed schema changes.
- Parameter binding separates SQL code from user data.
- A pool bounds connection use; transaction clients must be released in finally.
- FOR UPDATE protects read-check-write invariants until commit.
- Stable lock ordering reduces deadlocks; short transactions reduce lock contention.
- Cursor pagination needs stable ordering and tenant filtering.
- Drizzle helps with typed SQL but does not make query design automatic.
- Streams need backpressure to bound memory for large results.

## Self-check quiz

1. Why is a tenant predicate part of every lookup?
2. What must happen when a statement inside a transaction throws?
3. Why can two transfers deadlock if they lock accounts in opposite order?
4. What does an index trade off?
5. How does backpressure protect memory?

<details><summary>Answers</summary>

1. It keeps the tenant boundary in the database query rather than trusting a caller-supplied ID alone.
2. Roll back, preserve the failure, and release the client in finally.
3. Each can hold one row lock while waiting for the other row lock, forming a cycle.
4. Faster selected reads against extra storage and write-maintenance cost.
5. It slows or pauses production when the consumer cannot accept more chunks, preventing an unbounded buffer.

</details>

## Further reading

- PostgreSQL constraints, transactions, explicit locking, and EXPLAIN documentation.
- node-postgres transactions and pooling documentation.
- Drizzle ORM and drizzle-kit migrations documentation.
- Node streams, Express 5, the TypeScript Handbook, and javascript.info.
- The ECMAScript specification for language semantics around async code.
