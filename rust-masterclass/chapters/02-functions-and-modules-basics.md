# Chapter 02 — Functions and Modules Basics

## Title and Overview

Functions give behavior a name and a contract. Modules control which parts of a crate are public and where implementation details live. Closures let you pass small pieces of behavior without naming a separate function for every case. This chapter builds those tools before ownership and traits become the focus.

Closures here cover syntax and capture only. Fn, FnMut, and FnOnce are taught in Chapter 08.

## Learning Objectives

After this chapter you can...

- Define functions with typed parameters and return values.
- Explain the unit type and distinguish an implicit unit result from a returned value.
- Write basic closures and identify captured values.
- Pass a function item as a function pointer.
- Organize code in modules and control access with pub and pub(crate).
- Use ? to return an error early from a Result-returning function.

## Concept 1: Parameters, return values, and unit

Every parameter has a type. A return type follows an arrow. The final expression becomes the result when it has no semicolon. A function without an explicit result type returns unit, written (). Unit means the function completed without a meaningful result; it is still a value.

Mirrored source: [functions_and_unit.rs](../solutions/ch02/examples/functions_and_unit.rs).

```rust
fn subtotal_after_fee(subtotal_minor: u64, fee_minor: u64) -> Option<u64> {
    subtotal_minor.checked_add(fee_minor)
}
fn record_quote(amount_minor: u64) {
    println!("quote recorded: {amount_minor} minor units");
}
fn main() {
    let total = subtotal_after_fee(2_500, 75);
    println!("total={total:?}");
    let recorded: () = record_quote(2_575);
    println!("unit={recorded:?}");
}
```

Expected output:

```text
total=Some(2575)
quote recorded: 2575 minor units
unit=()
```

**Why Rust does it this way.** Explicit signatures make function boundaries easy to review. Rust has no implicit null return; unit records that no useful value was produced.

> **Common mistakes:** Adding a semicolon to the intended result; assuming a function without a result annotation returns nothing; forgetting parameter types.

> **Idiomatic way:** Let the signature communicate input and output. Use unit for an action and a result type when callers need a computed value or failure state.

### Mid-chapter Task 1 — Fee calculator

Write a function that adds a fixed processing fee with checked arithmetic, and another function that prints the final quote.

- **Requirements:** Typed parameters; calculation returns Option<u64>; printing returns unit.
- **Example input:** subtotal 2,500 minor units, fee 75.
- **Example output:** Some(2575), then quote recorded: 2575 minor units.
- **Hint:** checked_add returns an Option.
- **Difficulty:** Easy.
- **Reference:** [fee_calculator.rs](../solutions/ch02/tasks/fee_calculator.rs).

## Concept 2: Basic closures and function pointers

A closure is an anonymous function expression. Parameters appear between vertical bars, for example |amount| amount + 25. The compiler infers types from use in many contexts. A closure may use values from its surrounding scope: it may read captured data, mutate captured state when declared with mut, or take ownership when prefixed with move.

A function item is a named function. A function pointer such as fn(u64) -> u64 can refer to compatible functions and can be passed as an argument. A closure with no captured environment can coerce to a function pointer; one with an environment cannot. Chapter 08 explains the closure traits and capture rules in depth.

Mirrored source: [closures_and_functions.rs](../solutions/ch02/examples/closures_and_functions.rs).

```rust
fn add_service_fee(amount: u64) -> u64 {
    amount + 25
}
fn apply_quote(amount: u64, adjustment: fn(u64) -> u64) -> u64 {
    adjustment(amount)
}
fn main() {
    let tax_bps = 500_u64;
    let estimate_tax = |amount: u64| amount * tax_bps / 10_000;
    let mut reviewed = 0;
    let mut record_review = |amount: u64| {
        reviewed += 1;
        amount + 10
    };
    let with_fee = apply_quote(2_000, add_service_fee);
    let with_tax = with_fee + estimate_tax(with_fee);
    let final_quote = record_review(with_tax);
    println!("final={final_quote} reviews={reviewed}");
}
```

