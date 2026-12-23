# Chapter 13 — Async Rust and Tokio
## Title and Overview

Async Rust lets a task suspend while it waits for network, timers, or other asynchronous work, so one runtime thread can make progress on many tasks. The model is explicit: an `Future` is state, an executor polls it, and every `.await` is a point where execution may yield. That helps services use threads efficiently, but it also makes cancellation, backpressure, blocking work, and shutdown part of correctness.

The standard-library and Tokio examples, plus the async pipeline reference, were formatted, linted, tested, and run on Rust 1.100.1. Tokio 1.44.2 and futures-util 0.3.31 are pinned in separate Cargo.lock files. The global dependency-compatible MSRV remains unaudited.

## Learning Objectives

After this chapter you can...

- Explain why calling an async function creates a future and why an executor must poll it.
- Use `tokio::spawn` and `JoinSet` with owned, `Send + 'static` task state.
- Apply bounded channels as backpressure and distinguish them from unbounded queues.
- Use `select!` and timeouts while checking cancellation safety.
- Move CPU-heavy or blocking work off Tokio worker threads.
- Explain what `Pin` guarantees and where streams fit in asynchronous pipelines.
- Design graceful shutdown and avoid holding a blocking mutex across `.await`.

## Concept 1 — A future is lazy state

Calling `async fn authorize_payment(...)` constructs a future. Its body starts when an executor polls it. Polling can return `Ready(value)` or `Pending`; on `Pending`, the future arranges for its waker to be notified when it may make progress. Executors such as Tokio perform this polling and coordinate wakeups.

The std-only example below polls a future once. Its inner future is immediately ready, so the expected output is deterministic. This tiny executor stand-in is for observing the contract, not a production executor.

```rust
use std::future::Future;
use std::future::ready;
use std::task::{Context, Poll, Waker};

async fn authorize_payment(payment_id: u64) -> String {
    ready(()).await;
    format!("authorized={payment_id}")
}

fn main() {
    let mut context = Context::from_waker(Waker::noop());
    let mut authorization = Box::pin(authorize_payment(418));

    match authorization.as_mut().poll(&mut context) {
        Poll::Ready(message) => println!("{message}"),
        Poll::Pending => println!("authorization is pending"),
    }
}
```

Expected output:

```text
authorized=418
```

**Why Rust does it this way.** Async work is represented as a value that owns the state needed to resume. That makes task lifetime and cancellation explicit instead of hiding them behind a runtime-managed thread per operation.

**Common mistakes.** Assuming an async call has started work; assuming every `.await` creates a new OS thread; forgetting that a future can be dropped while pending.

> **Idiomatic way:** keep async functions small, await them from a runtime, and make blocking boundaries visible.

### Mid-chapter Task 1 — Read the poll state

- **Description:** Change the payment ID, then explain when the function body is first entered and what a `Pending` result would mean.
- **Requirements:** Keep the example safe; do not implement a general executor.
- **Example input/output:** ID `512` → `authorized=512`.
- **Hint:** Search for the first call to `poll`.
- **Difficulty:** Easy.
- **Reference solution:** [read_poll.rs](../solutions/ch13/tasks/read_poll.rs).

## Concept 2 — Spawned tasks own their work

`tokio::spawn` schedules a future and returns a join handle. The spawned future must be `Send + 'static` because it may move between runtime threads and outlive the current stack frame. A `move` closure transfers captured values into the task. Use `JoinSet` when a changing group of tasks must be joined; its completion order is not input order, so sort or key results when output order matters.

This Tokio example launches three independent settlement calculations and sorts their results before printing. Its source and output were checked with the committed lockfile on Rust 1.100.1.

```rust
use tokio::task::JoinSet;

#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    let mut jobs = JoinSet::new();
    for payment_id in [41_u64, 42, 43] {
        jobs.spawn(async move { payment_id * 10 });
    }

    let mut results = Vec::new();
    while let Some(joined) = jobs.join_next().await {
        results.push(joined?);
    }
    results.sort_unstable();
    println!("settlements={results:?}");
    Ok(())
}
```

Expected output:

```text
settlements=[410, 420, 430]
```

**Why Rust does it this way.** The type system prevents a task from silently borrowing a stack local that may disappear before the task finishes. Moving owned data makes the task boundary reviewable.

**Common mistakes.** Borrowing a local into a spawned task, forgetting `move`, ignoring a task's join error, or assuming concurrent completion order is stable.

> **Warning:** never hide task failure with `let _ = handle.await` on a path where losing that result would lose money or audit evidence.

### Mid-chapter Task 2 — Make concurrency bounded

