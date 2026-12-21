# Chapter 05 — Collections and Strings

## Title and Overview

Collections store values whose number is known only while a program runs. Rust’s standard library offers sequences, queues, maps, and sets with different ordering and access tradeoffs. Strings add UTF-8 details: byte indexes, characters, and user-perceived text are not interchangeable. Choosing the right structure makes reports predictable and avoids accidental data loss.

## Learning Objectives

After this chapter you can...

- Choose among Vec, VecDeque, HashMap, BTreeMap, and HashSet.
- Update map values with the entry API.
- Produce deterministic output from unordered data.
- Distinguish UTF-8 bytes, Unicode scalar values, and string slices.
- Use common String operations and reason about capacity and reallocation.
- Sort collection contents without relying on hash iteration order.

## Concept 1: Sequences with Vec and VecDeque

Vec<T> stores items in a growable contiguous sequence. Indexing with [] panics if the index is out of range; get or first returns Option<&T> when absence is ordinary. Appending may grow the allocation. VecDeque<T> is a double-ended queue suited to work arriving and leaving at both ends. Pick a structure based on operations rather than familiarity.

Runnable source mirror: [sequences.rs](../solutions/ch05/examples/sequences.rs).

```rust
use std::collections::VecDeque;

fn main() {
    let mut stock = vec![12_u32, 8, 0];
    stock.push(5);
    println!("stock={stock:?} first={:?}", stock.first());

    let mut pending = VecDeque::from(["order-17", "order-18"]);
    let current = pending.pop_front().unwrap_or("none");
    pending.push_back("order-19");
    println!("current={current} next={pending:?}");
}
```

Expected output:

```text
stock=[12, 8, 0, 5] first=Some(12)
current=order-17 next=["order-18", "order-19"]
```

pop_front is a queue operation and returns None when the deque is empty. The fallback keeps this demo total; production code should choose the correct behavior for missing work.

**Why Rust does it this way.** The standard library exposes collection behavior directly. A Vec keeps iteration and indexing cache-friendly; VecDeque avoids shifting every remaining item when removing from the front.

> **Common mistakes:** Indexing before checking an external index; removing the first vector element repeatedly for queue behavior; assuming pushing never reallocates.

> **Idiomatic way:** Use get or first when absence is expected. Use a deque for repeated front removal and back insertion; use a vector for append-and-iterate workloads.

### Mid-chapter Task 1 — Shipment queue

Append item quantities to a vector and process shipment IDs from a queue.

- **Requirements:** Use Vec<u16> for quantities and VecDeque<&str> for shipments; handle an empty queue without panic.
- **Example input:** quantities [3, 7, 2], append 5; shipment queue ship-4, ship-5.
- **Example output:** items=4 sum=17 next=ship-4.
- **Hint:** pop_front returns an Option.
- **Difficulty:** Easy.
- **Reference:** [sequence_report.rs](../solutions/ch05/tasks/sequence_report.rs).

## Concept 2: Maps, sets, entry updates, and order

A HashMap offers average constant-time lookup but does not promise iteration order. BTreeMap keeps keys in sorted order and is useful for reports whose output must be stable. HashSet tracks unique values without associated payloads. The entry API checks and updates one key in one lookup, which is a natural way to count. Sort borrowed map entries before printing if a hash map is the right storage choice.

Runnable source mirror: [maps_and_sets.rs](../solutions/ch05/examples/maps_and_sets.rs).

```rust
use std::collections::{BTreeMap, HashMap, HashSet};

fn main() {
    let mut counts = HashMap::new();
    for sku in ["SKU-17", "SKU-20", "SKU-17"] {
        *counts.entry(sku).or_insert(0_u32) += 1;
    }
    let mut rows: Vec<_> = counts.iter().collect();
    rows.sort_unstable_by_key(|(sku, _)| *sku);
    for (sku, count) in rows {
        println!("{sku}={count}");
    }

    let mut totals = BTreeMap::new();
    totals.insert("hardware", 2_500_u64);
    totals.insert("shipping", 400);
    let categories: HashSet<_> = ["hardware", "shipping"].into_iter().collect();
    println!(
        "ordered={totals:?} has_hardware={}",
        categories.contains("hardware")
    );
}
```

