# Chapter 08 — Iterators and Closures in Depth

## Title and Overview

Iterators describe how to visit values; adapters describe how to transform, select, combine, and aggregate them. Their lazy design lets a pipeline express a data flow without allocating at every step. Closures supply the small pieces of behavior adapters need, and their capture rules determine whether they implement `Fn`, `FnMut`, or `FnOnce`. These tools appear throughout Rust libraries, so learning their mechanics makes idiomatic code easier to read and write.

## Learning Objectives

After this chapter you can...

- Explain the roles of `Iterator::next`, `IntoIterator`, adapters, and consumers.
- Compose `map`, `filter`, `fold`, `zip`, and `flat_map` pipelines.
- Use `windows` and `chunks` for overlapping and non-overlapping slices.
- Explain laziness and collect results into multiple standard-library types.
- Implement a small custom iterator and a custom `IntoIterator`.
- Predict closure capture and distinguish `Fn`, `FnMut`, and `FnOnce`.
- Choose between a loop and an iterator pipeline based on clarity and state.

## Concept 1: Iterator adapters, consumers, and collection

An iterator implements `next(&mut self) -> Option<Item>`. Adapters such as `map`, `filter`, `zip`, and `flat_map` take an iterator and return another iterator. They usually do no work until a consumer asks for values. Consumers such as `collect`, `fold`, and `for` drive the iteration. `collect` can build different types when the destination type implements `FromIterator`; the target type determines what happens to the items.

Runnable source mirror: [pipeline.rs](../solutions/ch08/examples/pipeline.rs).

```rust
use std::collections::{BTreeMap, BTreeSet};

fn main() {
    let charges = [1_200_u64, 400, 700];
    let fees = [50_u64, 10, 25];
    let billable: Vec<_> = charges
        .into_iter()
        .zip(fees)
        .filter(|(charge, _)| *charge >= 500)
        .map(|(charge, fee)| charge + fee)
        .collect();
    let (total, item_count) = billable
        .iter()
        .copied()
        .fold((0_u64, 0_usize), |(sum, count), amount| {
            (sum + amount, count + 1)
        });
    let categories: BTreeSet<_> = ["fees", "payments", "fees"].into_iter().collect();
    let counts: BTreeMap<_, _> = [("ERROR", 1_u32), ("INFO", 2)].into_iter().collect();
    let parsed: Result<Vec<_>, _> = ["12", "30"].into_iter().map(str::parse::<u16>).collect();

    println!("billable={billable:?} total={total} count={item_count}");
    println!("categories={categories:?} counts={counts:?} parsed={parsed:?}");
}
```

Expected output:

```text
billable=[1250, 725] total=1975 count=2
categories={"fees", "payments"} counts={"ERROR": 1, "INFO": 2} parsed=Ok([12, 30])
```

The iterator starting from `charges` is zipped with fee values. `filter` sees a reference to each pair, and `map` turns each selected pair into a final amount. The `fold` consumer carries an accumulator. The last collection shows that collecting parsed values into `Result<Vec<_>, _>` stops at the first parse error; here both inputs are valid. A `HashMap` can also be a `collect` target, but its iteration order is unspecified.

**Why Rust does it this way.** Lazy adapters can be fused into a tight loop by the compiler and avoid intermediate collections. Collection happens only when requested, so a programmer can choose whether to retain the transformed values or reduce them directly.

> **Common mistakes:** Calling `collect` after every adapter; assuming a pipeline runs when it is constructed; forgetting that `filter` predicates receive references; printing a `HashMap` as if its order were stable.

> **Idiomatic way:** Keep a pipeline until a named intermediate value improves readability or you need to reuse it. Use `fold` for a true running reduction and `sum` when simple addition expresses the intent better.

### Mid-chapter Task 1 — Transform settlement rows

Select settled rows, extract their amounts, and calculate the total.

- **Requirements:** Use `filter` and `map` to build the settled values, then use a consumer to calculate the sum.
- **Example input:** settled 1200, pending 500, settled 700.
- **Example output:** `settled=[1200, 700] total=1900`.
- **Hint:** An iterator over slice rows yields references, so dereference the amount when producing an owned `u64`.
- **Difficulty:** Easy.
- **Reference:** [transform_rows.rs](../solutions/ch08/tasks/transform_rows.rs).

## Concept 2: Windows, chunks, and deferred work

