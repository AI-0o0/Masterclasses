# Chapter 03 — Ownership, Borrowing, and Lifetimes I

## Title and Overview

Ownership is Rust’s resource-management rule: it determines who may use a value, when it is destroyed, and why invalid references are rejected before execution. Borrowing grants temporary access without ownership. Lifetimes describe how long references remain valid. The drawings are conceptual; exact stack and heap layout is not guaranteed.

## Learning Objectives

After this chapter you can...

- Draw ownership relationships for stack and heap values.
- Explain move, Copy, and Clone.
- Use shared and mutable references within the borrow rules.
- Choose String versus &str and Vec<T> versus &[T] in APIs.
- Read borrow-checker messages and identify invalid access.
- Add lifetime annotations to functions and structs where needed.
- Explain elision and the meaning of 'static.

## Concept 1: Stack, heap, and moves

An integer can be stored directly in a stack slot. A String contains bookkeeping (pointer, length, capacity); its UTF-8 buffer is elsewhere. Assigning a String to another binding moves ownership. The old binding becomes unusable, and the new owner drops the allocation when it leaves scope.

```text
Stack                         Heap
┌──────────────┐              ┌───────────────────┐
│ count: 7     │              │                   │
├──────────────┤              │                   │
│ name: ptr ─────────────────▶│ "acct-42"         │
│       len: 7 │              └───────────────────┘
│       cap: 7 │
└──────────────┘
```

After the String moves, the destination owns the allocation and the original binding is unusable.

```text
Stack                         Heap
┌──────────────┐              ┌───────────────────┐
│ moved: ptr ────────────────▶│ "acct-42"         │
│       len: 7 │              └───────────────────┘
├──────────────┤
│ name: moved  │ (invalid binding)
└──────────────┘
```

Runnable source mirror: [ownership_moves.rs](../solutions/ch03/examples/ownership_moves.rs).

```rust
fn main() {
    let account_id = String::from("acct-42");
    let moved_id = account_id;
    println!("moved owner: {moved_id}");
    let retry_count = 2_u32;
    let copied_count = retry_count;
    println!("copy values: {retry_count} and {copied_count}");
    let audit_label = moved_id.clone();
    println!("two owned values: {moved_id} / {audit_label}");
}
```

Expected output:

```text
moved owner: acct-42
copy values: 2 and 2
two owned values: acct-42 / acct-42
```

Copy types like integers and bool copy on assignment. String is not Copy because implicit duplication of heap ownership could double-free. Clone explicitly requests a duplicate and may allocate. Borrowing is usually better than cloning just to read.

**Why Rust does it this way.** Ownership enables deterministic cleanup without a tracing garbage collector. Moves transfer responsibility instead of creating hidden aliases.

> **Common mistakes:** Reading a moved String; cloning reflexively to silence the compiler; assuming assignment always moves; assuming clone is cheap.

> **Idiomatic way:** Move when the next scope should own the value, Copy small value types, borrow for temporary access, and clone only when another owned value is needed.

> **Rust Proverb/Rule of Thumb:** If a borrow expresses the need, do not clone to manufacture another owner.

### Mid-chapter Task 1 — Ownership ledger

Trace ownership in a program with an account ID String, a u32 retry count, and a function receiving a moved String.

- **Requirements:** Mark values Copy, moved, borrowed, or cloned; make the program compile.
- **Example input:** String account ID and u32 attempt count.
- **Example output:** Function owns the moved ID; both retry-count bindings remain usable.
- **Hint:** Check whether each type implements Copy.
- **Difficulty:** Easy.
- **Reference:** [ownership_trace.rs](../solutions/ch03/tasks/ownership_trace.rs).

## Concept 2: Borrowing, slices, and API choices

A reference borrows without taking ownership. Shared references (&T) allow reading. Mutable references (&mut T) allow mutation. There can be many shared references or one exclusive mutable reference at a time. This prevents a reader from overlapping a mutation.

```text
owner: String ─────┐
                   ├── &str reader A
                   └── &str reader B

owner: String ─────── &mut String (one exclusive borrower)
```