Expected output:

```text
SKU-17=2
SKU-20=1
ordered={"hardware": 2500, "shipping": 400} has_hardware=true
```

The sorted rows are deterministic even though the original HashMap is not. BTreeMap also gives sorted output directly. Never make tests depend on a hash map’s incidental order.

**Why Rust does it this way.** Hash-based and tree-based maps have different performance and ordering properties. The type communicates that tradeoff, while the entry API avoids a separate lookup followed by insertion.

> **Common mistakes:** Printing HashMap iteration as if it were stable; doing contains_key followed by a second map lookup; using a set when each key needs a value.

> **Idiomatic way:** Use entry for update-or-insert logic. Use BTreeMap for naturally sorted keys or sort entries at the presentation boundary.

### Mid-chapter Task 2 — Category counts

Count expense categories with HashMap::entry, then collect into a BTreeMap for stable output.

- **Requirements:** Do not hard-code counts; repeat a category and show it incrementing.
- **Example input:** food, travel, food.
- **Example output:** {"food": 2, "travel": 1}.
- **Hint:** or_insert(0) gives a mutable reference to the value.
- **Difficulty:** Medium.
- **Reference:** [map_entry.rs](../solutions/ch05/tasks/map_entry.rs).

## Concept 3: UTF-8, String, and capacity

A String owns valid UTF-8 bytes; str is a borrowed view. len() reports bytes, while chars().count() counts Unicode scalar values. Neither necessarily counts grapheme clusters or what a person sees as one character. A string slice uses byte offsets and both endpoints must be UTF-8 boundaries. String can grow; its capacity is allocated space, and exceeding it may reallocate. The exact capacity after a push is an implementation detail.

Runnable source mirror: [strings_utf8.rs](../solutions/ch05/examples/strings_utf8.rs).

```rust
fn main() {
    let label = String::from("café");
    println!(
        "bytes={} chars={} first={}",
        label.len(),
        label.chars().count(),
        label.chars().next().unwrap_or('?')
    );
    println!("prefix={}", &label[..3]);

    let mut memo = String::with_capacity(8);
    memo.push_str("paid");
    let starting_capacity = memo.capacity();
    memo.push('!');
    println!(
        "memo={} capacity_covers_text={}",
        memo,
        memo.capacity() >= memo.len()
    );
    println!("started_with_room={}", starting_capacity >= 8);
}
```

Expected output:

```text
bytes=5 chars=4 first=c
prefix=caf
memo=paid! capacity_covers_text=true
started_with_room=true
```

The é scalar uses two UTF-8 bytes, so byte offset 3 is a boundary and [..3] is valid. An offset in the middle of its encoding would panic. with_capacity(8) promises capacity for at least eight bytes; do not rely on a particular growth strategy.

**Why Rust does it this way.** UTF-8 preserves text interoperability while making byte length explicit. Rust avoids pretending that a byte index always denotes a character and keeps string slicing rules visible.

> **Common mistakes:** Treating String as an array of characters; assuming len() counts displayed characters; slicing at an arbitrary byte offset; retaining a pointer into a string across a mutation that may reallocate.

> **Idiomatic way:** Iterate with chars() when scalar values are intended, use as_bytes() for byte protocols, and use a string method or a character-boundary search instead of guessing an offset.

## Chapter Project — Transaction categorizer

### Overview and learning goals

Build a library that groups signed integer minor-unit transactions by category and prints a stable report. Refunds are negative values. Use BTreeMap to make category order predictable and checked arithmetic to detect totals that cannot fit in i64.

### Functional requirements

1. Store each transaction’s ID, category, and signed amount in minor units.
2. Sum transactions by category; allow negative refund entries.
3. Compute a checked grand total and report category or grand-total overflow.
4. Expose category totals in lexicographic order.
5. Print the provided three-transaction sample from a binary.

### Non-functional requirements

- Standard library only and no floating-point money.
- Aggregation is a pure library operation; only the binary prints.
- Tests cover refunds, deterministic order, and overflow.
- Do not rely on HashMap order or mutate input transactions.