Slice methods `windows(size)` produce overlapping borrowed windows; `chunks(size)` produce non-overlapping borrowed groups, with a possibly shorter final group. Both require a nonzero size. An adapter pipeline remains lazy until a consumer runs it. This is useful when a report needs only an aggregate, and it also means a closure’s captured borrows can remain active until the iterator is consumed or dropped.

Runnable source mirror: [windows_chunks.rs](../solutions/ch08/examples/windows_chunks.rs).

```rust
fn main() {
    let balances = [100_u32, 120, 90, 110, 130];
    let changes: Vec<_> = balances
        .windows(2)
        .map(|pair| pair[1] as i32 - pair[0] as i32)
        .collect();
    let page_totals: Vec<_> = balances
        .chunks(2)
        .map(|page| page.iter().sum::<u32>())
        .collect();
    println!("changes={changes:?} page_totals={page_totals:?}");
}
```

Expected output:

```text
changes=[20, -30, 20, 20] page_totals=[220, 200, 130]
```

The windows overlap: each balance after the first appears as the end of one pair and the start of the next. The chunks group index 0–1, 2–3, then the final single value. Each window and chunk borrows the original slice rather than copying it.

**Why Rust does it this way.** These slice methods encode common boundaries without manual index arithmetic. Their yielded values are references, keeping the original allocation in place and making the borrow visible in the item type.

> **Common mistakes:** Passing zero as the window or chunk size; assuming the final chunk always has the requested length; keeping a view after mutating the source vector.

> **Idiomatic way:** Use windows for neighboring comparisons and chunks for batches. Choose a chunk size from a validated nonzero setting before calling the API.

### Mid-chapter Task 2 — Implement a countdown iterator

Write a small iterator that yields a countdown and terminates cleanly at zero.

- **Requirements:** Define `CountDown`, implement `Iterator` with `Item = u8`, and collect the values into a vector.
- **Example input:** start at 3.
- **Example output:** `countdown=[3, 2, 1]`.
- **Hint:** Return `None` before decrementing zero, so subtraction never underflows.
- **Difficulty:** Medium.
- **Reference:** [custom_iterator.rs](../solutions/ch08/tasks/custom_iterator.rs).

## Concept 3: Implementing Iterator and IntoIterator

Implement `Iterator` when your type represents a sequence that can produce one item at a time. The associated type `Item` names each output, and `next` returns either one item or `None` once finished. Implement `IntoIterator` when consuming a type should yield an iterator; this enables `for value in collection` syntax. Standard collections already do this, and every iterator itself already has an `IntoIterator` implementation.

Runnable source mirror: [custom_iteration.rs](../solutions/ch08/examples/custom_iteration.rs).

```rust
struct Sequence {
    next: u8,
    end: u8,
}

impl Iterator for Sequence {
    type Item = u8;

    fn next(&mut self) -> Option<Self::Item> {
        if self.next >= self.end {
            return None;
        }
        let current = self.next;
        self.next += 1;
        Some(current)
    }
}

struct SettlementBatch {
    ids: Vec<&'static str>,
}

impl IntoIterator for SettlementBatch {
    type Item = &'static str;
    type IntoIter = std::vec::IntoIter<Self::Item>;

    fn into_iter(self) -> Self::IntoIter {
        self.ids.into_iter()
    }
}

fn main() {
    let sequence: Vec<_> = (Sequence { next: 2, end: 5 }).collect();
    let batch: Vec<_> = SettlementBatch {
        ids: vec!["settle-7", "settle-8"],
    }
    .into_iter()
    .collect();
    println!("sequence={sequence:?} batch={batch:?}");
}
```

Expected output:

```text
sequence=[2, 3, 4] batch=["settle-7", "settle-8"]
```

`Sequence` is its own iterator, so adapters such as `collect` work directly. `SettlementBatch` is not itself an iterator: its consuming `IntoIterator` implementation transfers its vector’s iterator to the caller. The end value is exclusive.

**Why Rust does it this way.** The two traits separate the sequence source from the stateful process that advances it. This lets a type offer borrowed iteration, owned iteration, or both, while the `for` syntax uses the standard `IntoIterator` contract.

> **Common mistakes:** Returning `Some` forever after exhaustion; decrementing an unsigned counter before checking its boundary; implementing `IntoIterator` when the standard blanket implementation for your existing iterator already does the job.