String owns UTF-8 bytes; &str is a borrowed view. Vec<T> owns a growable collection; &[T] borrows elements. A read-only function usually accepts a slice so callers can pass an owned collection or an existing slice.

Runnable source mirror: [borrowing_and_slices.rs](../solutions/ch03/examples/borrowing_and_slices.rs).

```rust
fn first_word(text: &str) -> &str {
    text.split_whitespace().next().unwrap_or("")
}
fn total_minor_units(amounts: &[u64]) -> Option<u64> {
    amounts
        .iter()
        .try_fold(0_u64, |total, amount| total.checked_add(*amount))
}
fn append_marker(text: &mut String) {
    text.push('!');
}
fn main() {
    let mut memo = String::from("invoice paid");
    let word = first_word(&memo);
    println!("first={word}");
    append_marker(&mut memo);
    println!("memo={memo}");
    let amounts = vec![100_u64, 250, 300];
    println!("sum={:?}", total_minor_units(&amounts));
}
```

Expected output:

```text
first=invoice
memo=invoice paid!
sum=Some(650)
```

The first_word borrow is last used before the mutable borrow begins. Rust reasons from reference use, not only indentation.

**Why Rust does it this way.** Borrowing grants temporary access without unclear ownership. Slice parameters make functions reusable while ownership stays with the caller.

> **Common mistakes:** Holding a reference while mutating its owner; returning a reference to a local String; taking &Vec<T> where &[T] is enough; treating String as a character array.

> **Idiomatic way:** Accept &str and &[T] for read-only APIs, and &mut when mutation is part of the contract. Return owned data if it must outlive the input.

### Mid-chapter Task 2 — Borrowed transaction summary

Write a checked-sum function over a slice and a function returning the first word without allocating a String.

- **Requirements:** Take &[u64] and &str; caller retains ownership.
- **Example input:** [120, 80, 50] and “monthly invoice paid”.
- **Example output:** total=Some(250), first=monthly.
- **Hint:** split_whitespace yields slices into the source.
- **Difficulty:** Medium.
- **Reference:** [borrowed_summary.rs](../solutions/ch03/tasks/borrowed_summary.rs).

## Concept 3: Reading borrow errors

A borrow-checker message points to invalid use and labels the earlier operation that caused it. Read the error code and follow the notes. A clone suggestion is one possible repair, not automatically the best one.

This is captured output from rustc 1.100.1 compiling intentionally invalid source. The source is not part of a build target.

```text
error[E0382]: borrow of moved value: `account`
 --> /tmp/rust-move-error.rs:4:16
  |
2 |     let account = String::from("acct-42");
  |         ------- move occurs because `account` has type `String`, which does not implement the `Copy` trait
3 |     let second = account;
  |                  ------- value moved here
4 |     println!("{account}");
  |                ^^^^^^^ value borrowed here after move
  |
help: consider cloning the value if the performance cost is acceptable
  |
3 |     let second = account.clone();
  |                         ++++++++

error: aborting due to 1 previous error
```

“Value moved here” identifies the assignment that transferred ownership. The later print uses the old binding. Repairs express different intent: print second, borrow before moving, or clone only if two owners are required. For a borrow conflict, shorten the shared borrow or place mutation after the read.

Here is a runnable repair: transfer ownership once, then pass a shared borrow to a function that only needs to read.

Runnable source mirror: [borrow_error_repair.rs](../solutions/ch03/examples/borrow_error_repair.rs).

```rust
fn print_account_id(account_id: &str) {
    println!("account={account_id}");
}
fn main() {
    let account_id = String::from("acct-42");
    let owner = account_id;
    print_account_id(&owner);
    println!("owner={owner}");
}
```

Expected output:

```text
account=acct-42
owner=acct-42
```

**Why Rust does it this way.** Static checks prevent invalid access and data races without runtime borrow bookkeeping. Diagnostics connect the invalid use to the conflicting operation.

> **Common mistakes:** Reading only the final highlighted line; blindly applying clone; missing which borrow is still live.

