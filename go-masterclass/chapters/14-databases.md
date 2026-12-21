# Chapter 14 — Databases

## Title and overview

Database code is where network behavior, resource limits, transactions, and business invariants meet. A correct query can still be part of a broken operation if it leaks connections, checks input by concatenating SQL, or commits one half of a multi-step change. This chapter covers database/sql pools, pgx with PostgreSQL, migrations, transactions and isolation, repository boundaries, sqlc, and query-shape problems such as N+1.

## Learning objectives

After this chapter you can:

- Configure and monitor a database/sql connection pool.
- Use pgx and pgxpool with PostgreSQL and parameterized queries.
- Explain transaction boundaries and choose an isolation strategy for a use case.
- Apply reversible, versioned migrations with golang-migrate.
- Hide persistence behind a repository contract without turning it into a generic ORM.
- Generate type-safe query code with sqlc and review the SQL it emits.
- Detect and remove N+1 query patterns.
- Test persistence against a disposable PostgreSQL database.

## Concepts

### 1. database/sql pooling and pgx

database/sql.DB is a concurrency-safe pool handle, not one connection. sql.Open usually validates configuration but does not connect; call PingContext during startup. SetMaxOpenConns, SetMaxIdleConns, and SetConnMaxLifetime to match workload and database limits. Always close rows and check rows.Err after iteration. pgx provides a native PostgreSQL API and a stdlib adapter that can register with database/sql.

~~~go
package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func openDatabase(ctx context.Context, dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil { return nil, err }
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)
	if err := db.PingContext(ctx); err != nil { db.Close(); return nil, err }
	return db, nil
}

func main() {
	if os.Getenv("DATABASE_URL") == "" {
		fmt.Println("set DATABASE_URL to connect")
		return
	}
	fmt.Println("database pool configuration ready")
}
~~~

Expected output when DATABASE_URL is unset:

~~~text
set DATABASE_URL to connect
~~~

The output path avoids connecting in this example. A production process should read its validated configuration once, create the pool, ping with a startup deadline, and close the pool during shutdown. A pool size is a resource budget; multiplying a large per-process pool by many replicas can exceed PostgreSQL max_connections.

> **Non-idiomatic:** Open a new database connection for every query and ignore rows.Close.
>
> **Idiomatic:** Share one pool handle, pass context into each operation, and close rows and the pool at their lifecycle boundaries.

> **Why Go does it this way:** database/sql separates a safe shared pool from individual short-lived operations and supports multiple drivers through one standard interface.

> **Common mistakes:** Assuming sql.Open connects; creating an unbounded pool; keeping Rows open while making another query; using a context.Background in repository calls.

> **Idiomatic way:** Ping on startup, set pool bounds, pass caller contexts, and treat connection errors as normal operation results.

#### Mid-chapter task 1 — Review pool settings

**Description:** Configure a pool for a service with four replicas and a database limit of 120 application connections.

**Requirements:** Choose a per-replica MaxOpenConns budget, reserve capacity for migrations and operations, set idle/lifetime limits, and explain how deployment replica count affects the total. Add a startup PingContext deadline.

**Example input/output:** A pool max of 20 per replica reserves 40 of the 120 connections for other tasks.

**Hint:** Budget across all processes, not only one DB handle.

**Difficulty:** Easy.

**Reference:** [Task 1 solution](../solutions/ch14/task01/README.md).

### 2. Parameterized SQL and query shape

Never concatenate untrusted values into SQL. PostgreSQL placeholders are positional, and the driver transmits values separately from query text. Parameters protect values, not identifiers: table names, column names, and sort directions must come from fixed code or an allowlist. Prefer explicit columns over SELECT star. Use QueryRow for one record and Query for multiple rows; always handle no-row and scan errors.

~~~go
package main

import "fmt"

const getNoteSQL = "SELECT id, title FROM notes WHERE id = $1"

func main() {
	requestedID := int64(41)
	fmt.Printf("query: %s; bound id: %d\n", getNoteSQL, requestedID)
}
~~~

Expected output:

~~~text
query: SELECT id, title FROM notes WHERE id = $1; bound id: 41
~~~

A real call passes requestedID as a separate argument, for example QueryRow(ctx, getNoteSQL, requestedID). If a caller chooses an order field, map a small enum to one of several fixed SQL strings instead of placing the identifier in a placeholder.

N+1 occurs when a list query is followed by one additional query per row. Fetch related values with a JOIN, a grouped query, or two set-based queries using an array parameter. Eagerly joining one-to-many tables can duplicate parent rows, so choose a query shape based on the result contract.

