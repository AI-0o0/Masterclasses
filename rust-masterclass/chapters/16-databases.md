# Chapter 16 — Databases with SQLx and PostgreSQL

## Title and Overview

Persistent services need durable state and concurrency rules. This chapter uses SQLx with PostgreSQL to build a tenant-scoped notes API, explain connection pools and migrations, and make transaction boundaries visible. The runnable SQLx examples build without connecting to a server; the project integration tests require PostgreSQL.

## Learning Objectives

After this chapter you can...

- Configure a bounded SQLx pool and explain acquisition timeouts.
- Bind untrusted values instead of formatting SQL strings.
- Apply migrations and explain SQLx offline query checking.
- Use transactions and stable row-lock ordering to protect concurrent writes.
- Implement tenant-scoped cursor pagination and optimistic concurrency.
- Recognize N+1 query behavior and select a suitable test seam.

## Pools and migrations

A pool reuses a bounded number of database connections. A request should acquire one promptly, run its work, and return it. Migrations are versioned schema changes; apply them as part of a controlled deployment step, not independently in every replica's startup race.

```rust
use sqlx::postgres::PgPoolOptions;
use std::time::Duration;

fn main() {
    let options = PgPoolOptions::new()
        .max_connections(8)
        .acquire_timeout(Duration::from_secs(2));
    drop(options);
    println!("pool_max=8 acquire_timeout_seconds=2");
}
```

Expected output: `pool_max=8 acquire_timeout_seconds=2`.

**Why Rust does it this way.** The pool is shared infrastructure with finite capacity; making its ownership and limits explicit helps prevent hidden resource growth.

**Common mistakes.** Creating a pool per request, choosing an unbounded wait, or racing migrations across application replicas.

**Idiomatic way.** Construct one pool during startup, configure acquisition timeouts, and pass a clone of the pool handle to adapters that need it.

### Mid-chapter Task 1 — Pool budget

- **Description:** Choose a pool limit for a service with two replicas and a database limit of 30 connections.
- **Requirements:** Leave capacity for migrations and operations; state the acquisition timeout.
- **Example output:** `api_budget=20 reserve=10 timeout=2s`.
- **Hint:** Multiply per-replica limits by replica count.
- **Difficulty:** Easy.
- **Reference:** [pool-budget task](../solutions/ch16/tasks/boundary.rs.txt).

## Parameterized queries and tenant scope

SQL parameters carry values separately from SQL syntax. This prevents a title containing quotes from changing the query. Tenant predicates belong in every query path, including reads by identifier.

```rust
use sqlx::{Postgres, query};

fn main() {
    let _query = query::<Postgres>("SELECT id FROM notes WHERE tenant_id = $1 AND id = $2")
        .bind(41_i64)
        .bind(900_i64);
    println!("query=bound tenant_filter=true");
}
```

Expected output: `query=bound tenant_filter=true`.

**Why Rust does it this way.** SQLx makes the query and bound values distinct, while Rust's types make the database backend explicit.

**Common mistakes.** Building SQL with `format!`, or fetching by `id` alone and checking tenant ownership afterward.

**Idiomatic way.** Bind every external value and include tenant scope in the SQL predicate itself. Dynamic identifiers require a strict allowlist because placeholders represent values, not SQL identifiers.

### Mid-chapter Task 2 — Parameterize a filter

- **Description:** Rewrite a title lookup to bind both tenant ID and title.
- **Requirements:** No user input may be interpolated into SQL; return only the selected tenant's row.
- **Example output:** `tenant=41 title_bound=true`.
- **Hint:** Bind in the same order as `$1`, `$2`.
- **Difficulty:** Medium.
- **Reference:** [query review](../solutions/ch16/tasks/review.md).

## Transactions and row locks

Transactions group related statements so they commit or roll back together. When a transfer touches multiple rows, lock them in a stable order; otherwise two requests can each hold one lock and wait forever for the other.

```rust
use sqlx::{Postgres, query};

fn main() {
    let mut account_ids = [91_i64, 17_i64];
    account_ids.sort_unstable();
    let _lock_query =
        query::<Postgres>("SELECT id FROM accounts WHERE id = ANY($1) ORDER BY id FOR UPDATE")
            .bind(account_ids.to_vec());
    println!("lock_order={},{}", account_ids[0], account_ids[1]);
}
```

Expected output: `lock_order=17,91`.

**Why Rust does it this way.** SQLx transactions are owned handles with explicit commit and rollback operations; errors remain values that callers must handle.

**Common mistakes.** Locking rows in request order, forgetting tenant/currency checks, or doing unrelated slow work while locks are held.

**Idiomatic way.** Validate input first, begin a transaction, acquire locks in deterministic order, check invariants, write all related rows, and commit. Let early errors drop the transaction and roll it back.

### Mid-chapter Task 3 — Failure timeline

- **Description:** Trace a failure after the first write but before commit.
- **Requirements:** State the rollback behavior and the evidence a test should assert.
- **Example output:** `committed=false rows_visible=0`.
- **Hint:** A successful statement is not a committed transaction.
- **Difficulty:** Hard.
- **Reference:** [failure timeline](../solutions/ch16/tasks/failure_timeline.md).