> **Idiomatic way:** Identify owner, borrow, and conflict, then make the smallest change that expresses intended ownership.

## Concept 4: Named lifetimes and borrowed structs

A lifetime annotation names a relationship between references; it does not extend a value’s life. With multiple input references, a named lifetime can show which input the result may borrow from. A struct holding references names the lifetime shared by its fields. The owners must outlive the struct.

Runnable source mirror: [lifetimes.rs](../solutions/ch03/examples/lifetimes.rs).

```rust
fn longer<'a>(left: &'a str, right: &'a str) -> &'a str {
    if left.len() >= right.len() {
        left
    } else {
        right
    }
}
#[derive(Debug)]
struct MemoView<'a> {
    account: &'a str,
    memo: &'a str,
}
fn main() {
    let account = String::from("acct-42");
    let text = String::from("monthly invoice");
    let view = MemoView {
        account: &account,
        memo: &text,
    };
    println!(
        "account={} longer={}",
        view.account,
        longer(view.memo, "paid")
    );
}
```

Expected output:

```text
account=acct-42 longer=monthly invoice
```

longer states that both inputs and the result share a caller-chosen lifetime. MemoView states that its references cannot outlive their strings. Use distinct lifetime parameters only for independent relationships.

**Why Rust does it this way.** Lifetimes let the compiler check validity without runtime reference counting. An annotation describes a relationship, not a timer or ownership transfer.

> **Common mistakes:** Returning a reference to a local; assuming annotations keep data alive; using one lifetime name when relationships are independent.

> **Idiomatic way:** Name relationships the compiler cannot infer. Return owned data if it must outlive input.

### Mid-chapter Task 3 — Borrowed excerpt

Create a struct holding borrowed customer ID and note text. Add a function selecting the longer of two strings and tie its return to the input lifetime.

- **Requirements:** Do not allocate or clone; backing Strings outlive the struct.
- **Example input:** customer cust-9, note refund requested.
- **Example output:** `customer=cust-9 note=refund requested selected=refund requested`.
- **Hint:** Use one struct lifetime when both borrows share an owner scope.
- **Difficulty:** Hard.
- **Reference:** [borrowed_excerpt.rs](../solutions/ch03/tasks/borrowed_excerpt.rs).

## Concept 5: Elision and 'static

Rust's lifetime elision rules infer common relationships. A function with exactly one input reference can return a reference tied to that input without spelling a lifetime. The 'static lifetime means a reference can remain valid for the whole program; string literals have type &'static str. It is not a magic way to extend a local variable.

Runnable source mirror: [elision_and_static.rs](../solutions/ch03/examples/elision_and_static.rs).

```rust
fn first_word(text: &str) -> &str {
    text.split_whitespace().next().unwrap_or("")
}
fn main() {
    let receipt = String::from("invoice settled");
    println!("first={}", first_word(&receipt));
    let label: &'static str = "approved";
    println!("label={label}");
}
```

Expected output:

```text
first=invoice
label=approved
```

**Why Rust does it this way.** Elision keeps everyday APIs readable; explicit names remain available when the relationship is ambiguous. A static literal needs no heap owner whose scope must be tracked.

> **Common mistakes:** Spelling out lifetimes that elision already infers; adding 'static to silence a local-lifetime error.

> **Idiomatic way:** Prefer elision where unambiguous. Name the relationship when the compiler cannot infer it.

## Chapter Project — Word-frequency counter

### Overview and learning goals

Build a word-frequency analyzer that borrows tokens from input, counts them, and prints deterministic output. Tokens are whitespace-separated and case-sensitive; punctuation remains attached.

### Functional requirements

1. Accept command-line text or use a documented sample when no words are supplied.
2. Count exact tokens without allocating a String for every token.
3. Return a map whose keys borrow from input.
4. Print results in lexicographic order, not HashMap iteration order.
5. Print total token count and each frequency.
6. Report empty input as zero tokens.

### Non-functional requirements

- Standard library only; no global mutable state or panic on ordinary input.
- Separate counting from CLI parsing and presentation.
- Explain why results cannot outlive input text.
- Test repeated, distinct, and empty input.