~~~sql
SELECT n.id, n.title, n.updated_at, COUNT(c.id) AS comment_count
FROM notes AS n
LEFT JOIN comments AS c ON c.note_id = n.id
WHERE n.owner_id = $1
GROUP BY n.id, n.title, n.updated_at
ORDER BY n.updated_at DESC, n.id DESC
LIMIT $2;
~~~

Expected result for an owner with two notes:

~~~text
Each returned note includes its comment_count in the same database round trip.
~~~

> **Warning:** A bound value cannot replace a SQL identifier. Use a reviewed allowlist for dynamic ordering.

> **Common mistakes:** Building SQL with fmt.Sprintf for user values; forgetting Scan order; returning rows before checking rows.Err; issuing one query per parent in a loop.

> **Idiomatic way:** Keep SQL explicit, bind values, and shape queries around the data the caller needs.

#### Mid-chapter task 2 — Remove an N+1 query

**Description:** A handler loads 50 notes and then counts comments by running one query per note.

**Requirements:** Replace it with a grouped JOIN query that returns each note and its comment count. Preserve notes with zero comments and a stable newest-first order.

**Example input/output:** Two notes with 3 and 0 comments are returned by one query with counts 3 and 0.

**Hint:** LEFT JOIN keeps parents with no child rows; GROUP BY must include selected non-aggregate columns.

**Difficulty:** Medium.

**Reference:** [Task 2 solution](../solutions/ch14/task02/README.md).

### 3. Transactions, locking, and isolation

A transaction groups related statements so they commit or roll back together. Begin with the caller's context, defer rollback as a safety net, and commit only after every required operation succeeds. The deferred rollback is harmless after a successful commit. Keep transactions short and do not make network calls while holding locks. Isolation levels define which concurrent changes a transaction can observe; PostgreSQL Read Committed is the default. Serializable can prevent anomalies but may abort a transaction, so callers need bounded retry for serialization failures.

~~~go
package main

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func transfer(ctx context.Context, pool *pgxpool.Pool, fromID, toID, cents int64) error {
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})
	if err != nil { return err }
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "UPDATE accounts SET balance_cents = balance_cents - $1 WHERE id = $2 AND balance_cents >= $1", cents, fromID); err != nil { return err }
	if _, err := tx.Exec(ctx, "UPDATE accounts SET balance_cents = balance_cents + $1 WHERE id = $2", cents, toID); err != nil { return err }
	if err := tx.Commit(ctx); err != nil { return err }
	return nil
}

func main() { fmt.Println("transfer uses one serializable transaction") }
~~~

Expected output:

~~~text
transfer uses one serializable transaction
~~~

The sample is a transaction-shape illustration, not a complete transfer: production code also validates positive amounts, checks affected row counts, verifies the destination exists, and handles serialization retries. For a transfer between rows, lock them in stable ID order or use conditional updates and verify exactly one row changed. A lock prevents concurrent conflicting transitions but can deadlock if callers acquire rows in inconsistent order.

> **Non-idiomatic:** Begin a transaction, log an intermediate success, and then continue changing rows.
>
> **Idiomatic:** Keep all state changes inside the transaction, commit once, and publish external effects through an outbox after durable commit.

#### Mid-chapter task 3 — Make a transfer atomic

**Description:** Transfer cents between two account rows with overdraft protection.

**Requirements:** Reject non-positive amounts, update the debit side only when funds are sufficient, credit the destination, verify row counts, and commit both sides together. Lock rows in ascending account ID order. Preserve rollback on all errors.

**Example input/output:** If the source has 500 cents and 700 is requested, neither account balance changes.

**Hint:** Use SELECT ... FOR UPDATE with both IDs ordered, then validate before updates.

**Difficulty:** Hard.

**Reference:** [Task 3 solution](../solutions/ch14/task03/README.md).

### 4. Migrations, repositories, and sqlc

Schema changes should be versioned and reviewed like application code. golang-migrate applies numbered up migrations and supports matching down migrations for local/test rollback. Production data migrations need deliberate rollout and backup plans; a down migration is not always safe after new writes. Run migrations as a separate release step rather than having every API replica race at startup.

A repository owns persistence operations needed by a domain or application layer. Keep the contract focused on real queries and transaction boundaries; avoid a generic repository that tries to model every possible SQL operation. sqlc reads annotated SQL and schema files and generates typed Go methods. Generated code reduces repetitive scan logic but does not replace SQL review, migration review, or tests.

~~~sql
-- name: GetNote :one
SELECT id, title, body, created_at, updated_at
FROM notes
WHERE id = $1;

-- name: ListNotes :many
SELECT id, title, body, created_at, updated_at
FROM notes
ORDER BY updated_at DESC, id DESC
LIMIT $1 OFFSET $2;
~~~

Expected generated method names:

~~~text
GetNote(ctx, id)
ListNotes(ctx, limit, offset)
~~~

