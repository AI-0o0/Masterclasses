# Chapter 17 — Design Patterns and Architecture in Go

## Overview

Architecture is a set of boundaries that keep change local. Go favors explicit dependencies, small interfaces, and simple data flow over framework configuration. This chapter applies functional options, manual dependency injection, hexagonal boundaries, repository/service/handler layering, idempotency, retry backoff, circuit breaking, and an outbox boundary to a notes service.

## Learning Objectives

- Build configurable components with validated functional options.
- Wire dependencies manually and keep domain code independent of transports.
- Distinguish repository, service, handler, and port responsibilities.
- Make writes idempotent and classify retryable failures.
- Explain an outbox and circuit breaker without hiding failure semantics.
- Recognize over-abstraction and Java-style patterns in Go.

## Concepts

### 1. Functional options are named configuration

~~~go
package main
import "fmt"
type Server struct { Address string; MaxBody int }
type Option func(*Server) error
func WithAddress(address string) Option { return func(s *Server) error { s.Address = address; return nil } }
func WithMaxBody(bytes int) Option { return func(s *Server) error { if bytes < 1 { return fmt.Errorf("max body must be positive") }; s.MaxBody = bytes; return nil } }
func NewServer(options ...Option) (*Server, error) { s := &Server{Address: ":8080", MaxBody: 1<<20}; for _, option := range options { if err := option(s); err != nil { return nil, err } }; return s, nil }
func main() { s, _ := NewServer(WithAddress(":9090"), WithMaxBody(4096)); fmt.Printf("address=%s max_body=%d\n", s.Address, s.MaxBody) }
~~~

Expected output: address=:9090 max_body=4096.

Validate options while constructing the component. Do not make every field public merely to avoid a constructor. Keep options orthogonal and avoid an option that silently changes security policy.

> **Why Go does it this way:** function values let an API offer named optional settings without overloaded constructors or a framework.
>
> **Common mistakes:** ignoring constructor errors, nil options, and order-dependent options that overwrite unrelated fields.
>
> **Idiomatic way:** use a plain Config struct for required data and a few options only when they improve call-site clarity. A two-field component rarely needs a dozen options.

#### Mid-chapter task 1 — Validate options

**Requirements:** Add WithClock and WithTimeout options; reject a zero clock and non-positive timeout; keep defaults deterministic in tests.

**Example input/output:** Invalid timeout returns the message timeout must be positive.

**Hint:** Apply options in order and return the first error. **Difficulty:** Easy. **Reference:** [Task 1](../solutions/ch17/task01/README.md).

### 2. Manual dependency injection keeps boundaries visible

~~~go
package main
import "fmt"
type Note struct { ID, Body string }
type NoteRepository interface { Save(Note) error }
type Service struct { repository NoteRepository }
func NewService(repository NoteRepository) *Service { return &Service{repository: repository} }
type memoryRepository struct { notes []Note }
func (r *memoryRepository) Save(note Note) error { r.notes = append(r.notes, note); return nil }
func main() { repository := &memoryRepository{}; _ = NewService(repository); fmt.Printf("repository_injected=%t\n", repository != nil) }
~~~

Expected output: repository_injected=true.

The service depends on the smallest capability it needs. The concrete repository is returned from construction, while the service accepts an interface. Avoid an interface for every struct and avoid a dependency container that hides the graph.

In a hexagonal design, a port names an application capability and an adapter connects it to HTTP, PostgreSQL, or messaging. Repository code owns SQL and mapping. Service code owns business invariants and transaction boundaries. Handler code owns HTTP decoding and response codes. Dependencies point toward the domain; the domain imports neither SQL nor HTTP.

> **Common mistakes:** a generic BaseRepository with CRUD methods for every table; a handler that starts SQL transactions; constructors that reach into global state.
>
> **Idiomatic way:** wire concrete dependencies in main, define interfaces where they are consumed, and introduce a package boundary only when it has a clear responsibility.
>
> **Go Proverb:** The bigger the interface, the weaker the abstraction.

