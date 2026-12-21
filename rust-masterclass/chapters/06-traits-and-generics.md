# Chapter 06 — Traits and Generics

## Title and Overview

Traits describe behavior that multiple types can provide. Generics let a function or type use that behavior without committing to one concrete type. Together they are Rust’s main tools for reusable libraries, while trait objects let a program choose among different implementations at runtime. Understanding bounds, dispatch, and coherence helps you build flexible APIs without making every function generic by default.

## Learning Objectives

After this chapter you can...

- Define traits with required methods and useful default methods.
- Use generic parameters, trait bounds, and argument-position `impl Trait`.
- Explain static and dynamic dispatch and choose between them.
- Use associated types, operator traits, and standard conversion traits.
- Apply `Default` and derive macros to suitable types.
- Explain the orphan rule, blanket implementations, and object-safety limits.
- Avoid unnecessary abstraction when a concrete type makes an API clearer.

## Concept 1: Traits describe shared behavior

A trait names a set of operations a type promises to support. An implementation supplies the required methods. A trait can also provide default methods built from required ones, so implementors share behavior without copy-pasting it. A trait is a contract about capabilities; it is not a base class that stores fields.

Runnable source mirror: [quote_trait.rs](../solutions/ch06/examples/quote_trait.rs).

```rust
trait Quote {
    fn amount_minor(&self) -> i64;
    fn channel(&self) -> &str;

    fn summary(&self) -> String {
        format!("{}: {} minor units", self.channel(), self.amount_minor())
    }
}

struct TransferQuote {
    amount_minor: i64,
}

impl Quote for TransferQuote {
    fn amount_minor(&self) -> i64 {
        self.amount_minor
    }

    fn channel(&self) -> &str {
        "bank transfer"
    }
}

fn main() {
    let quote = TransferQuote {
        amount_minor: 1_250,
    };
    println!("{}", quote.summary());
}
```

Expected output:

```text
bank transfer: 1250 minor units
```

`Quote` requires two methods and provides `summary`. `TransferQuote` implements only the required methods and receives the default. A type may implement many unrelated traits, and the same trait may be implemented by many local types.

**Why Rust does it this way.** Traits define behavior separately from data layout. Unlike class inheritance, a type can implement several traits without inheriting state or a single parent hierarchy. This supports composition and makes generic requirements explicit.

> **Common mistakes:** Treating a trait like a class with stored fields; putting every convenience method on every concrete type; making a trait public before its behavior and compatibility promise are clear.

> **Idiomatic way:** Keep required methods small, build shared behavior from them with defaults, and implement a trait only when its contract is actually true for the type.

### Mid-chapter Task 1 — Receipt line formatter

Write a function that formats a description and an integer minor-unit amount without requiring either argument to be a `String`.

- **Requirements:** Accept any `Display` values, print one line, and call it with a string slice and an integer.
- **Example input:** description `invoice-204`, amount `1275`.
- **Example output:** `invoice-204: 1275 minor units`.
- **Hint:** `impl Display` works in an argument position.
- **Difficulty:** Easy.
- **Reference:** [formatter.rs](../solutions/ch06/tasks/formatter.rs).

## Concept 2: Generic functions and trait bounds

A generic function is compiled for the types used at its call sites. Its bounds list the operations the body is allowed to use. For example, `T: Copy + PartialOrd` permits copying and comparing values. Argument-position `impl Trait` is concise syntax for an unnamed generic parameter. Return-position `impl Trait` hides one concrete return type while exposing only its trait behavior; all return paths must still resolve to that one concrete type.

Runnable source mirror: [bounds.rs](../solutions/ch06/examples/bounds.rs).

```rust
use std::fmt::Display;

fn print_label(label: impl Display) {
    println!("label={label}");
}

fn largest<T: Copy + PartialOrd>(values: &[T]) -> Option<T> {
    let mut largest = *values.first()?;
    for value in &values[1..] {
        if *value > largest {
            largest = *value;
        }
    }
    Some(largest)
}

fn main() {
    print_label("invoice-204");
    println!("largest={:?}", largest(&[18_u32, 7, 29, 11]));
    println!("empty={:?}", largest::<u32>(&[]));
}
```

Expected output:

```text
label=invoice-204
largest=Some(29)
empty=None
```

The generic `largest` works for any copyable, comparable type. The empty slice returns `None` rather than requiring a made-up sentinel. `impl Display` in `print_label` is generic too; it just leaves the type parameter unnamed.

**Why Rust does it this way.** Bounds let the compiler check exactly which operations an implementation requires and usually generate specialized machine code without a runtime type lookup. This catches unsupported operations at the function boundary instead of at runtime.

> **Common mistakes:** Adding `Clone`, `Debug`, or `Send` bounds “just in case”; writing a generic function that only ever needs one concrete type; assuming `impl Trait` means dynamic dispatch.

