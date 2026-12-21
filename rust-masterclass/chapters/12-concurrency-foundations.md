# Chapter 12 — Concurrency Foundations

## Title and Overview

Concurrency means making progress with more than one flow of execution. Rust ownership still applies across threads: values moved into a thread need Send, and shared references need Sync. Standard-library threads, channels, locks, atomics, and scoped threads are enough to build bounded workers before adding a framework.

The registry is unreachable, so the standard-library examples and project are verified here. Rayon and loom are explained as written, unverified in this environment; their checks are not counted as passed.

## Learning Objectives

After this chapter you can...

- Move owned data into threads and explain Send and Sync in practical terms.
- Communicate results with std::sync::mpsc channels.
- Share state with Arc and Mutex while keeping critical sections small.
- Borrow stack data safely with scoped threads.
- Use atomics for simple counters and explain ordering as part of an invariant.
- Detect poisoning and avoid lock-order deadlocks.
- Build a bounded worker pool with deterministic output order.

## Concept 1: Moving values into threads

A spawned thread may outlive the current stack frame, so a closure normally must own captured values. move transfers the captured value. The compiler checks that the captured types can cross the thread boundary.

Runnable source mirror: [move_thread.rs](../solutions/ch12/examples/move_thread.rs).

```rust
use std::thread;

fn main() {
    let payment_minor = 750;
    let worker = thread::spawn(move || payment_minor * 2);
    let doubled = worker.join().expect("worker should not panic");
    println!("doubled_minor={doubled}");
}
```

Expected output: doubled_minor=1500.

Without move, the closure may borrow a local and the compiler cannot prove that the borrowed stack value outlives the spawned thread. Treat that diagnostic as a lifetime boundary, not a request to clone every value.

**Why Rust does it this way.** Ownership transfer gives a new thread a valid value independent of the caller’s stack. Send means a value can move between threads; Sync means shared references can be used from multiple threads.

**Common mistakes.** Forgetting move at a spawn boundary; cloning a large state object reflexively; and ignoring the join result.

> **Idiomatic way:** move small inputs, use Arc for deliberately shared state, and return results through join handles or channels.

> **Rust Proverb/Rule of Thumb:** make ownership transfer explicit at the concurrency boundary.

### Mid-chapter Task 1 — Send a settlement message

- **Description:** Spawn one worker that sends a completion message.
- **Requirements:** Join the worker and print the received message.
- **Example output:** message=settlement complete.
- **Hint:** Move the sender into the closure; keep the receiver with the consumer.
- **Difficulty:** Easy.
- **Reference:** [channel.rs](../solutions/ch12/tasks/channel.rs).

## Concept 2: Channels and shared mutable state

Channels transfer ownership of messages. When workers truly need shared mutable state, Arc gives shared ownership and Mutex gives exclusive access to the inner value.

Runnable source mirror: [shared_counter.rs](../solutions/ch12/examples/shared_counter.rs).

```rust
use std::sync::{Arc, Mutex};
use std::thread;

fn main() {
    let total = Arc::new(Mutex::new(0_u64));
    let mut workers = Vec::new();
    for _ in 0..4 {
        let total = Arc::clone(&total);
        workers.push(thread::spawn(move || {
            for _ in 0..1_000 {
                let mut value = total.lock().expect("counter mutex not poisoned");
                *value += 1;
            }
        }));
    }
    for worker in workers {
        worker.join().expect("worker should not panic");
    }
    println!(
        "counter={}",
        *total.lock().expect("counter mutex not poisoned")
    );
}
```

Expected output: counter=4000.

The guard is created inside the loop and dropped each iteration. Do not perform file I/O, network calls, or another lock acquisition while holding it.

**Why Rust does it this way.** Mutex guards unlock through RAII. Arc uses atomic reference counting, so owner handles can cross threads when the inner type is thread-safe.

**Common mistakes.** Holding a lock across slow work, acquiring locks in inconsistent order, and treating poisoned state as automatically safe to use.

> **Warning:** Arc<Mutex<T>> is a tool, not a default architecture. Prefer message passing when ownership can move between stages.

> **Idiomatic way:** keep critical sections small, release guards before waiting, and define a poison-recovery policy.

### Mid-chapter Task 2 — Count completed workers with an atomic

- **Description:** Start three workers and increment one AtomicUsize per completed worker.
- **Requirements:** Join all handles and print completed=3.
- **Example output:** completed=3.
- **Hint:** The atomic counts independent events; it does not protect a compound structure.
- **Difficulty:** Medium.
- **Reference:** [atomic_counter.rs](../solutions/ch12/tasks/atomic_counter.rs).

## Concept 3: Scoped threads, atomics, poisoning, and deadlocks

thread::scope lets a thread borrow enclosing stack data because the scope waits for children before returning.

Runnable source mirror: [scoped_threads.rs](../solutions/ch12/examples/scoped_threads.rs).

```rust
use std::thread;

fn main() {
    let account_balances = [1_200_u64, 800, 450, 550];
    let total = thread::scope(|scope| {
        let (first, second) = account_balances.split_at(2);
        let first_total = scope.spawn(|| first.iter().sum::<u64>());
        let second_total = scope.spawn(|| second.iter().sum::<u64>());
        first_total.join().expect("first worker should not panic")
            + second_total.join().expect("second worker should not panic")
    });
    println!("balance_total={total}");
}
```

Expected output: balance_total=3000.