- **Description:** Change a fan-out design that spawns one task for every input row into a design with a fixed worker limit.
- **Requirements:** State the maximum in-flight work, explain how failures are collected, and preserve output identity.
- **Example input/output:** 10,000 rows and limit 8 → no more than 8 active jobs.
- **Hint:** A semaphore or a fixed set of workers can enforce the bound.
- **Difficulty:** Medium.
- **Reference solution:** [join_set.rs](../solutions/ch13/examples/join_set.rs).

## Concept 3 — Bounded channels create backpressure

A bounded Tokio MPSC channel has a fixed capacity. When it is full, `send().await` waits until the receiver frees space. The producer therefore slows when downstream is slower, instead of growing memory without limit. An unbounded queue removes that waiting and can turn a downstream outage into memory exhaustion.

```rust
#[tokio::main]
async fn main() -> Result<(), tokio::task::JoinError> {
    let (sender, mut receiver) = tokio::sync::mpsc::channel(2);
    let producer = tokio::spawn(async move {
        for sequence in 1..=3 {
            if sender.send(sequence).await.is_err() {
                return;
            }
        }
    });

    while let Some(sequence) = receiver.recv().await {
        println!("item={sequence}");
    }
    producer.await?;
    Ok(())
}
```

Expected output:

```text
item=1
item=2
item=3
```

**Why Rust does it this way.** Backpressure is an explicit async wait. The producer retains its item while suspended, and ownership transfers only after the send succeeds.

**Common mistakes.** Replacing bounded channels with unbounded channels “for speed”; failing to handle a closed receiver; using an arbitrary capacity without measuring queue depth and latency.

> **Tip:** capacity is a resource policy. Start with a small bound, measure producer wait time and queue depth, then tune it.

### Mid-chapter Task 3 — Trace cancellation and failure

- **Description:** Draw a timeline for a producer blocked in send when the consumer exits.
- **Requirements:** Identify the send error, task completion, and what evidence should be logged.
- **Example output:** receiver closed → send returns error → producer exits → no silent success record.
- **Hint:** A successful queue send is not the same as a completed business operation.
- **Difficulty:** Medium.
- **Reference solution:** [failure_timeline.md](../solutions/ch13/tasks/failure_timeline.md).

## Concept 4 — select, timeouts, and cancellation safety

`tokio::select!` polls multiple branches and runs the first branch that completes; the other branch futures are dropped. A timeout has the same practical issue: after the deadline, the wrapped future is dropped. That is safe only when dropping the in-flight operation leaves the system in a valid state. A timeout bounds waiting; it does not undo a remote side effect already accepted by a server.

```rust
use std::time::Duration;
use tokio::time::{sleep, timeout};

#[tokio::main]
async fn main() {
    tokio::select! {
        () = sleep(Duration::from_millis(1)) => println!("shutdown=selected"),
        () = sleep(Duration::from_secs(1)) => println!("work=finished"),
    }

    let timed = timeout(Duration::from_millis(1), sleep(Duration::from_secs(1))).await;
    println!("timed_out={}", timed.is_err());
}
```

Expected output:

```text
shutdown=selected
timed_out=true
```

The `sleep` futures here are safe to drop. For real services, check each operation's cancellation contract. Tokio documents `mpsc::Receiver::recv` as cancellation-safe, but that does not make every database or HTTP operation cancel-safe. Make writes idempotent and reconcile ambiguous outcomes.

**Why Rust does it this way.** Cancellation is ordinary destruction of a future. Rust does not promise that external work is rolled back when a future is dropped.

**Common mistakes.** Treating timeout as rollback; retrying a possibly committed transfer without an idempotency key; using `select!` with a non-cancel-safe operation and assuming the unfinished branch resumes later.

> **Rust Proverb/Rule of Thumb:** cancellation safety is a property of the operation and its side effects, not a property of `select!` syntax.

## Concept 5 — Blocking work, Pin, streams, and shutdown

A synchronous CPU loop or blocking file call inside an async task stops that runtime thread from polling unrelated tasks. Use `spawn_blocking` for bounded blocking work. Do not send unbounded CPU work to the blocking pool either: it has its own capacity and queueing costs.

```rust
#[tokio::main]
async fn main() -> Result<(), tokio::task::JoinError> {
    let settlement_rows = vec![10_u64, 20, 30];
    let checksum =
        tokio::task::spawn_blocking(move || settlement_rows.into_iter().sum::<u64>()).await?;
    println!("checksum={checksum}");
    Ok(())
}
```

Expected output:

```text
checksum=60
```

`Pin` means a value will not be moved through that pinned pointer once pinned. Async state machines may be !Unpin because they can hold references into their own state across suspension. Most application code should rely on APIs such as `Box::pin` and avoid writing unsafe pin projections.

