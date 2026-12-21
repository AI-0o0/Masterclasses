# Chapter 01 — Language Basics

## Title and Overview

This chapter introduces bindings, types, expressions, control flow, formatting, and executable tests. These details matter in payment software: the type of an amount, whether a branch produces a value, and how overflow behaves can affect correctness. Examples use std only and were checked on Rust 1.100.1. A dependency-compatible MSRV is not claimed.

## Learning Objectives

After this chapter you can...

- Declare immutable and mutable bindings and use shadowing deliberately.
- Choose scalar, tuple, and array types for simple data.
- Explain debug and release integer overflow and use checked arithmetic.
- Distinguish expressions and statements and describe const/static.
- Use if, loop, while, for, match, if let, and let else.
- Format with println!, Debug, and Display.
- Write a unit test and run documentation tests.

## Concept 1: Bindings and types

A let binding is immutable unless marked mut. Shadowing creates a new binding with the same name; it is not reassignment. Integers have signed and unsigned widths, floats use f32/f64, and bool and char are scalar types. Tuples group different types; arrays have fixed length and one element type. A const is a compile-time constant. A static has one program-wide identity and a static lifetime.

Mirrored source: [bindings_and_types.rs](../solutions/ch01/examples/bindings_and_types.rs).

`rust
const MAX_MINOR: u64 = 250_000;
static EDITION: &str = "2024";
fn main() {
    let currency = "USD";
    let mut amount: u64 = 1_250;
    amount += 250;
    let amount = amount * 2;
    let (code, total) = (currency, amount);
    let limits = [100_u64, 250, MAX_MINOR];
    let active = true;
    let marker = '£';
    println!("edition={EDITION} currency={code} total={total} max={:?}", limits[2]);
    println!("count={} active={active} marker={marker}", 3_u32);
}
`

Expected output:

`text
edition=2024 currency=USD total=3000 max=250000
count=3 active=true marker=£
`

**Why Rust does it this way.** Mutation is visible at the binding. Shadowing permits an intentional transformation while retaining immutability afterward. Array length is part of its type.

> **Common mistakes:** Adding mut by habit; confusing shadowing with mutation; using floats for money; assuming arrays may mix types.

> **Idiomatic way:** Start immutable. Use integer minor units for money and checked arithmetic where the invariant matters.

### Mid-chapter Task 1 — Transfer summary

Store payer, payee, and explicitly typed minor-unit amount. Print a summary and a debug tuple.

- **Requirements:** Immutable amount; no float.
- **Example input:** acct-A, acct-B, 1250.
- **Example output:** transfer acct-A -> acct-B: 1250 minor units; debug=("acct-A", "acct-B", 1250).
- **Hint:** A string literal is &str; {:?} formats Debug.
- **Difficulty:** Easy.
- **Reference:** [transfer_summary.rs](../solutions/ch01/tasks/transfer_summary.rs).

## Concept 2: Control flow and expressions

Rust if is an expression, so branches used as a value must agree on a type. loop repeats until break and can return a value; while repeats under a condition; for visits an iterator. match is exhaustive and supports guards. if let handles one pattern. let else requires a matching pattern or a diverging exit. A block evaluates to its last expression; a semicolon changes the result to unit, ().

Mirrored source: [control_flow.rs](../solutions/ch01/examples/control_flow.rs).

`rust
fn main() {
    let amount = 1_200;
    let status = if amount <= 5_000 { "within_limit" } else { "over_limit" };
    let mut attempts = 0;
    let reviewed = loop { attempts += 1; if attempts == 3 { break attempts; } };
    let mut countdown = 2;
    while countdown > 0 { countdown -= 1; }
    let mut fees = 0;
    for fee in [10, 15, 25] { fees += fee; }
    let label = match fees { total if total >= 50 => "large", 0 => "empty", _ => "small" };
    let Some(code) = Some(202) else { return; };
    println!("status={status} attempts={reviewed} remaining={countdown}");
    println!("fees={fees} label={label} code={code}");
}
`

Expected output:

`text
status=within_limit attempts=3 remaining=0
fees=50 label=large code=202
`

**Why Rust does it this way.** Expression-oriented branches compose without implicit null values. Exhaustive matching makes new enum cases visible when the code is compiled.

