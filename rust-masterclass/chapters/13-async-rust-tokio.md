# Chapter 13 — Async Rust and Tokio

## Title and Overview

This chapter develops futures, async/await, executors, spawning, JoinSet, select, bounded channels, cancellation, timeouts, spawn_blocking, Pin, streams, graceful shutdown. It connects each design choice to observable behavior, tests, and operational consequences. Tokio and async-nats, SQLx, and Axum sections are written, unverified in this environment.

## Learning Objectives

After this chapter you can...

- Explain the core model and its failure modes.
- Read the relevant compiler, runtime, or tool diagnostic.
- Separate policy from I/O with explicit interfaces.
- Write deterministic tests for success and boundary failures.
- State which verification is local and which remains blocked.

## Concept 1 — Model and boundary

An async function returns a Future; no work happens until an executor polls it. Await points yield to the executor, so blocking work must leave the runtime.

Runnable reference status: written, unverified in this environment because the required external dependency set cannot be fetched. The reference is stored under solutions/ch13/unverified/example.rs.txt and is outside the passing workspace.

~~~text
See solutions/ch13/unverified/example.rs.txt for the dependency-backed reference snippet.
Restore registry access, inspect current crate documentation, and compile it before use.
~~~

**Why Rust does it this way.** Explicit ownership, error, and boundary contracts expose invalid assumptions early.

**Common mistakes.** Copying a framework example without checking its version, hiding failures in unwrap, and treating an unverified command as a pass.

> **Tip:** write the smallest pure function first, then put the adapter around it.

> **Warning:** this chapter’s external-crate checks are tokio and async-nats, sqlx, and axum sections are written, unverified in this environment.

### Mid-chapter Task 1 — Trace the boundary

- **Description:** Identify the ownership, cancellation, serialization, or deployment boundary.
- **Requirements:** Name the input, output, failure, and test seam.
- **Example output:** boundary=explicit; failure=classified; test=deterministic.
- **Hint:** Draw the data flow before selecting a crate API.
- **Difficulty:** Easy.
- **Reference:** solutions/ch13/tasks/boundary.rs.txt.

## Concept 2 — Failure handling

tokio::spawn requires owned task state. JoinSet groups task results; select chooses the first ready branch and cancellation must be safe at each await.

**Idiomatic way:** represent expected failures in Result or a typed status, attach context at the boundary, and preserve structured evidence.

### Mid-chapter Task 2 — Write a failure timeline

- **Description:** Document one partial operation.
- **Requirements:** Include first side effect, failure, recovery, and evidence.
- **Example output:** side_effect=recorded; recovery=bounded; evidence=structured.
- **Hint:** A retry is safe only when classified and idempotent.
- **Difficulty:** Medium.
- **Reference:** solutions/ch13/tasks/failure_timeline.md.

## Concept 3 — Production tradeoffs

Bounded channels express backpressure. A timeout limits waiting but does not automatically make an operation cancel-safe.

**Why Rust does it this way.** Rust makes hidden costs visible: allocations, lifetimes, blocking, error propagation, and unsafe boundaries must be chosen rather than assumed.

### Mid-chapter Task 3 — Review the production tradeoff

- **Description:** Review a design for an unbounded queue, hidden clone, missing timeout, or unscoped query.
- **Requirements:** Propose one measurable correction and one test.
- **Example output:** correction=bounded_resource; test=boundary_is_reported.
- **Hint:** State the resource limit in the requirement.
- **Difficulty:** Hard.
- **Reference:** solutions/ch13/tasks/review.md.

## Concept 4 — Verification boundary

The standard-library portions of this repository are verified by scripts/verify.sh. Required external crates, services, Docker images, coverage tools, or platform-specific debuggers are tokio and async-nats, sqlx, and axum sections are written, unverified in this environment.. Follow VERIFY_LOCALLY.md before marking them complete.

## Chapter Project — Backpressured async pipeline

### Overview and learning goals

Apply this chapter and earlier chapters to Backpressured async pipeline. The project has a thin entry point, typed errors, deterministic tests, and a documented operational boundary.

### Functional requirements

1. Implement the core behavior described by the project name.
2. Validate external input before expensive or irreversible work.
3. Return or record failures with enough context to diagnose them.
4. Provide a health or completion signal appropriate to the project.
5. Test success, malformed input, and one boundary condition.

### Non-functional requirements

Bound queues, bodies, retries, and resource use. Keep secrets out of logs. Mark dependency-backed checks written, unverified in this environment until they run.

### File structure

~~~text
solutions/ch13/project/
├── Cargo.toml
├── Cargo.lock
├── README.md
├── src/{lib.rs,main.rs}
├── tests/integration.rs
├── fixtures/
└── docs/decisions.md
~~~

### File-by-file description

| File | Responsibility | Must not contain |
|---|---|---|
| Cargo.toml | Package metadata and inspected dependencies. | Unreviewed features. |
| Cargo.lock | Pinned binary resolutions. | Manual edits. |
| README.md | Requirements, milestones, and checks. | Duplicate implementation. |
| src/lib.rs | Pure policy types, traits, and checked functions. | Startup or secret logging. |
| src/main.rs | Configuration, startup, shutdown, and output. | Duplicated domain rules. |
| tests/integration.rs | Public behavior tests. | Private access. |
| fixtures/ | Deterministic local inputs. | Credentials. |
| docs/decisions.md | Tradeoffs and operational notes. | Unverified claims. |

### Step-by-step build guide

1. Define domain types and errors.
2. Define ports or pure functions before adapters.
3. Implement success and boundary failures.
4. Add deterministic tests.
5. Add the external adapter only after dependency inspection.
6. Run fmt, clippy, tests, docs, and chapter-specific checks.

### Acceptance criteria

Std-only checks must pass locally. Dependency-backed commands are in VERIFY_LOCALLY.md and remain written, unverified in this environment.

### Stretch goals

- Add a property test or benchmark after registry access returns.
- Add failure injection.
- Add an operational runbook section.

## Recap

- Make boundaries explicit.
- Keep policy testable without infrastructure.
- Bound resource use and classify failures.
- Treat observability as behavior.
- Never report unavailable dependencies or services as verified.

## Self-check quiz

1. What boundary does this chapter make explicit?
2. Which failure must be represented rather than hidden?
3. What resource or security limit is required?
4. Which check is blocked locally?
5. What belongs in the pure policy layer?

<details>
<summary>Answers</summary>

1. The chapter-specific execution or deployment boundary.
2. The expected failure callers or operators must act on.
3. The limits in the non-functional requirements and project specification.
4. The external-crate, service, or tool check marked written, unverified.
5. Domain rules, typed errors, and deterministic transformations.

</details>

## Further reading

- The Rust Book
- Rust by Example
- The Rustonomicon where relevant
- Standard library documentation
- The Cargo Book
- Rust API Guidelines
- Rust Design Patterns
- Relevant crate documentation after registry access returns