Relaxed atomic ordering is enough for a standalone count when no other memory visibility depends on that count. A mutex becomes poisoned if a thread panics while holding it; recover only after checking whether state was partially updated. Prevent deadlocks by establishing one lock order and never waiting for work that needs a lock you still hold.

**Why Rust does it this way.** Scoped lifetimes permit safe borrowed parallel reads. Atomic ordering states the synchronization guarantee instead of hiding it.

**Common mistakes.** Using a counter as a transaction, joining while holding a needed lock, and adding an unbounded queue.

> **Idiomatic way:** use scopes for borrowed reads, atomics for independent machine-word state, and an explicit recovery policy for domain locks.

### Mid-chapter Task 3 — Recover a poisoned lock deliberately

- **Description:** Let a worker panic after changing a value, then recover the value from the poisoned lock.
- **Requirements:** Join the worker and match PoisonError explicitly.
- **Example output:** recovered_value=11.
- **Hint:** PoisonError::into_inner returns the guard.
- **Difficulty:** Hard.
- **Reference:** [poison_recovery.rs](../solutions/ch12/tasks/poison_recovery.rs).

## Concept 4: Bounded data parallelism and optional crates

A bounded worker pool has a finite queue and a known worker count. The Chapter Project uses a mutex-protected VecDeque and an mpsc result channel; workers release the queue lock before classification and the coordinator sorts indexed results into input order.

Rayon provides higher-level CPU data-parallel iterators. Loom explores possible thread interleavings in synchronization tests. Both sections are written, unverified in this environment because crates.io is unreachable.

> **Warning:** do not report Rayon or loom checks as passed until dependencies are fetched and compiled.

## Chapter Project — Local-fixture URL checker

The complete specification is in [the project README](../solutions/ch12/project/README.md).

### Overview and learning goals

Build bounded OS-thread workers that classify local URL fixtures without network access. Practice ownership transfer, channels, Arc, Mutex, deterministic results, typed errors, and concurrency tests.

### Functional requirements

1. Read URL and available-path fixtures.
2. Use no more than the requested worker count.
3. Return one result per path in original order.
4. Reject a zero worker count.
5. Print checked=3 available=2 for the included fixtures.

### Non-functional requirements

Use only std, release the queue guard before classification or sending, report worker failures, and avoid real networking.

### File structure

```text
solutions/ch12/project/
├── Cargo.toml
├── Cargo.lock
├── README.md
├── fixtures/available.txt
├── fixtures/urls.txt
├── src/lib.rs
├── src/main.rs
└── tests/checks.rs
```

### File-by-file description

The project README contains the complete responsibility table. The library owns CheckStatus, CheckRecord, CheckError, and check_fixture_urls; main loads fixtures; the integration test uses only the public function; fixture files contain paths only. No file may make real HTTP calls or hold a mutex during slow work.

### Step-by-step build guide

1. Define result and error types.
2. Build an indexed queue behind Arc and Mutex.
3. Start at most min(worker_limit, jobs) workers.
4. Pop under the lock, classify outside it, and send indexed results.
5. Join workers, detect missing results, and sort by index.
6. Add tests and run the quality gate.

### Acceptance criteria

Root fmt, Clippy, tests, doc tests, and snippet checks pass. The project’s three unit tests and one integration test pass. The binary prints checked=3 available=2. Rayon and loom extensions remain written, unverified in this environment.

### Stretch goals

1. Add cancellation with an AtomicBool and documented ordering.
2. Add a bounded producer channel.
3. Compare with Rayon after registry access returns.

## Recap

- move gives a spawned thread owned data with a valid lifetime.
- Send and Sync describe movement and shared access across thread boundaries.
- Channels transfer ownership; Arc and Mutex share and protect state.
- Keep lock guards short-lived and establish one lock order.
- Scoped threads borrow stack data because the scope joins before returning.
- Atomics need an invariant and an ordering choice.
- Poison recovery must inspect partial updates.
- Bounded queues and indexed results give resource control and deterministic output.

## Self-check quiz

1. Why does a spawned closure often need move?
2. What does Arc add to Rc here?
3. Why drop a mutex guard before slow work?
4. When is Relaxed ordering appropriate for a counter?
5. What does a scoped thread permit?

<details>
<summary>Answers</summary>

1. The thread may outlive the caller’s stack frame, so it must own captured values.
2. Arc uses atomic reference counting and can share an owner handle across threads.
3. Holding it blocks workers and can create deadlocks or starvation.
4. When the counter is independent and no other memory visibility relationship depends on the increment.
5. It can borrow stack data because the scope waits for children before returning.

</details>

## Further reading

- [The Rust Book: Fearless Concurrency](https://doc.rust-lang.org/book/ch16-00-concurrency.html)
- [The Rust Book: Shared-State Concurrency](https://doc.rust-lang.org/book/ch16-03-shared-state.html)
- [Rust By Example: Threads](https://doc.rust-lang.org/rust-by-example/std_misc/threads.html)
- [std::thread documentation](https://doc.rust-lang.org/std/thread/)
- [std::sync documentation](https://doc.rust-lang.org/std/sync/)
- [Rustonomicon: Send and Sync](https://doc.rust-lang.org/nomicon/send-and-sync.html)
- [Rayon documentation](https://docs.rs/rayon/)
- [Loom documentation](https://docs.rs/loom/)
- [Rust API Guidelines](https://rust-lang.github.io/api-guidelines/)