> **Common mistakes:** A semicolon after a block’s intended result; incompatible if branch types; a catch-all match arm that hides cases.

> **Idiomatic way:** Use match when alternatives matter, if let for one focused pattern, and for when an index is not the problem.

### Mid-chapter Task 2 — Review status

Classify a payment as empty, within_limit, or over_limit; count three review attempts and sum fees.

- **Requirements:** Use if, guarded match, loop, and for.
- **Example input:** amount 1200, limit 5000, fees [10, 15, 25].
- **Example output:** status=within_limit attempts=3 fee_total=50.
- **Hint:** break value returns a value from loop.
- **Difficulty:** Medium.
- **Reference:** [payment_review.rs](../solutions/ch01/tasks/payment_review.rs).

## Concept 3: Overflow, formatting, and first tests

Ordinary integer overflow panics in debug builds; default release builds wrap. Do not base correctness on that profile difference. Use checked_add, checked_sub, and checked_mul when overflow must be handled. Formatting macros check placeholders at compile time. {} uses Display; {:?} uses Debug. Debug is for developer inspection; Display is an intentional user-facing representation.

Mirrored source: [checked_arithmetic.rs](../solutions/ch01/examples/checked_arithmetic.rs).

`rust
fn checked_total(values: &[u8]) -> Option<u8> {
    values.iter().try_fold(0_u8, |sum, value| sum.checked_add(*value))
}
fn main() {
    println!("checked={:?}", checked_total(&[10, 20]));
    println!("overflow={:?}", checked_total(&[200, 100]));
}
`

Expected output:

`text
checked=Some(30)
overflow=None
`

An overflow example is mirrored as overflow_profile. Run it in debug and release; debug panics, while default release arithmetic wraps and prints 0 for 255 + 1. It is built but not run by the test suite.

`bash
cargo run -p ch01-examples --example overflow_profile -- 255 1
cargo run --release -p ch01-examples --example overflow_profile -- 255 1
`

Display/Debug source is mirrored in formatting.rs.

`rust
use std::fmt;
#[derive(Debug)]
struct ReceiptLine { quantity: u32, amount_minor: u64 }
impl fmt::Display for ReceiptLine {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "{} items: {} minor units", self.quantity, self.amount_minor)
    }
}
fn main() {
    let line = ReceiptLine { quantity: 3, amount_minor: 375 };
    println!("display={line}");
    println!("debug={line:?}");
    println!("fee={:.2}", 1.5);
}
`

Expected output:

`text
display=3 items: 375 minor units
debug=ReceiptLine { quantity: 3, amount_minor: 375 }
fee=1.50
`

A workspace integration test imports dollars_to_cents and checks 12 dollars becomes Some(1200). The library has a doc example. Run cargo test --doc -p ch01-examples. These tests are part of the workspace gate.

The complete test source is mirrored at [first_test.rs](../solutions/ch01/examples/tests/first_test.rs):

```rust
use ch01_examples::dollars_to_cents;

#[test]
fn converts_whole_dollars_to_cents() {
    assert_eq!(dollars_to_cents(12), Some(1_200));
}
```

Expected test result: `test converts_whole_dollars_to_cents ... ok` and `1 passed`.

**Why Rust does it this way.** Debug overflow checks expose mistakes during development. Checked operations make overflow a visible result. Tests also execute documentation examples.

> **Common mistakes:** Assuming debug and release arithmetic match; ordinary addition for a business invariant; treating Debug as a stable user format; forgetting doc tests.

> **Idiomatic way:** Use checked integer operations for bounded business values; derive Debug for diagnosis; implement Display for a useful public representation.

> **Warning:** A wrapped monetary total is still an integer. The type system cannot infer that it is financially incorrect.

### Mid-chapter Task 3 — Receipt total

Format a receipt using quantity and unit price in minor units. Test valid and overflow cases.

- **Requirements:** Debug and Display output; checked arithmetic; a test.
- **Example input:** quantity 3, unit amount 125.
- **Example output:** 3 items: 375 minor units; overflow returns None.
- **Hint:** Checked arithmetic returns Option.
- **Difficulty:** Medium.
- **Reference:** [receipt_total.rs](../solutions/ch01/tasks/receipt_total.rs).

## Chapter Project — Unit converter CLI

### Overview and learning goals