> **Idiomatic way:** State the smallest useful bounds. Use named generic parameters when the same type relationship appears more than once, and use `impl Trait` when it keeps a simple signature readable.

### Mid-chapter Task 2 — Validate a positive amount

Define a positive minor-unit newtype that can be constructed fallibly from a signed integer.

- **Requirements:** Implement `TryFrom<i64>`, accept positive values only, and print both a successful and rejected conversion.
- **Example input:** `725` and `-1`.
- **Example output:** `valid=Ok(PositiveMinorUnits(725))` followed by `invalid=Err(InvalidAmount)`.
- **Hint:** Convert to `u64` with `u64::try_from`, then reject zero.
- **Difficulty:** Medium.
- **Reference:** [try_from_amount.rs](../solutions/ch06/tasks/try_from_amount.rs).

## Concept 3: Static dispatch, trait objects, and object safety

With a generic type or `impl Trait`, the compiler knows the concrete type and can use static dispatch. This often enables inlining, but each type may produce a separate compiled version. A trait object such as `dyn Processor` stores a value behind a pointer plus a vtable; calls choose the implementation at runtime. Trait objects are useful when a collection contains different implementations or a plugin is selected at runtime.

Runnable source mirror: [dispatch.rs](../solutions/ch06/examples/dispatch.rs).

```rust
trait Processor {
    fn name(&self) -> &str;
    fn fee_minor(&self, amount_minor: u64) -> u64;
}

struct CardProcessor;
struct WalletProcessor;

impl Processor for CardProcessor {
    fn name(&self) -> &str {
        "card"
    }

    fn fee_minor(&self, amount_minor: u64) -> u64 {
        amount_minor / 50
    }
}

impl Processor for WalletProcessor {
    fn name(&self) -> &str {
        "wallet"
    }

    fn fee_minor(&self, amount_minor: u64) -> u64 {
        amount_minor / 100
    }
}

fn static_quote(processor: &impl Processor, amount_minor: u64) -> u64 {
    processor.fee_minor(amount_minor)
}

fn dynamic_quotes(processors: &[Box<dyn Processor>], amount_minor: u64) {
    for processor in processors {
        println!(
            "{} fee={}",
            processor.name(),
            processor.fee_minor(amount_minor)
        );
    }
}

fn main() {
    let card = CardProcessor;
    println!("static card fee={}", static_quote(&card, 5_000));

    let processors: Vec<Box<dyn Processor>> =
        vec![Box::new(CardProcessor), Box::new(WalletProcessor)];
    dynamic_quotes(&processors, 5_000);
}
```

Expected output:

```text
static card fee=100
card fee=100
wallet fee=50
```

`dyn Processor` is object-safe here: each method can be called through a trait object without knowing the concrete type. Methods with their own generic parameters and methods returning bare `Self` generally cannot be dispatched this way. A method that does not need dynamic dispatch can be marked `where Self: Sized`, which excludes it from trait-object calls. Associated types can be used with a trait object when fixed in the object type, such as `dyn Iterator<Item = String>`.

Use generics when the caller’s concrete type matters, static dispatch is useful, or the function should preserve a type relationship. Use `dyn Trait` when a runtime-selected heterogeneous set matters. Do not add generics solely to look abstract: a concrete function is simpler when it serves one stable type and no substitution is useful.

**Why Rust does it this way.** Static dispatch trades code size for direct calls and specialization. Dynamic dispatch adds an indirection and a vtable, while allowing one container or API boundary to hold different concrete types. Rust makes that tradeoff visible in the type.

> **Common mistakes:** Using `Vec<T>` when several unrelated concrete implementors must coexist; reaching for `Box<dyn Trait>` when a generic parameter is simpler; assuming every trait is automatically usable as `dyn Trait`.

> **Idiomatic way:** Choose static dispatch for ordinary reusable functions. Choose a trait object at an intentional runtime-polymorphism boundary, and keep its trait object-safe.

### Mid-chapter Task 3 — Choose a formatter dispatch model

Implement two formatting policies and store both in one collection.

- **Requirements:** Define an object-safe formatter trait, implement plain and bracketed formats, then print both results for amount `240`.
- **Example input:** amount `240`.
- **Example output:** `240 minor units` and `[240]`, one per line.
- **Hint:** A `Vec<Box<dyn Formatter>>` can hold two concrete types implementing the same object-safe trait.
- **Difficulty:** Medium.
- **Reference:** [dispatch_choice.rs](../solutions/ch06/tasks/dispatch_choice.rs).

## Concept 4: Associated types, operators, conversions, and coherence