Pin generator versions and inspect generated diffs. sqlc can target pgx/v5 and database/sql. It will faithfully generate code for unsafe SQL too, so the query author still owns correctness and authorization scope.

### 5. PostgreSQL integration tests

Unit tests can exercise pure validation and domain behavior without a database. Integration tests verify SQL, constraints, migrations, and driver behavior against PostgreSQL. Prefer a disposable database. The project test uses Testcontainers only when explicitly enabled and Docker is available. If a learner instead provides DATABASE_URL, it must point to a disposable test database; never run destructive test setup against a production URL. Each test should clean up its container or schema and use bounded startup/context deadlines.

~~~go
package integration

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestPostgresContainerCanStart(t *testing.T) {
	if os.Getenv("RUN_TESTCONTAINERS") != "1" { t.Skip("set RUN_TESTCONTAINERS=1 when Docker is available") }
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	container, err := testcontainers.Run(ctx, "postgres:16-alpine",
		testcontainers.WithEnv(map[string]string{"POSTGRES_USER": "course", "POSTGRES_PASSWORD": "course-test", "POSTGRES_DB": "course_test"}),
		testcontainers.WithExposedPorts("5432/tcp"),
		testcontainers.WithWaitStrategy(wait.ForLog("database system is ready to accept connections").WithOccurrence(2).WithStartupTimeout(75*time.Second)),
	)
	if err != nil { t.Fatal(err) }
	t.Cleanup(func() { if err := testcontainers.TerminateContainer(container); err != nil { t.Errorf("terminate database: %v", err) } })
	port, err := container.MappedPort(ctx, "5432/tcp")
	if err != nil { t.Fatal(err) }
	fmt.Println("PostgreSQL ready on mapped port", port.Port())
}
~~~

Expected output with Docker and RUN_TESTCONTAINERS=1:

~~~text
PostgreSQL ready on mapped port <assigned port>
~~~

The port is allocated dynamically. The test verifies service readiness, then the project repository integration tests exercise actual queries. Unit CI can leave the variable unset and report the container test as skipped, while a dedicated Docker CI job runs it explicitly.

## Chapter project — Persistent Notes API

### Overview and learning goals

Extend the Chapter 13 notes API so PostgreSQL stores notes across process restarts. This project reinforces pgxpool, parameterized SQL, migrations, repository boundaries, pagination-friendly ordering, integration tests, and transaction-aware updates.

### Functional requirements

1. Preserve GET /health and CRUD routes from the prior notes project.
2. Persist notes in PostgreSQL with an identity primary key, title/body constraints, and created/updated timestamps.
3. Use pgxpool with startup Ping and configured pool bounds.
4. Apply schema changes from versioned migration files using golang-migrate.
5. Keep SQL in a focused repository and parameterize all user values.
6. Return 404 for missing IDs and map PostgreSQL errors to safe API errors.
7. List notes in stable updated_at/id order with limit and offset parameters.
8. Test repository behavior against PostgreSQL using a disposable Testcontainers database when enabled.
9. Add sqlc configuration and annotated query examples, or document the hand-written pgx alternative.

### Non-functional requirements

- No ORM; use pgx or generated sqlc queries.
- Do not run migrations concurrently in every API replica.
- Keep transactions short, rollback on errors, and check affected row counts.
- Do not concatenate user values into SQL.
- Use a test database only; integration tests require explicit opt-in.
- Check connection pool limits against total replicas.

### File structure

~~~text
ch14-persistent-notes/
├── go.mod
├── go.sum
├── README.md
├── cmd/
│   └── notes/
│       └── main.go
├── internal/
│   ├── httpapi/
│   │   ├── server.go
│   │   └── server_test.go
│   ├── notes/
│   │   └── model.go
│   └── postgres/
│       ├── repository.go
│       └── repository_test.go
├── migrations/
│   ├── 000001_create_notes.up.sql
│   └── 000001_create_notes.down.sql
├── queries/
│   └── notes.sql
└── sqlc.yaml
~~~

### File-by-file description