#### Mid-chapter task 2 — Separate ports from adapters

**Requirements:** Move HTTP request parsing out of a service, inject a fake repository, and test a duplicate-title rule without a network server.

**Example input/output:** Duplicate title returns a typed conflict; repository Save is called once. **Hint:** Keep domain errors transport-neutral. **Difficulty:** Medium. **Reference:** [Task 2](../solutions/ch17/task02/README.md).

### 3. Idempotency, retries, and circuit breakers are explicit policies

~~~go
package main
import (
 "fmt"
 "time"
)
func retryDelay(attempt int, base time.Duration) time.Duration { delay := base; for i := 0; i < attempt; i++ { if delay >= 15*time.Second { return 30*time.Second }; delay *= 2 }; return delay }
func main() { fmt.Printf("attempt_3=%s attempt_10=%s\n", retryDelay(3, 100*time.Millisecond), retryDelay(10, 100*time.Millisecond)) }
~~~

Expected output: attempt_3=800ms attempt_10=30s.

An idempotency key maps a client operation to a stored result and request fingerprint. A retry policy must distinguish temporary transport failures from validation or authorization errors. A circuit breaker prevents a failing dependency from consuming all workers; it must expose open/half-open/closed state and a bounded probe.

> **Warning:** Retrying a non-idempotent money movement without a key can duplicate the side effect.

#### Mid-chapter task 3 — Classify an operation

**Requirements:** Return retryable=true for timeout and 503, false for 400, 401, and conflict; preserve the original error as context.

**Example input/output:** 503 maps to retry=true; 409 maps to retry=false. **Difficulty:** Medium. **Reference:** [Task 3](../solutions/ch17/task03/README.md).

### 4. Outbox boundaries make publication recoverable

Write the business change and an outbox row in one transaction. A worker claims pending rows, publishes an event with a stable ID, and marks the row delivered. Delivery is at least once, so consumers deduplicate. A handler should not publish directly after committing a database transaction because a process crash can lose the event.

~~~go
package main

import "fmt"

type Event struct { ID, Type string }
func publishPending(events []Event, send func(Event) error) []Event {
	for len(events) > 0 {
		if err := send(events[0]); err != nil { return events }
		events = events[1:]
	}
	return events
}
func main() {
	remaining := publishPending([]Event{{ID: "evt-42", Type: "note.created"}}, func(Event) error { return fmt.Errorf("broker unavailable") })
	fmt.Printf("pending_after_failure=%d\n", len(remaining))
}
~~~

Expected output: pending_after_failure=1.

The callback boundary makes failure observable. In the database version, acknowledgment is durable state, not removing a slice element. A crash after the broker accepts the event but before the worker records success produces a duplicate; the event ID is therefore mandatory for consumers.

> **Common mistakes:** marking delivered before publishing, discarding a failed event, and promising exactly-once delivery across a database and broker.
>
> **Idiomatic way:** use one database transaction for state plus outbox, publish with a stable event ID, and acknowledge only after success.

### 5. Circuit breakers limit repeated dependency failures

A breaker is closed during normal operation, open after repeated failures, and half-open while allowing a bounded probe after a cooldown. Unlike retries, it reduces calls during an outage. Count dependency failures rather than user validation errors. A production implementation needs synchronization and a fake-clock test for state transitions.

~~~go
package main

import (
	"fmt"
	"time"
)

type Breaker struct { failures int; openUntil time.Time; probing bool }
func (b *Breaker) Allow(now time.Time) bool {
	if b.openUntil.IsZero() { return true }
	if now.Before(b.openUntil) || b.probing { return false }
	b.probing = true
	return true
}
func (b *Breaker) Result(now time.Time, success bool) {
	if success { *b = Breaker{}; return }
	b.failures++
	if b.probing || b.failures >= 3 { b.probing = false; b.openUntil = now.Add(time.Second) }
}
func main() {
	now := time.Unix(0, 0)
	b := &Breaker{}
	for range 3 { b.Result(now, false) }
	fmt.Printf("during_cooldown=%t probe=%t\n", b.Allow(now), b.Allow(now.Add(2*time.Second)))
}
~~~