Expected output:

```text
final=2136 reviews=1
```

estimate_tax reads tax_bps from its environment. record_review mutates reviewed. These demonstrate capture, not closure trait classifications.

**Why Rust does it this way.** Closures place behavior near the values it uses. A named function is reusable without carrying an environment. The compiler represents either without requiring a heap allocation in ordinary cases.

> **Common mistakes:** Adding move automatically without understanding ownership; expecting a capturing closure to fit an ordinary fn pointer; assuming closure syntax tells the whole capture story.

> **Idiomatic way:** Use a named function for reusable behavior with a stable signature. Use a closure for local behavior that naturally refers to nearby values. Add move when ownership is needed, not as a blanket fix.

### Mid-chapter Task 2 — Discount policy

Apply a local discount closure and a named service-fee function passed through a function pointer.

- **Requirements:** The closure captures a discount rate; amounts use integer minor units.
- **Example input:** subtotal 2,000; discount 100 basis points; fee 25.
- **Example output:** discounted=1980 final=2005.
- **Hint:** Calculate discount as amount * bps / 10,000.
- **Difficulty:** Medium.
- **Reference:** [discount_policy.rs](../solutions/ch02/tasks/discount_policy.rs).

## Concept 3: Modules, visibility, and an early ? preview

A module groups related items. A child can access private items in its parent, but parent and sibling code cannot access a child’s private items unless the child exposes them. pub exposes an item outside its containing module subject to the path’s visibility. pub(crate) exposes an item anywhere in the current crate, but not to downstream crates.

The question-mark operator is shorthand for returning an error early. A function using it must return a compatible Result. The operator does not handle the error; it sends it to the caller. Chapter 07 covers error design.

Mirrored source: [modules_and_question_mark.rs](../solutions/ch02/examples/modules_and_question_mark.rs).

```rust
mod pricing {
    pub(crate) fn parse_minor_units(input: &str) -> Result<u64, std::num::ParseIntError> {
        input.parse()
    }
    pub fn quote(input: &str) -> Result<u64, std::num::ParseIntError> {
        let subtotal = parse_minor_units(input)?;
        Ok(subtotal + 25)
    }
}
fn main() {
    match pricing::quote("2000") {
        Ok(total) => println!("quote={total}"),
        Err(error) => println!("invalid quote: {error}"),
    }
    println!("bad_input={}", pricing::quote("two thousand").is_err());
}
```

Expected output:

```text
quote=2025
bad_input=true
```

This syntax preview uses ordinary addition to keep the example focused. The project uses checked arithmetic for all business calculations.

**Why Rust does it this way.** Visibility makes API boundaries deliberate. The question-mark operator keeps the success path readable while preserving an error for the caller.

> **Common mistakes:** Making every item public; assuming pub(crate) means public to dependent crates; using ? where the return type cannot carry the error; discarding a meaningful error.

> **Idiomatic way:** Keep helpers private or crate-visible until another crate needs them. Let errors cross the boundary where a useful decision can be made.

## Chapter Project — Pricing and tax calculator

### Overview and learning goals

Build a CLI that calculates a quote from integer minor-unit subtotal, percentage discount, tax basis points, and fixed fee. Keep calculations in a library module and argument handling in the binary.

### Functional requirements

1. Accept pricing followed by subtotal_minor, discount_bps, tax_bps, and fee_minor.
2. Reject malformed values and basis-point rates above 10,000.
3. Compute discount and tax with integer arithmetic and checked operations; round each rate calculation down to a minor unit.
4. Apply discount, tax on the discounted subtotal, then fixed fee.
5. Print subtotal, discount, tax, fee, and total in minor units.

### Non-functional requirements