- go.mod declares Go 1.23 and pins pgx v5.7.6 plus the opt-in Testcontainers dependency. It must not include an ORM.
- go.sum contains checksums generated by Go tooling. It must not be edited manually.
- README.md documents environment variables, migration commands, API commands, integration-test opt-in, and the disposable-database warning.
- cmd/notes/main.go parses runtime configuration, creates a pgx pool and repository, wires HTTP routes, starts the server, and shuts it down on signals. It must not embed SQL query logic.
- internal/httpapi/server.go maps HTTP routes, JSON validation, repository results, and safe statuses. It must not construct SQL strings.
- internal/httpapi/server_test.go tests request validation and HTTP status mapping with a fake repository. It must not require a running PostgreSQL service.
- internal/notes/model.go defines Note, repository methods, and ErrNotFound. It must not import pgx or net/http.
- internal/postgres/repository.go implements the note repository with pgxpool and parameterized queries. It must not decide HTTP status codes or read process environment.
- internal/postgres/repository_test.go starts PostgreSQL through Testcontainers when enabled, creates a disposable schema, and tests repository CRUD and constraints. It must not connect to production or depend on public network services.
- migrations/000001_create_notes.up.sql creates the notes schema with constraints and indexes. It must not destroy existing application data.
- migrations/000001_create_notes.down.sql removes the notes table for disposable rollback. It must not be run as a production rollback after data has been written without an explicit plan.
- queries/notes.sql contains named, parameterized sqlc queries for note CRUD and ordering. It must not concatenate values or omit tenant/owner scoping if multi-user access is added.
- sqlc.yaml configures PostgreSQL schema/query paths and pgx/v5 code generation. It must not check generated code into an unrelated package.

### Step-by-step build guide

1. Define Note and a small Repository interface with Create, Get, List, Update, and Delete.
2. Add the migration with an identity key, non-empty title constraint, timestamps, and an index on updated_at and id.
3. Add sqlc query annotations and sqlc.yaml; pin the generator version. Alternatively implement the same queries with pgxpool.
4. Configure pgxpool from DATABASE_URL, set MaxConns/MinConns/MaxConnLifetime, and Ping with a startup deadline.
5. Implement repository methods with explicit column lists and bound parameters.
6. Map pgx.ErrNoRows to ErrNotFound and map uniqueness/constraint errors without exposing database details.
7. Wire repository operations into the Chapter 13 routes and keep HTTP JSON behavior at the adapter layer.
8. Add a Testcontainers integration test gated by RUN_TESTCONTAINERS=1, apply the migration to the disposable DB, and exercise CRUD.
9. Run migrations as a separate command before starting the API.
10. Test under -race and verify connections are returned to the pool.

### Acceptance criteria

- go build ./..., go vet ./..., go test ./..., and go test -race ./... pass.
- Unit tests pass with no database.
- With RUN_TESTCONTAINERS=1 and Docker available, PostgreSQL integration tests apply the migration and pass CRUD checks.
- With a disposable DATABASE_URL, the documented manual migration and API flow persists a note across process restart.
- A missing ID maps to 404; malformed SQL input cannot change query structure.
- Listing uses one bounded query rather than one query per note.
- Pool shutdown closes connections and the API exits cleanly.

### Stretch goals

- Add keyset pagination on the stable (updated_at, id) ordering.
- Add a transaction that updates a note and an audit row together.
- Add query-plan evidence with EXPLAIN ANALYZE for the list index.

**Reference solution:** [Persistent notes API reference](../solutions/ch14/project/README.md).

## Recap

- database/sql.DB is a pool handle; configure its connection budget and ping at startup.
- pgx provides native PostgreSQL support and a database/sql adapter.
- Use parameters for values and allowlists for identifiers.
- Transactions group state changes and need a clear commit boundary.
- Serializable isolation can abort and requires retry policy.
- Version migrations and run them as a separate deployment step.
- Keep repositories focused and SQL visible; sqlc generates typed wrappers but does not judge query design.
- Set-based joins avoid N+1 query loops.
- Integration tests should use disposable PostgreSQL and explicit opt-in.

## Self-check quiz

1. What does sql.Open create, and why should startup also call PingContext?
2. Why can a placeholder not safely represent a column name?
3. What should happen to two updates in one transaction if the second fails?
4. What does sqlc generate, and what remains the engineer's responsibility?
5. Why should a Testcontainers test be gated from ordinary unit runs?

<details>
<summary>Answers</summary>

1. It creates a pool handle without necessarily opening a network connection; PingContext verifies connectivity within a deadline.
2. SQL parameters represent values, while identifiers change query structure and must be selected from fixed or allowlisted SQL.
3. The transaction should roll back so neither partial update is committed.
4. It generates typed query methods from SQL and schema, while query correctness, authorization, migrations, and tests remain the engineer's responsibility.
5. It requires Docker, image access, and more time, while ordinary unit tests should remain fast and infrastructure-independent.

</details>

## Further reading

- [database/sql package](https://pkg.go.dev/database/sql)
- [pgx documentation](https://pkg.go.dev/github.com/jackc/pgx/v5)
- [PostgreSQL transaction isolation](https://www.postgresql.org/docs/current/transaction-iso.html)
- [golang-migrate](https://github.com/golang-migrate/migrate)
- [sqlc documentation](https://docs.sqlc.dev/)
- [Use the index, Luke — N+1 queries](https://use-the-index-luke.com/sql/join/nested-loops-join-n1-problem)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)
- [Go Proverbs](https://go-proverbs.github.io/)