Expected output: during_cooldown=false probe=true.

This single-threaded model teaches transitions; it is not a concurrent network wrapper. The request still needs a deadline and the operation still needs idempotency. Do not use a breaker to hide errors or automatically retry a payment mutation.

## Chapter Project — Refactor the Notes Service

### Overview and learning goals

Refactor the Chapter 13 notes API into domain, ports, application service, and HTTP adapter packages. Add idempotent create requests, retry classification, and an in-memory outbox publisher.

### Functional requirements

1. POST /v1/notes accepts Idempotency-Key and returns the same response for the same key and payload.
2. A changed payload with an existing key returns 409.
3. GET /v1/notes/{id} remains transport-compatible with Chapter 13.
4. Successful creates append one outbox event and a fake publisher can drain it.

### Non-functional requirements

Use context, typed domain errors, table-driven tests, no framework container, and no repository calls from handlers.

### File structure

~~~text
refactored-notes/
├── README.md
├── go.mod
├── cmd/notes/main.go
└── internal/
    ├── domain/note.go
    ├── ports/ports.go
    ├── service/notes.go
    ├── service/notes_test.go
    ├── adapter/memory/repository.go
    └── transport/http/server.go
~~~

### File-by-file description

- README.md: requirements and architecture boundaries; no implementation.
- go.mod: Go 1.23 module.
- cmd/notes/main.go: manual wiring and graceful shutdown; no business rules.
- internal/domain/note.go: Note and typed errors; no HTTP or SQL.
- internal/ports/ports.go: small repository/outbox interfaces; no concrete adapters.
- internal/service/notes.go: validation, idempotency, and event creation; no JSON.
- internal/service/notes_test.go: fake-based service tests.
- internal/adapter/memory/repository.go: local adapter; no authorization policy.
- internal/transport/http/server.go: request decoding, status mapping, and middleware only.

### Step-by-step build guide

1. Move Note and errors into domain.
2. Define repository and event sink ports from the service's required methods.
3. Implement idempotency storage keyed by request key and payload hash. This local service has one tenant and one write route; a multi-tenant adapter must additionally scope uniqueness by tenant and route.
4. Make create return a stable result and append an event atomically in the memory adapter.
5. Add HTTP mapping for conflict and validation errors.
6. Test duplicate, payload mismatch, and publisher failure behavior.

### Acceptance criteria

~~~bash
go test ./...
go test -race ./...
go vet ./...
~~~

The starter is [here](../projects/ch17-architecture/README.md); the reference is [here](../solutions/ch17/project/README.md).

### Stretch goals

- Add a PostgreSQL outbox with row-claim locking.
- Add a three-state circuit breaker with a fake clock.
- Add OpenAPI generation at the HTTP boundary.

## Recap

- Options should produce a validated component.
- Manual wiring makes ownership and failure visible.
- Interfaces belong at the consumer boundary.
- Idempotency needs a request fingerprint and stored result.
- Retries require error classification and backoff.
- Outbox publication is at least once and needs deduplication.

## Self-check quiz

1. Where should an interface usually be declared?
2. What makes a retry safe?
3. Why does an outbox row share a transaction with the business change?
4. What is a circuit breaker protecting?
5. Which layer should map a domain conflict to HTTP 409?

<details><summary>Answers</summary>

1. Near the consumer that needs the capability.
2. The operation is idempotent or has an idempotency key and the failure is retryable.
3. So a committed state change cannot lose its event during a process crash.
4. Dependency capacity and the caller from repeated failing calls.
5. The transport adapter, while the domain exposes a transport-neutral error.

</details>

## Further reading

- [Effective Go](https://go.dev/doc/effective_go)
- [Go documentation](https://go.dev/doc/)
- [Go Blog: package names](https://go.dev/blog/package-names)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- [Go Proverbs](https://go-proverbs.github.io/)
- [context](https://pkg.go.dev/context)
- [errors](https://pkg.go.dev/errors)