> **Idiomatic way:** Make `next` return `None` permanently after exhaustion. Prefer the standard collection iterators unless a custom type has a real domain-specific iteration order.

### Mid-chapter Task 3 — Capture a report prefix

Move an owned prefix into a closure that formats transaction IDs.

- **Requirements:** The closure must own the prefix so it remains valid independently of the original binding’s scope.
- **Example input:** prefix `payment` and ID `txn-9`.
- **Example output:** `payment:txn-9`.
- **Hint:** Use a `move` closure and give it an argument type it can borrow.
- **Difficulty:** Medium.
- **Reference:** [capture_state.rs](../solutions/ch08/tasks/capture_state.rs).

## Concept 4: Closure captures and the Fn family

A closure captures values from its environment according to how its body uses them. A closure that only reads a capture by shared reference can implement `Fn`. If it mutates captured state, it implements `FnMut` and needs a mutable binding to call. If calling it consumes a captured value, it implements `FnOnce`. The traits form a capability hierarchy: `Fn` closures can be called through `FnMut` and `FnOnce` bounds too, while an `FnOnce` closure may not be callable more than once. The `move` keyword moves captures into the closure; it does not decide the trait by itself.

Runnable source mirror: [closure_traits.rs](../solutions/ch08/examples/closure_traits.rs).

```rust
fn apply_twice<F>(operation: F, value: u64) -> u64
where
    F: Fn(u64) -> u64,
{
    operation(operation(value))
}

fn main() {
    let rate_percent = 5_u64;
    let add_fee = |amount| amount + amount * rate_percent / 100;
    println!("two fees applied={}", apply_twice(add_fee, 1_000));

    let total = {
        let mut total = 0_u64;
        {
            let mut record = |amount| total += amount;
            record(300);
            record(450);
        }
        total
    };
    println!("recorded={total}");

    let batch_name = String::from("settlement-42");
    let consume_name = move || batch_name;
    println!("consumed={}", consume_name());
}
```

Expected output:

```text
two fees applied=1102
recorded=750
consumed=settlement-42
```

`add_fee` reads the copied integer capture and can be called more than once, so it satisfies `Fn`. `record` mutates `total` and satisfies `FnMut`; the nested scope ends that mutable borrow before `total` is read. `consume_name` moves a `String` out when called, so it is `FnOnce`.

**Why Rust does it this way.** The closure traits describe what calling a closure is allowed to do. A function that accepts `Fn` can safely call its argument repeatedly; a function accepting `FnMut` can update closure state; a function accepting `FnOnce` may consume it. The compiler infers captures and the narrowest compatible trait.

> **Common mistakes:** Adding `move` to fix a lifetime without checking what is being moved; assuming `move` means `FnOnce`; using `FnMut` when a pure `Fn` function is sufficient; fighting a borrow by cloning state that can instead be scoped.

> **Idiomatic way:** Ask which captures the body reads, mutates, or consumes. Use `move` when ownership transfer is the intended lifetime boundary, and keep the trait bound as permissive as the caller contract allows.

## Chapter Project — Iterator-based log analyzer

### Overview and learning goals

Build a library and CLI that analyze `LEVEL message` log rows. The library parses rows and uses an iterator pipeline to skip blanks, count levels in stable order, and collect error messages. The CLI reads a fixture and prints a deterministic summary.

### Functional requirements

1. Parse `INFO`, `WARN`, and `ERROR` rows with nonempty messages.
2. Return a typed error for missing messages and unknown levels.
3. Ignore blank lines in the analyzer.
4. Count each severity in deterministic order with a `BTreeMap`.
5. Collect error messages into an ordered alert list.
6. Read the sample fixture and print level counts and joined alerts.

### Non-functional requirements

- Standard library only and edition 2024.
- Keep parsing and aggregation in a library with no printing.
- Do not rely on `HashMap` iteration order.
- Use iterators for the production aggregation path and return errors rather than panic on malformed rows.
- Test ordering, blank lines, malformed rows, and unknown levels.

### File structure

```text
log-analyzer/
├── Cargo.toml
├── README.md
├── fixtures/
│   └── app.log
├── src/
│   ├── lib.rs
│   └── main.rs
└── tests/
    └── analyzer.rs
```

### File-by-file description