Build a CLI for temperature and distance conversions. It applies types, parsing, expressions, formatting, and tests. It uses floats for physical measurements, never for currency.

### Functional requirements

1. c-to-f plus a number converts with F = C × 9 / 5 + 32.
2. km-to-mi plus a number converts with mi = km × 0.621371.
3. Print two decimals and the destination unit.
4. Reject missing, invalid, non-finite, unsupported, or extra arguments with nonzero status.
5. --help prints usage.

### Non-functional requirements

- Standard library only; separate conversion logic and CLI parsing.
- Test conversions, invalid input, output, and exit status.
- Avoid panic for expected user errors; use no external services.

### File structure

`text
unit-converter/
├── Cargo.toml
├── README.md
├── src/
│   ├── lib.rs
│   └── main.rs
└── tests/
    ├── cli.rs
    └── conversions.rs
`

### File-by-file description

- Cargo.toml: edition 2024 package, no dependencies; must not assert a course-wide MSRV yet.
- README.md: usage, formulas, and limitations; must not call physical conversion financial arithmetic.
- src/lib.rs: ConversionError and public celsius_to_fahrenheit and kilometers_to_miles functions returning Result<f64, ConversionError>; must not parse args or print.
- src/main.rs: CLI entry with run(args: &[String]) -> Result<String, String>; must not duplicate formulas.
- tests/conversions.rs: conversion and invalid-number tests; must not inspect process output.
- tests/cli.rs: subprocess tests for usage, output, and status; must not use network or mutate files.

### Step-by-step build guide

1. Create the package and a ConversionError for non-finite values.
2. Implement both formulas as pure Result-returning functions.
3. Parse --help, c-to-f, or km-to-mi; require exactly one number.
4. Reject NaN and infinities with is_finite.
5. Format to two decimals and include the unit.
6. Test known values, invalid arguments, and status.
7. Run the acceptance commands and compare output.

### Acceptance criteria

Run cargo fmt --check, cargo clippy --all-targets -- -D warnings, and cargo test.

`bash
cargo run -p unit-converter -- c-to-f 20
cargo run -p unit-converter -- km-to-mi 5
`

Expected output:

`text
68.00 °F
3.11 mi
`

Invalid input exits nonzero without panicking.

### Stretch goals

- Add reverse conversions and boundary tests.
- Add --precision N limited to 0–6.
- Return a conversion record implementing both Debug and Display.

Reference: [solutions/ch01/project](../solutions/ch01/project/).

## Recap

- Bindings are immutable unless mut is used; shadowing creates another binding.
- Tuples and arrays encode different data shapes.
- Edition, const, static, and compiler floor are distinct ideas.
- Expressions yield values; semicolons commonly yield unit.
- Rust provides if, loop, while, for, match, if let, and let else.
- Debug overflow panics; release overflow wraps by default.
- Checked arithmetic makes overflow explicit.
- Debug is for inspection and Display is user-facing.
- Cargo runs unit, integration, and doc tests.

## Self-check quiz

1. What differs between mut and shadowing?
2. What type represents exactly three u64 values?
3. What does a block ending in subtotal + fee without semicolon evaluate to?
4. What is default overflow behavior in debug and release?
5. What does {:?} request and how do doctests run?

<details>
<summary>Answers</summary>

1. mut allows reassignment; shadowing creates another binding.
2. [u64; 3].
3. The sum; with a semicolon the block yields ().
4. Debug panics; release wraps by default.
5. Debug formatting; cargo test --doc (cargo test also includes doctests).

</details>

## Further reading

- [The Rust Book: Common Programming Concepts](https://doc.rust-lang.org/book/ch03-00-common-programming-concepts.html)
- [Rust by Example: Primitives](https://doc.rust-lang.org/rust-by-example/primitives.html)
- [Rust by Example: Flow of Control](https://doc.rust-lang.org/rust-by-example/flow_control.html)
- [The Rust Book: Testing](https://doc.rust-lang.org/book/ch11-00-testing.html)
- [Standard formatting](https://doc.rust-lang.org/std/fmt/index.html)
- [Rust Reference: Expressions](https://doc.rust-lang.org/reference/expressions.html)
- [Rust API Guidelines](https://rust-lang.github.io/api-guidelines/)
- [Rustonomicon](https://doc.rust-lang.org/nomicon/) for later unsafe material