## Pagination, optimistic updates, and N+1

Offset pagination can skip or repeat rows when new records arrive. A stable cursor uses a total ordering such as `(created_at, id)`. Optimistic concurrency stores a version and updates only when the client's version still matches. N+1 occurs when a list query is followed by one query per row; join or batch-fetch related data instead.

```rust
use sqlx::{Postgres, query};

fn main() {
    let _update = query::<Postgres>(
        "UPDATE notes SET title = $1, version = version + 1 \
         WHERE tenant_id = $2 AND id = $3 AND version = $4 \
         RETURNING id, version",
    )
    .bind("Reconciled statement")
    .bind(41_i64)
    .bind(900_i64)
    .bind(3_i64);
    println!("update=version_checked conflict_status=409");
}
```

Expected output: `update=version_checked conflict_status=409`.

**Why Rust does it this way.** Explicit query construction makes data flow and failure points reviewable; a stale version is an ordinary conflict, not a panic.

**Common mistakes.** Cursor ordering by timestamp alone, omitting tenant scope, and silently overwriting a newer version.

**Idiomatic way.** Use a unique tie-breaker in cursor order and map zero updated rows to a conflict response.

## Chapter Project — Persistent notes API

### Overview and learning goals

Extend the Chapter 15 notes API with PostgreSQL persistence, migrations, tenant isolation, and version-checked edits.

### Functional requirements

1. Create, read, list, update, and delete notes in PostgreSQL.
2. Scope every operation by tenant ID.
3. Paginate using `(created_at, id)` with a bounded page size.
4. Reject stale updates with a conflict response.
5. Apply a migration that creates the schema and indexes.

### Non-functional requirements

Use bound parameters, a bounded pool, typed errors, and transaction rollback on failure. Do not log credentials. Database-backed checks must be labeled unverified when PostgreSQL is unavailable.

### File structure

```text
solutions/ch16/project/
├── Cargo.toml
├── Cargo.lock
├── README.md
├── migrations/0001_notes.sql
├── src/lib.rs
├── src/main.rs
├── src/repository.rs
├── tests/repository.rs
└── docs/decisions.md
```

### File-by-file description

| File | Responsibility and API | Must not contain |
|---|---|---|
| `Cargo.toml` | Package metadata, SQLx and Tokio dependencies, Rust version. | Unused database features. |
| `Cargo.lock` | Pins binary dependency resolution. | Hand-edited entries. |
| `README.md` | Setup, commands, requirements, and milestones. | Claims about checks not run. |
| `migrations/0001_notes.sql` | Tenant, notes, constraints, and indexes. | Destructive history changes. |
| `src/lib.rs` | Note model and validation policy. | Database startup. |
| `src/main.rs` | Read config, connect, serve, shut down. | Query implementation. |
| `src/repository.rs` | SQLx pool and CRUD methods, including tenant predicates. | HTTP response mapping. |
| `tests/repository.rs` | Database integration behavior and isolation checks. | Production credentials. |
| `docs/decisions.md` | Pool, pagination, and concurrency decisions. | Unverified guarantees. |

### Step-by-step build guide

1. Define the note model and validation errors.
2. Add the migration with tenant and version columns.
3. Build a repository around one shared pool.
4. Add tenant-scoped CRUD and cursor listing.
5. Implement version-checked updates and map conflicts.
6. Test against a disposable PostgreSQL database; test rollback and cross-tenant denial.

### Acceptance criteria

Run `cargo fmt --check`, `cargo clippy --all-targets -- -D warnings`, and `cargo test`. With PostgreSQL configured, migrations and repository tests must pass, including tenant isolation and stale-version conflicts. A missing database means integration verification is **written, unverified in this environment**.

### Stretch goals

- Enable SQLx compile-time query checking and commit offline metadata.
- Add a test for concurrent updates.
- Measure query count to catch N+1 behavior.

## Recap

- Pools are shared and bounded.
- Migrations version schema changes.
- Bind values; never interpolate user input.
- Tenant scope belongs in every query.
- Transactions make related writes atomic.
- Stable lock order reduces deadlocks.
- Cursor order needs a unique tie-breaker.
- Version predicates detect stale writes.

## Self-check quiz

1. Why should a pool be shared rather than created per request?
2. What does a SQL parameter protect against?
3. Why lock multiple rows in stable order?
4. Why does a cursor need an ID tie-breaker?
5. What does an optimistic version check detect?

<details>
<summary>Answers</summary>

1. It bounds and reuses database connections.
2. Treating data as SQL syntax, including injection.
3. To avoid inconsistent lock ordering and reduce deadlocks.
4. Timestamps can be equal, so they do not define a total order.
5. That another writer changed the row since it was read.

</details>

## Further reading

- [SQLx documentation](https://docs.rs/sqlx)
- [PostgreSQL transaction isolation](https://www.postgresql.org/docs/current/transaction-iso.html)
- [PostgreSQL explicit locking](https://www.postgresql.org/docs/current/explicit-locking.html)
- [The Rust Book](https://doc.rust-lang.org/book/)
- [The Cargo Book](https://doc.rust-lang.org/cargo/)
- [Rust API Guidelines](https://rust-lang.github.io/api-guidelines/)