A stream is an asynchronous sequence: it is to async work what `Iterator` is to synchronous work. Streams can also be infinite or stall, so they need limits and cancellation-aware consumers. Graceful shutdown usually means stopping new requests, signalling workers, draining bounded in-flight work for a deadline, and then closing resources. Avoid `std::sync::MutexGuard` across `.await`: it can block a runtime thread and often makes spawned futures fail the `Send` bound. Keep the critical section in a short lexical block, copy or move the needed value out, then await.

**Why Rust does it this way.** Pin makes address stability a type-level contract. Shutdown and lock scope remain explicit so a task's suspension points do not secretly retain scarce resources.

**Common mistakes.** Calling synchronous I/O on a runtime thread; holding a lock across network latency; assuming all streams are finite; treating runtime shutdown as a graceful application protocol.

> **Warning:** do not solve a mutex-across-await diagnostic with a broad `.clone()` until the lock and ownership lifetime are understood.
### A stream is an asynchronous sequence

This stream applies an asynchronous transformation and then takes two items. The source is mirrored by `solutions/ch13/examples/streams.rs`.

```rust
use futures_util::{StreamExt, stream};

#[tokio::main]
async fn main() {
    let payments = stream::iter([10_u64, 20, 30]);
    let receipts = payments.then(|amount| async move { amount + 1 }).take(2);
    futures_util::pin_mut!(receipts);
    let mut total = 0;
    while let Some(receipt) = receipts.next().await {
        total += receipt;
    }
    println!("total={total}");
}
```

Expected output:

```text
total=32
```

A stream can be infinite or stall, so it needs a limit or explicit termination policy. `Pin` means a value cannot be moved through the pinned pointer after pinning. Async state machines may be `!Unpin` because they can hold references into their own state across suspension. Most application code should use `Box::pin` or stream combinators rather than implement unsafe pin projections.

Graceful shutdown usually means stopping new requests, signalling workers, draining bounded in-flight work for a deadline, then closing resources. Avoid `std::sync::MutexGuard` across `.await`: it can block a runtime thread and often makes spawned futures fail the `Send` bound. Keep the critical section in a short lexical block, copy or move the needed value out, then await.

### Read a real `Send` diagnostic

This output was captured by compiling `solutions/ch13/unverified/mutex_guard_across_await.rs.txt` with `rustc --edition=2024 -`:

```text
error: future cannot be sent between threads safely
  --> <anon>:12:5
   |
12 |     require_send(&future);
   |     ^^^^^^^^^^^^^^^^^^^^^ future created by async block is not `Send`
   |
   = help: within {async block@<anon>:7:18: 7:23}, the trait `Send` is not implemented for `std::sync::MutexGuard<'_, i64>`
note: future is not `Send` as this value is used across an await
  --> <anon>:9:38
   |
 8 |         let guard = balance.lock().expect("mutex is not poisoned");
   |             ----- has type `std::sync::MutexGuard<'_, i64>` which is not `Send`
 9 |         std::future::pending::<()>().await;
   |                                      ^^^^^ await occurs here, with `guard` maybe used later
note: required by a bound in `require_send`
  --> <anon>:3:20
   |
 3 | fn require_send<T: Send>(_: &T) {}
   |                    ^^^^ required by this bound in `require_send`

error: aborting due to 1 previous error
```

Read the first line as the unsatisfied `Send` bound. The first note names the captured value that cannot cross a thread boundary; the second points at the `.await` that keeps it alive. End the guard's scope before suspension, or use an async mutex only when waiting while holding the lock is part of the design. An async mutex avoids blocking the runtime thread, but a long-held guard still delays other users of the data.

## Chapter Project — Backpressured async pipeline

### Overview and learning goals

Build a producer → bounded queue → worker → sink program that transforms payment event records. The project practices Tokio task ownership, bounded channels, task errors, shutdown behavior, and deterministic tests.

### Functional requirements

1. Read newline-delimited fixture records from the project fixture file.
2. Reject blank or malformed records with a typed error and retain the input line number.
3. Use a bounded channel with configurable positive capacity; reject capacity zero before creating the channel.
4. Process accepted records through a worker task and return results in stable source order.
5. Stop accepting new input after shutdown is requested and drain already accepted work for a bounded grace period.
6. Expose a library function so integration tests can run the pipeline without launching a process.
7. Print processed, rejected, and elapsed counts without printing payment secrets.

### Non-functional requirements

Use explicit errors, structured task joins, finite queue capacity, and cancellation-aware shutdown. Do not use `unwrap` for input or task failures. Tests use local fixtures and do not need NATS, PostgreSQL, or network access. The project passes fmt, Clippy, tests, and doc tests on Rust 1.100.1.

### File structure

```text
solutions/ch13/project/
├── Cargo.toml
├── Cargo.lock                         # generated by Cargo and committed
├── README.md
├── src/
│   ├── lib.rs
│   └── main.rs
├── tests/
│   └── pipeline.rs
├── fixtures/
│   └── payments.txt
└── docs/
    └── decisions.md