### File structure

```text
transaction-categorizer/
├── Cargo.toml
├── README.md
├── src/
│   ├── lib.rs
│   ├── report.rs
│   └── main.rs
└── tests/
    └── report.rs
```

### File-by-file description

- Cargo.toml: edition 2024 package with no dependencies; must not claim an unverified course MSRV.
- README.md: documents the sample, signed minor-unit convention, and commands; must not imply refunds use floating point.
- src/lib.rs: declares the private report module and re-exports Report, ReportError, Transaction, and build_report; must not parse CLI input or print.
- src/report.rs: defines Transaction::new(String, String, i64) -> Self, Transaction::id(&self) -> &str, ReportError, Report::category_totals(&self) -> &BTreeMap<String, i64>, Report::grand_total(&self) -> i64, and build_report(&[Transaction]) -> Result<Report, ReportError>; must not depend on a runtime or perform output.
- src/main.rs: defines main() -> ExitCode, constructs the documented sample, calls build_report, and prints sorted rows; must not duplicate aggregation logic.
- tests/report.rs: defines transaction(&str, &str, i64) -> Transaction and tests refund aggregation, category order, category overflow, and grand-total overflow; must not compare randomized iteration order.

### Step-by-step build guide

1. Define Transaction with owned ID/category strings and a signed i64 amount.
2. Define ReportError with separate category and grand-total overflow variants.
3. Aggregate with BTreeMap::entry; use checked_add for both levels.
4. Expose the report through read-only accessors.
5. Keep sample construction and stdout in the binary.
6. Test that refunds subtract, categories appear sorted, and overflow returns an error.
7. Run the acceptance commands and compare the report exactly.

### Acceptance criteria

Run cargo fmt --check, cargo clippy --all-targets -- -D warnings, and cargo test from solutions/ch05/project. All tests pass. cargo run -p transaction-categorizer from the course root prints:

```text
categories=2
hardware=2000
shipping=400
total=2400
```

Overflow returns a ReportError and does not panic.

### Stretch goals

- Add a date field and group totals by month using a nested BTreeMap.
- Add a top-category report with a documented tie-break.
- Parse a CSV file at the binary boundary while preserving the pure aggregation API.

Reference solution: [solutions/ch05/project](../solutions/ch05/project/).

## Recap

- Vec is a growable sequence; VecDeque supports efficient operations at both ends.
- HashMap and HashSet do not promise iteration order.
- BTreeMap orders keys and can simplify deterministic reports.
- The entry API expresses update-or-insert logic in one place.
- String owns UTF-8; &str borrows a UTF-8 view.
- Byte length and character count differ, and arbitrary byte offsets may split UTF-8.
- String capacity can grow and reallocation can invalidate assumptions about addresses.

## Self-check quiz

1. Which collection fits a FIFO queue with frequent removal from the front?
2. Why is a HashMap-based snapshot test potentially flaky?
3. What does the entry API avoid in a counting loop?
4. Why can the UTF-8 word café have a byte length that differs from its character count?
5. What must be true for a string slice’s start and end offsets?

<details>
<summary>Answers</summary>

1. VecDeque<T>.
2. Hash-map iteration order is not stable or sorted.
3. A separate lookup followed by insertion/update.
4. len() counts UTF-8 bytes, and some scalar values use multiple bytes.
5. Both offsets must land on UTF-8 character boundaries.

</details>

## Further reading

- [The Rust Book: Common Collections](https://doc.rust-lang.org/book/ch08-00-common-collections.html)
- [Rust by Example: Vectors](https://doc.rust-lang.org/rust-by-example/std/vec.html) and [Hash maps](https://doc.rust-lang.org/rust-by-example/std/hash.html)
- [Rust standard library: Vec](https://doc.rust-lang.org/std/vec/struct.Vec.html), VecDeque, HashMap, BTreeMap, and String documentation
- [Rust API Guidelines](https://rust-lang.github.io/api-guidelines/)
- [Rust Design Patterns](https://rust-unofficial.github.io/patterns/)