- Standard library only; no floats or implicit overflow in business calculations.
- Pure calculation functions separate from CLI parsing.
- Clear errors for invalid input and overflow.
- Library and CLI tests.

### File structure

```text
pricing-cli/
├── Cargo.toml
├── README.md
├── src/
│   ├── lib.rs
│   ├── pricing.rs
│   └── main.rs
└── tests/
    ├── pricing.rs
    └── cli.rs
```

### File-by-file description

- Cargo.toml: edition 2024 package, no dependencies; must not claim an unverified course MSRV.
- README.md: usage, rate units, rounding, operation order; must not claim floating-point precision.
- src/lib.rs: exports the public pricing API; must not parse arguments or print.
- src/pricing.rs: QuoteInput, Quote, PricingError, and pub fn calculate(input: QuoteInput) -> Result<Quote, PricingError>; must not access environment variables or stdout.
- src/main.rs: CLI parsing and output; must not duplicate pricing calculations.
- tests/pricing.rs: totals, rate bounds, and overflow tests; must not spawn the binary.
- tests/cli.rs: process-level valid/invalid input tests; must not use network or mutate files.

### Step-by-step build guide

1. Define the input/output structs and error enum.
2. Implement checked basis-point calculation as a private helper.
3. Validate both rates are at most 10,000.
4. Apply discount, tax, and fixed fee in the required order with checked operations.
5. Export only the types and function the binary needs.
6. Parse exactly four values and report parse errors clearly.
7. Test acceptance cases, invalid values, and overflow.
8. Run formatting, Clippy, and tests.

### Acceptance criteria

Run cargo fmt --check, cargo clippy --all-targets -- -D warnings, and cargo test. With subtotal 10,000, discount 500 bps, tax 800 bps, and fee 25, expected output is:

```text
subtotal=10000 discount=500 tax=760 fee=25 total=10285
```

Invalid values, rates above the limit, and overflow return nonzero without panic.

### Stretch goals

- Add a capped tax rule and test the boundary.
- Accept itemized lines and check each line before aggregation.
- Add a closure-based promotion while preserving calculation order.

Reference solution: [solutions/ch02/project](../solutions/ch02/project/).

## Recap

- Function signatures make parameter and result contracts explicit.
- A function without a return annotation returns unit, ().
- A final expression without a semicolon is the block result.
- Closures are anonymous functions that may capture values.
- A named function can be passed through a compatible fn pointer.
- pub and pub(crate) mark different visibility boundaries.
- The question-mark operator returns errors early to the caller.
- Keep checked business calculations separate from CLI parsing.

## Self-check quiz

1. What does a function with no result annotation return?
2. How does a block return its last expression?
3. How can a closure use a local variable?
4. Can an environment-capturing closure be an ordinary fn pointer?
5. What must a function return to use ? with a parse error?

<details>
<summary>Answers</summary>

1. Unit, written ().
2. The final expression has no trailing semicolon.
3. It captures the value according to how the closure uses it; detailed traits follow in Chapter 08.
4. No. An fn pointer has no captured environment.
5. A compatible Result type that can represent the error.

</details>

## Further reading

- [The Rust Book: Functions](https://doc.rust-lang.org/book/ch03-03-how-functions-work.html)
- [The Rust Book: Modules](https://doc.rust-lang.org/book/ch07-00-managing-growing-projects-with-packages-crates-and-modules.html)
- [Rust by Example: Functions](https://doc.rust-lang.org/rust-by-example/fn.html)
- [Rust by Example: Closures](https://doc.rust-lang.org/rust-by-example/fn/closures.html)
- [Rust Reference: Visibility and Privacy](https://doc.rust-lang.org/reference/visibility-and-privacy.html)
- [std::result::Result](https://doc.rust-lang.org/std/result/enum.Result.html)
- [Rust API Guidelines](https://rust-lang.github.io/api-guidelines/)
- [Rust Design Patterns](https://rust-unofficial.github.io/patterns/)