### File structure

```text
word-frequency/
├── Cargo.toml
├── README.md
├── src/
│   ├── lib.rs
│   ├── frequency.rs
│   └── main.rs
└── tests/
    └── frequency.rs
```

### File-by-file description

- Cargo.toml: edition 2024 package, no dependencies; must not claim unverified MSRV.
- README.md: usage, tokenization, output, and borrowing explanation; must not claim punctuation is stripped.
- src/lib.rs: declares `pub mod frequency;` and re-exports `pub use frequency::{count_words, total_words};`; must not read arguments or print.
- src/frequency.rs: pub fn count_words<'text>(text: &'text str) -> HashMap<&'text str, usize> and pub fn total_words(counts: &HashMap<&str, usize>) -> usize; must not own token keys or access global state.
- src/main.rs: contains `fn main() -> ExitCode`, selects input, calls the library, sorts entries, and prints; must not implement counting separately.
- tests/frequency.rs: contains `fn counts_repeated_and_distinct_tokens()` and `fn empty_input_has_no_tokens()`; must not rely on randomized map order.

### Step-by-step build guide

1. Create a library and binary package.
2. Implement count_words using split_whitespace and HashMap entry updates.
3. Keep keys as slices from the original text.
4. Sum frequencies for total count.
5. Keep the joined argument String alive while the borrowed map is used.
6. Sort entries by token before printing.
7. Add tests and run all acceptance commands.

### Acceptance criteria

Run cargo fmt --check, cargo clippy --all-targets -- -D warnings, and cargo test. For “red blue red”, expected output is:

```text
total=3
blue=1
red=2
```

Empty input prints total=0 and no token rows. There are no per-token String clones.

### Stretch goals

- Add ASCII lowercase mode and document allocation tradeoffs.
- Add top-N with frequency descending and token ascending tie-break.
- Read a file while keeping IO at the CLI boundary.

Reference solution: [solutions/ch03/project](../solutions/ch03/project/).

## Recap

- A move transfers ownership; Copy assignment leaves both bindings usable.
- Clone explicitly duplicates a value and may allocate.
- Many shared references or one exclusive mutable reference may be active.
- String owns UTF-8; &str borrows a view.
- Vec owns a growable collection; a slice borrows elements.
- Borrow errors connect invalid uses to conflicting operations.
- Lifetimes describe reference relationships, not runtime extensions.
- Elision handles common cases; borrowed structs name lifetimes.
- 'static means valid for the whole program.

## Self-check quiz

1. After moving a String, which binding owns the allocation?
2. Why is u32 usually copied while String moves?
3. Which may coexist: many shared references or one mutable reference?
4. What does a lifetime annotation tell the compiler?
5. Why must a borrowed word map be used before its input String is dropped?

<details>
<summary>Answers</summary>

1. The destination binding; the source is unusable.
2. u32 implements Copy; implicit String duplication could double-free.
3. Many shared references or one exclusive mutable reference.
4. Validity relationships; it does not extend a value’s life.
5. Its keys point into the input and cannot outlive that owner.

</details>

## Further reading

- [The Rust Book: Ownership](https://doc.rust-lang.org/book/ch04-00-understanding-ownership.html)
- [References and Borrowing](https://doc.rust-lang.org/book/ch04-02-references-and-borrowing.html)
- [Lifetimes](https://doc.rust-lang.org/book/ch10-03-lifetime-syntax.html)
- [Rust by Example: Moves](https://doc.rust-lang.org/rust-by-example/scope/move.html)
- [Rust by Example: Lifetimes](https://doc.rust-lang.org/rust-by-example/scope/lifetime.html)
- [String](https://doc.rust-lang.org/std/string/struct.String.html), [str](https://doc.rust-lang.org/std/primitive.str.html), [slice](https://doc.rust-lang.org/std/primitive.slice.html)
- [Rustonomicon: Lifetimes](https://doc.rust-lang.org/nomicon/lifetimes.html)
- [Rust API Guidelines](https://rust-lang.github.io/api-guidelines/)