An associated type names one type chosen by a trait implementation. `Iterator::Item` is a familiar example: each iterator implementation chooses what it yields. Operator traits such as `Add` let a local type define the meaning and output of `+`. `From` describes infallible conversion; implementing it also gives the corresponding `Into` behavior. `TryFrom` describes conversion that can fail. Derive macros generate common implementations such as `Debug`, `Clone`, `Copy`, `PartialEq`, `Eq`, and sometimes `Default`.

Runnable source mirror: [conversions.rs](../solutions/ch06/examples/conversions.rs).

```rust
use std::ops::Add;

#[derive(Debug, Default, Clone, Copy, PartialEq, Eq)]
struct MinorUnits(i64);

impl Add for MinorUnits {
    type Output = Self;

    fn add(self, rhs: Self) -> Self::Output {
        Self(self.0 + rhs.0)
    }
}

impl From<u16> for MinorUnits {
    fn from(value: u16) -> Self {
        Self(i64::from(value))
    }
}

#[derive(Debug, PartialEq, Eq)]
struct PositiveAmount(u64);

#[derive(Debug, PartialEq, Eq)]
struct NonPositiveAmount;

impl TryFrom<i64> for PositiveAmount {
    type Error = NonPositiveAmount;

    fn try_from(value: i64) -> Result<Self, Self::Error> {
        u64::try_from(value)
            .ok()
            .filter(|amount| *amount > 0)
            .map(Self)
            .ok_or(NonPositiveAmount)
    }
}

fn first_item<T: IntoIterator>(items: T) -> Option<T::Item> {
    items.into_iter().next()
}

fn main() {
    let total = MinorUnits::from(400_u16) + MinorUnits::from(75_u16);
    println!("total={total:?}");
    println!("default={:?}", MinorUnits::default());
    println!("validated={:?}", PositiveAmount::try_from(900_i64));
    println!("first={:?}", first_item(["charge-1", "charge-2"]));
}
```

Expected output:

```text
total=MinorUnits(475)
default=MinorUnits(0)
validated=Ok(PositiveAmount(900))
first=Some("charge-1")
```

`T::Item` is an associated type on `IntoIterator`. `MinorUnits` is local, so it can implement the external `Add` and `From` traits. The orphan rule prevents implementing a foreign trait for a foreign type, such as inventing a new `Display` implementation for `String`; use a local newtype when you need local behavior. A blanket implementation, such as `impl<T: Display> Label for T`, can cover many types, but may prevent overlapping implementations later.

Operator syntax should have unsurprising semantics. This small example uses ordinary integer addition only for known small values. Financial APIs should generally expose checked arithmetic returning `Result`, rather than making overflow behavior implicit behind `+`. Use `From` only for conversions that cannot fail or lose meaning.

**Why Rust does it this way.** Associated types keep a trait implementation’s related types together. The orphan rule makes trait resolution coherent across crates, and blanket implementations let libraries provide broad behavior without conflicting implementations. Derives remove repetitive, mechanically correct code while still making the generated behavior explicit.

> **Common mistakes:** Using `From` for a fallible conversion; adding generic bounds that a function never uses; assuming an external crate’s trait can be implemented for an external crate’s type; overloading operators with surprising or unchecked business behavior.

> **Idiomatic way:** Prefer `From` for total conversions and `TryFrom` for validation. Put domain semantics in a newtype. Use derive macros for standard structural behavior and implement traits manually when their default meaning is wrong.

## Chapter Project — Payment strategy library

### Overview and learning goals

Build a library that quotes fees through interchangeable payment strategies. The public API accepts positive integer minor units, supports both generic/static and trait-object/dynamic calls, and reports total overflow. This project turns trait design, newtypes, conversions, and dispatch into a small API that can be extended without inheriting a class hierarchy.

### Functional requirements

1. Define a `PositiveMinorUnits` newtype that rejects zero and negative signed inputs.
2. Define an object-safe `PaymentStrategy` trait with a name, fee calculation, and a default quote method.
3. Implement a card strategy charging 2% and a wallet strategy charging 1%, with integer division rounding down.
4. Provide `quote_static(&impl PaymentStrategy, PositiveMinorUnits)` and `quote_dynamic(&[Box<dyn PaymentStrategy>], PositiveMinorUnits)` APIs.
5. Return a typed error if principal plus fee overflows `u64`.
6. Print card and wallet quotes for a 5,000-minor-unit payment.

### Non-functional requirements

- Use only the standard library and edition 2024.
- Keep fee rules in strategy implementations and quote assembly in a default trait method.
- Avoid floating point, unchecked total addition, and production `unwrap()`.
- Keep output in the binary and expose read-only quote accessors.
- Test conversion boundaries, both dispatch forms, fee values, and overflow.

### File structure

```text
payment-strategies/
├── Cargo.toml
├── README.md
├── src/
│   ├── lib.rs
│   └── main.rs
└── tests/
    └── strategies.rs
```

### File-by-file description