```

### File-by-file description

| File | Responsibility and required API | Must not contain |
|---|---|---|
| `Cargo.toml` | Package metadata; Tokio with only required runtime, macro, sync, time, and signal features; edition 2024 and declared compiler floor. | An unreviewed `full` feature set. |
| `Cargo.lock` | Resolved binary dependency graph generated by Cargo and committed. | Hand-written or guessed package checksums. |
| `README.md` | Requirements, build steps, and acceptance commands. | Claims that unrun commands passed. |
| `src/lib.rs` | `PipelineConfig`, `PipelineError`, and `pub async fn process_lines(input: &str, config: PipelineConfig, shutdown: watch::Receiver<bool>) -> Result<PipelineReport, PipelineError>`. | CLI argument parsing or global runtime creation. |
| `src/main.rs` | Parse arguments, read the fixture, run the pipeline, print a safe summary. | Duplicated parsing and worker policy. |
| `tests/pipeline.rs` | Integration tests for stable ordering, malformed rows, zero capacity and grace, overflow, benign watch updates, and shutdown. | Private implementation access. |
| `fixtures/payments.txt` | Small deterministic records with synthetic IDs. | Real customer data or credentials. |
| `docs/decisions.md` | Channel capacity choice, cancellation contract, and shutdown policy. | Unsupported throughput claims. |

### Step-by-step build guide

1. Define input and report types plus parse errors; keep line numbers in errors.
2. Parse the entire fixture into validated messages before starting side effects.
3. Add a bounded queue and one worker; prove capacity zero is rejected.
4. Add a result channel and restore source ordering by sequence number.
5. Add task joins and propagate panics or cancellation as typed failures.
6. Add shutdown signalling and a finite drain deadline; document what happens to work that exceeds it.
7. Add fixture-based integration tests and test malformed input, closed channels, and shutdown.
8. Inspect cancellation and lock scopes; run the local acceptance commands after registry access returns.

### Acceptance criteria

From `solutions/ch13/project`, these commands pass on Rust 1.100.1:

```bash
cargo fmt --all -- --check
cargo clippy --all-targets -- -D warnings
cargo test --all-targets
cargo test --doc
cargo run -- fixtures/payments.txt
```

Expected CLI summary: `processed=3 rejected=0`. A malformed fixture test must identify the correct line, zero capacity must return an error, and a shutdown test must prove accepted items are either drained or reported as unfinished.

### Stretch goals

- Use `JoinSet` with a fixed concurrency limit and preserve stable output order.
- Add a cancellation-safe retry policy for an idempotent downstream request.
- Record queue wait time and worker latency with `tracing` without adding unbounded-cardinality fields.

## Recap

- An async function constructs a future; polling drives it.
- Spawned tasks need owned, `Send + 'static` state.
- Bounded queues apply backpressure and cap queued memory.
- Losing a `select!` branch drops that future.
- A timeout bounds waiting but does not roll back a committed side effect.
- Move CPU-heavy work off the runtime thread and bound it too.
- Keep synchronous mutex guards out of suspension points.
- Design shutdown as an explicit drain protocol.

## Self-check quiz

1. When does an async function body begin to run?
2. Why does `tokio::spawn` require a future that is `'static`?
3. What does a full bounded MPSC channel make the sender do?
4. What happens to losing futures in `select!`, and why does cancellation safety matter?
5. Why can a timeout not safely imply that a remote write did not happen?

<details>
<summary>Answers</summary>

1. When an executor polls the future returned by the call.
2. The spawned task may outlive the caller's stack frame.
3. Wait until the receiver consumes an item or the channel closes.
4. They are dropped; side effects may already have happened, so retries need a safe contract such as idempotency.
5. The remote service may commit before the local timeout is observed.

</details>

## Further reading

- The Rust Book, Chapter 17, “Fundamentals of Asynchronous Programming”: https://doc.rust-lang.org/book/ch17-00-async-await.html
- Rust By Example, “Async/Await”: https://doc.rust-lang.org/rust-by-example/async.html
- The std documentation for `Future`, `Poll`, `Pin`, and `Wake`.
- Tokio tutorial: https://tokio.rs/tokio/tutorial
- Tokio API docs for `JoinSet`, `select!`, bounded MPSC channels, `spawn_blocking`, timeouts, and cancellation safety.
- Rust API Guidelines and Rust Design Patterns.