- `Cargo.toml`: declares the `log-analyzer` edition-2024 package and no dependencies; must not claim an unverified course MSRV.
- `README.md`: documents the accepted line format, commands, and output; must not promise an order different from the explicitly sorted severity order.
- `fixtures/app.log`: contains four valid example rows; must not contain a header row.
- `src/lib.rs`: defines `Severity::as_str(self) -> &'static str`, `LogEntry::{severity(&self) -> Severity, message(&self) -> &str}`, `LogParseError`, `LogSummary::{counts(&self) -> &BTreeMap<Severity, usize>, alerts(&self) -> &[String]}`, `parse_line(&str) -> Result<LogEntry, LogParseError>`, and `analyze_logs<'a>(impl IntoIterator<Item = &'a str>) -> Result<LogSummary, LogParseError>`; must not print or read files.
- `src/main.rs`: defines `run() -> Result<(), Box<dyn Error>>` and `main() -> ExitCode`, reads the fixture and formats the summary; must not duplicate parsing/counting logic.
- `tests/analyzer.rs`: checks deterministic counts, alert order, blanks, unknown levels, and missing messages; must not compare randomized order.

### Step-by-step build guide

1. Define an ordered `Severity` enum and a parser for the level token.
2. Define `LogEntry` and a typed `LogParseError`.
3. Parse one line with `split_once` and reject missing or blank messages.
4. Define `LogSummary` with a `BTreeMap` count and ordered alert vector.
5. Use `filter` to skip blank rows, `map` to parse, and `try_fold` to stop on the first parse error while building the report.
6. Read fixture text and pass `str::lines` into the library from the binary.
7. Format levels in the required deterministic order and test the boundary cases.

### Acceptance criteria

From `solutions/ch08/project`, run `cargo fmt --check`, `cargo clippy --all-targets -- -D warnings`, and `cargo test`. All three integration tests pass. Run `cargo run` and confirm:

```text
ERROR=1
INFO=2
WARN=1
alerts=payment rejected
```

### Stretch goals

- Add a time token and return a structured timestamp parse error.
- Stream a large file with `BufRead::lines` instead of loading it all into memory.
- Add a `--min-level` filter while preserving deterministic output.

Reference solution: [solutions/ch08/project](../solutions/ch08/project/).

## Recap

- `Iterator::next` yields one optional item at a time; adapters usually remain lazy.
- Consumers such as `collect` and `fold` drive an iterator.
- `zip` pairs sequences, and `flat_map` maps each item to an iterable and flattens it.
- `windows` overlap; `chunks` do not, and both borrow the source slice.
- `collect` can target vectors, sets, maps, and `Result` collections.
- A custom iterator names its output with `Item` and must terminate with `None`.
- `IntoIterator` lets a type define what a `for` loop consumes.
- `Fn` reads, `FnMut` mutates, and `FnOnce` may consume its captured environment.

## Self-check quiz

1. Which operations make a lazy iterator pipeline execute?
2. What is the key difference between `windows(2)` and `chunks(2)`?
3. Why does `filter` receive a reference to an iterator item?
4. What trait is required when a closure mutates captured state?
5. Does adding `move` automatically make a closure `FnOnce`?

<details>
<summary>Answers</summary>

1. A consumer such as `collect`, `fold`, `for`, or another operation that requests items.
2. Windows overlap; chunks form non-overlapping groups.
3. The predicate borrows each item so that rejecting it does not consume it before the adapter decides whether to yield it.
4. `FnMut`.
5. No. `move` controls capture ownership; the body’s use of captures determines the call trait.

</details>

## Further reading

- [The Rust Book: Iterators](https://doc.rust-lang.org/book/ch13-02-iterators.html)
- [Rust by Example: Iterators](https://doc.rust-lang.org/rust-by-example/trait/iter.html)
- [Rust standard library: `Iterator`](https://doc.rust-lang.org/std/iter/trait.Iterator.html), [`IntoIterator`](https://doc.rust-lang.org/std/iter/trait.IntoIterator.html), and [closures](https://doc.rust-lang.org/reference/types/closure.html)
- [Rust API Guidelines](https://rust-lang.github.io/api-guidelines/) and [Rust Design Patterns](https://rust-unofficial.github.io/patterns/)
- [The Rustonomicon](https://doc.rust-lang.org/nomicon/) for advanced iterator and closure implementation details