- `Cargo.toml`: declares the `payment-strategies` edition-2024 package and no dependencies; must not add an unverified course MSRV claim.
- `README.md`: states the fee convention, commands, and sample output; must not describe integer minor units as decimal floating-point money.
- `src/lib.rs`: defines `PositiveMinorUnits::{new(u64) -> Result<Self, InvalidAmount>, get(self) -> u64}`, `TryFrom<i64>`, `QuoteError`, read-only `PaymentQuote::{method(&self) -> &'static str, amount_minor(&self) -> u64, fee_minor(&self) -> u64, total_minor(&self) -> u64}`, `PaymentStrategy::{name(&self) -> &'static str, fee_minor(&self, PositiveMinorUnits) -> u64, quote(&self, PositiveMinorUnits) -> Result<PaymentQuote, QuoteError>}`, `Card`, `Wallet`, `quote_static(&impl PaymentStrategy, PositiveMinorUnits) -> Result<PaymentQuote, QuoteError>`, and `quote_dynamic(&[Box<dyn PaymentStrategy>], PositiveMinorUnits) -> Result<Vec<PaymentQuote>, QuoteError>`; must not print or perform I/O.
- `src/main.rs`: defines `main() -> ExitCode`, builds two boxed strategies, and prints their quotes; must not duplicate fee or total calculations.
- `tests/strategies.rs`: tests static/dynamic dispatch, fee totals, invalid amounts, and checked overflow; must not depend on internal private fields.

### Step-by-step build guide

1. Add the positive amount newtype and fallible conversion from signed input.
2. Define the error enum before writing arithmetic so failure paths are explicit.
3. Add the quote result type with private fields and accessors.
4. Define `PaymentStrategy` with required `name` and `fee_minor` methods. Add a default `quote` method that uses `checked_add`.
5. Implement the trait for card and wallet strategies.
6. Write a generic quote function, then a heterogeneous trait-object function.
7. Keep argument construction and printing in the binary.
8. Test invalid values, fee rounding, dynamic implementations, and overflow.

### Acceptance criteria

From `solutions/ch06/project`, run `cargo fmt --check`, `cargo clippy --all-targets -- -D warnings`, and `cargo test`. All three integration tests pass. Run `cargo run` and confirm: `card amount=5000 fee=100 total=5100` and `wallet amount=5000 fee=50 total=5050`.

### Stretch goals

- Add a fixed minimum fee while keeping the strategy trait object-safe.
- Add a third strategy that uses a capped fee and test the cap boundary.
- Introduce a currency-tagged amount and reject cross-currency quote comparisons.

Reference solution: [solutions/ch06/project](../solutions/ch06/project/).

## Recap

- Traits define behavior; default methods share behavior derived from required methods.
- Generic bounds state which operations a body needs.
- Argument-position `impl Trait` is anonymous generic syntax, not dynamic dispatch.
- Generics use static dispatch; `dyn Trait` enables runtime-selected heterogeneous values.
- Associated types connect a trait to a type selected by its implementation.
- `From` is infallible; `TryFrom` is fallible; the orphan rule preserves coherence.
- Use derives for ordinary structural behavior and newtypes for domain-specific behavior.
- Avoid generic abstractions that do not provide useful substitution or type relationships.

## Self-check quiz

1. What is the difference between a required trait method and a default method?
2. Does argument-position `impl Trait` imply a vtable call?
3. Why can a `Vec<Box<dyn Processor>>` contain both card and wallet processors?
4. When should an API prefer `TryFrom` over `From`?
5. What does the orphan rule prevent, and how can a local newtype help?

<details>
<summary>Answers</summary>

1. An implementation must supply a required method; a default method already has a body and may be overridden.
2. No. It is generic syntax and normally uses static dispatch.
3. Each box can point to a different concrete type that implements the same object-safe trait.
4. When conversion can fail or needs validation.
5. It prevents conflicting implementations of foreign traits for foreign types; a local wrapper makes the target type local.

</details>

## Further reading

- [The Rust Book: Traits](https://doc.rust-lang.org/book/ch10-02-traits.html) and [Generics](https://doc.rust-lang.org/book/ch10-01-syntax.html)
- [Rust by Example: Traits](https://doc.rust-lang.org/rust-by-example/trait.html)
- [Rust standard library: `std::convert`](https://doc.rust-lang.org/std/convert/index.html), [`std::ops`](https://doc.rust-lang.org/std/ops/index.html), and [`Iterator`](https://doc.rust-lang.org/std/iter/trait.Iterator.html)
- [Rust API Guidelines](https://rust-lang.github.io/api-guidelines/) and [Rust Design Patterns](https://rust-unofficial.github.io/patterns/)
- [The Rustonomicon](https://doc.rust-lang.org/nomicon/) for advanced trait and representation topics
