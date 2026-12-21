# Chapter 07 — Error Handling

## Title and Overview

Rust makes recoverable failure part of a function’s type. `Result<T, E>` communicates success or failure, and `Option<T>` communicates presence or absence. This chapter builds that model from standard-library combinators and `?`, then shows how to design an error type with useful context and a source chain. The standard-library material and project are verified here. The `thiserror` and `anyhow` examples are written but **unverified in this environment** because crates.io is unreachable.

## Learning Objectives

After this chapter you can...

- Use `map`, `and_then`, `map_err`, `ok_or`, and `?` to compose fallible work.
- Define a custom error enum and implement `Display` and `std::error::Error`.
- Preserve lower-level causes with `Error::source` and `From`.
- Choose `Result` for recoverable failures and reserve panics for violated program invariants.
- Keep library errors structured while adding user-facing context at an application boundary.
- Explain where `thiserror` and `anyhow` fit, while recognizing their examples are unverified here.

## Concept 1: `Option`, `Result`, combinators, and `?`

`Option<T>` has `Some(value)` or `None`; `Result<T, E>` has `Ok(value)` or `Err(error)`. Combinators transform a success value or continue a fallible pipeline without nested `match` statements. `map` changes a success value, `and_then` starts another fallible operation, `map_err` changes the error, and `ok_or` turns absence into an error. Inside a function returning a compatible `Result`, `?` returns an error early and unwraps the success value for the next step.

Runnable source mirror: [result_combinators.rs](../solutions/ch07/examples/result_combinators.rs).

```rust
fn positive_amount(input: &str) -> Result<u64, String> {
    input
        .trim()
        .parse::<u64>()
        .map_err(|_| format!("not an unsigned amount: {input}"))
        .and_then(|amount| {
            if amount == 0 {
                Err("amount must be greater than zero".to_owned())
            } else {
                Ok(amount)
            }
        })
}

fn memo_or_default(memo: Option<&str>) -> Result<&str, &'static str> {
    memo.filter(|value| !value.trim().is_empty())
        .ok_or("a memo is required")
}

fn main() {
    println!("amount={:?}", positive_amount("1250"));
    println!("invalid={:?}", positive_amount("twelve"));
    println!("memo={:?}", memo_or_default(Some("  invoice-204  ")));
}
```

Expected output:

```text
amount=Ok(1250)
invalid=Err("not an unsigned amount: twelve")
memo=Ok("  invoice-204  ")
```

The `memo_or_default` name is intentionally misleading: `ok_or` turns missing or blank input into an error rather than inventing a default. A production API should use a name that describes its behavior. The function returns the original slice; trimming was only used to decide whether it was blank.

**Why Rust does it this way.** Failure is visible in a return type, so callers must handle it or propagate it. This avoids exception paths that are invisible in a function signature while still making the success path concise.

> **Common mistakes:** Using `map` with a closure that itself returns `Result`, accidentally producing `Result<Result<...>>`; swallowing an error with a default when failure should be reported; replacing all error details with a vague string too early.

> **Idiomatic way:** Use `map` for a plain transformation and `and_then` for a fallible next step. Use `?` inside a function whose error type can represent the returned failure.

### Mid-chapter Task 1 — Classify amount input

Return one error for malformed text and a different error for a negative amount.

- **Requirements:** Parse an `i64`, reject negatives, and keep a zero amount valid for this exercise.
- **Example input:** `825`, `eight`, and `-5`.
- **Example output:** `Ok(825)`, `Err("not an integer")`, and `Err("amount cannot be negative")`.
- **Hint:** Use `map_err` for parse failure and an early `return Err(...)` for a valid integer that violates the business rule.
- **Difficulty:** Easy.
- **Reference:** [classify_parse.rs](../solutions/ch07/tasks/classify_parse.rs).

## Concept 2: Custom errors and the standard error chain

A library can define an enum for the failures callers may want to distinguish. Implement `Display` for a useful summary and `std::error::Error` for interoperability. If one variant wraps a lower-level error, return it from `source()`. Implementing `From<LowerLevelError>` lets `?` convert that cause into your enum. Keep structured fields such as a row number; callers may need them for retries, messages, or tests.

Runnable source mirror: [manual_error.rs](../solutions/ch07/examples/manual_error.rs).

```rust
use std::error::Error;
use std::fmt;
use std::num::ParseIntError;

#[derive(Debug)]
enum PaymentParseError {
    MissingSeparator,
    EmptyDescription,
    InvalidAmount(ParseIntError),
}

impl fmt::Display for PaymentParseError {
    fn fmt(&self, formatter: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Self::MissingSeparator => write!(formatter, "expected description,amount"),
            Self::EmptyDescription => write!(formatter, "description cannot be empty"),
            Self::InvalidAmount(_) => write!(formatter, "amount is not a valid integer"),
        }
    }
}

impl Error for PaymentParseError {
    fn source(&self) -> Option<&(dyn Error + 'static)> {
        match self {
            Self::InvalidAmount(source) => Some(source),
            Self::MissingSeparator | Self::EmptyDescription => None,
        }
    }
}

impl From<ParseIntError> for PaymentParseError {
    fn from(source: ParseIntError) -> Self {
        Self::InvalidAmount(source)
    }
}

#[derive(Debug, PartialEq, Eq)]
struct Payment {
    description: String,
    amount_minor: i64,
}

fn parse_payment(line: &str) -> Result<Payment, PaymentParseError> {
    let Some((description, amount)) = line.split_once(',') else {
        return Err(PaymentParseError::MissingSeparator);
    };
    let description = description.trim();
    if description.is_empty() {
        return Err(PaymentParseError::EmptyDescription);
    }
    let amount_minor = amount.trim().parse::<i64>()?;
    Ok(Payment {
        description: description.to_owned(),
        amount_minor,
    })
}

fn main() {
    match parse_payment("invoice-204,1250") {
        Ok(payment) => println!("parsed={payment:?}"),
        Err(error) => println!("error={error}"),
    }
}
```

Expected output:

```text
parsed=Payment { description: "invoice-204", amount_minor: 1250 }
```

`?` converts `ParseIntError` using the `From` implementation, then returns early. The enum keeps malformed shape, empty description, and invalid integer distinguishable. Its `source()` exposes the parsing cause without forcing callers to parse a display string.

**Why Rust does it this way.** A custom error type lets a library preserve stable, machine-readable cases while participating in the standard error ecosystem. The source chain keeps low-level diagnostics available without making them the library’s top-level vocabulary.

> **Common mistakes:** Returning only `String` errors from a reusable library; hiding a cause in the display message; using one catch-all variant that prevents callers from making useful decisions.

> **Idiomatic way:** Model expected failure cases as variants, retain sources for wrapped errors, and make `Display` concise enough for a user-facing summary.

### Mid-chapter Task 2 — Add row context

Wrap an integer parse failure with the row number where it occurred and preserve the original error as its source.

- **Requirements:** Implement `Display` and `Error`, store the line number and `ParseIntError`, and print both the context and cause.
- **Example input:** line 3 contains `many`.
- **Example output:** `context=line 3 has an invalid amount; cause=invalid digit found in string`.
- **Hint:** `Error::source` returns `Option<&(dyn Error + 'static)>`.
- **Difficulty:** Medium.
- **Reference:** [context.rs](../solutions/ch07/tasks/context.rs).

## Concept 3: Panics, `unwrap`, and where to handle errors

Use `Result` when invalid input, missing data, I/O failure, or a remote service failure is an expected possibility. `panic!` signals a violated invariant or a condition the current code cannot safely continue through; it is not a normal validation response. `unwrap()` panics on `Err` and `Option::None`. `expect("reason")` also panics but can make an invariant assumption clearer. Neither belongs on ordinary production input paths. A binary should usually handle the final error boundary, print a useful message, and choose an exit status. A library should return structured errors so the application can choose the presentation.

Runnable source mirror: [panic_policy.rs](../solutions/ch07/examples/panic_policy.rs).

```rust
fn transaction_at<'a>(rows: &[&'a str], index: usize) -> Result<&'a str, &'static str> {
    rows.get(index)
        .copied()
        .ok_or("transaction index is out of range")
}

fn main() {
    let rows = ["txn-1,1250", "txn-2,400"];
    println!("first={}", transaction_at(&rows, 0).unwrap_or("missing"));
    println!("third={:?}", transaction_at(&rows, 2));
}
```

Expected output:

```text
first=txn-1,1250
third=Err("transaction index is out of range")
```

This demonstration handles absence without panicking. `unwrap_or` is appropriate because it deliberately returns a harmless display fallback; it should not be used to conceal a failed payment or silently turn invalid data into a valid transaction.

**Why Rust does it this way.** Panics unwind or abort; they do not carry a normal recoverable result to the caller. Keeping expected failures as values makes recovery, logging, and testing explicit.

> **Common mistakes:** Calling `unwrap()` on user input or database results; catching a panic as a routine control-flow mechanism; logging an error and then returning success; adding `expect` without stating a real invariant.

> **Idiomatic way:** Propagate with `?` through library and service layers. Handle the error once at a boundary that can make a meaningful choice. Reserve `expect` for a documented invariant whose violation indicates a programming defect.

### Mid-chapter Task 3 — Remove an input-path unwrap

Replace a lookup that could panic with a fallible function and clear caller behavior.

- **Requirements:** Return an error for an absent row and print an explanatory message.
- **Example input:** one row, request index 1.
- **Example output:** `selection failed: no transaction at that index`.
- **Hint:** `slice::get` returns `Option`; convert it with `ok_or`.
- **Difficulty:** Easy.
- **Reference:** [remove_unwrap.rs](../solutions/ch07/tasks/remove_unwrap.rs).

## Concept 4: `thiserror` for library enums and `anyhow` for application context

For a library, a hand-written `Display`/`Error` implementation is often enough. The `thiserror` derive crate can generate the repetitive implementations while keeping a typed enum and explicit source fields. In an application binary, `anyhow` provides an error container and context helpers that are convenient when the top-level job is to report a failure rather than expose a stable error enum as public API. Neither crate replaces validation or careful error boundaries.

> **Written, unverified in this environment:** the following `thiserror` and `anyhow` examples could not be compiled because crates.io is unreachable. Their dependency versions and APIs have not been checked against the selected lockfile. They are intentionally stored as ` .rs.txt ` references rather than included in the verified Cargo workspace.

The library-style `thiserror` sketch retains a typed variant and its source. Its expected behavior is a formatted line-specific error with the parse failure available through the source chain. This behavior is **not verified here**.

```text
use thiserror::Error;

#[derive(Debug, Error)]
enum ImportError {
    #[error("line {line}: invalid minor-unit amount")]
    InvalidAmount {
        line: usize,
        #[source]
        source: std::num::ParseIntError,
    },
}
```

The binary-style `anyhow` sketch adds context at the I/O boundary. Its expected error chain mentions both the file path and the underlying file-read failure. This behavior is **not verified here**.

```text
use anyhow::{Context, Result};

fn read_expenses(path: &str) -> Result<String> {
    std::fs::read_to_string(path).with_context(|| format!("reading expense file {path}"))
}
```

**Why Rust does it this way.** The standard `Error` trait is the shared interoperability contract. Derive and context crates reduce boilerplate for different use cases: typed public errors for libraries, and convenient contextual propagation for applications.

> **Common mistakes:** Exposing an `anyhow` error from a library when callers need stable variants; adding context repeatedly without new information; assuming a derive removes the need to model errors carefully.

> **Idiomatic way:** Use a typed enum at a library boundary. In a binary, use a typed domain error internally and add human-readable context near the command or process boundary. Verify third-party crate examples against the selected versions before compiling or teaching them as checked.

## Chapter Project — File-based expense tracker

### Overview and learning goals

Build a standard-library-only program that reads `description,minor_units` rows from a fixture, reports malformed lines with line numbers, preserves parse and I/O causes, and computes the total with checked arithmetic. The library returns errors; the binary presents them and sets its exit status.

### Functional requirements

1. Parse each nonblank row as a nonempty description and positive `u64` minor-unit amount.
2. Return distinct errors for malformed rows, empty descriptions, invalid integers, zero amounts, file-open/read failures, and total overflow.
3. Preserve `ParseIntError` and `io::Error` as error sources where applicable.
4. Read the fixture with a line-aware `BufRead` API and expose a path-based helper for the binary.
5. Compute the total with `checked_add`; never use floating-point amounts.
6. Print the count and total for the supplied three-row fixture.

### Non-functional requirements

- Edition 2024 and standard library only.
- Do not panic on file contents or ordinary I/O failures.
- Keep parsing and aggregation in the library; keep user output in the binary.
- Keep error context structured and testable.
- Tests cover valid input, line context, malformed/zero/empty fields, overflow, and I/O failure.

### File structure

```text
expense-tracker/
├── Cargo.toml
├── README.md
├── fixtures/
│   └── expenses.csv
├── src/
│   ├── lib.rs
│   └── main.rs
└── tests/
    └── expense_tracker.rs
```

### File-by-file description

- `Cargo.toml`: declares the `expense-tracker` edition-2024 package with no dependencies; must not claim an unverified course MSRV.
- `README.md`: records the input format, commands, and sample output; must not imply that minor-unit integers are floating-point currency.
- `fixtures/expenses.csv`: contains three nonblank sample rows; must not contain a header row because the parser treats each nonblank line as a transaction.
- `src/lib.rs`: defines `Expense::{new(String, u64) -> Result<Self, ExpenseError>, description(&self) -> &str, amount_minor(&self) -> u64}`, `ExpenseError`, `parse_expense_line(usize, &str) -> Result<Expense, ExpenseError>`, `read_expenses<R: BufRead>(R) -> Result<Vec<Expense>, ExpenseError>`, `read_expenses_from_path(impl AsRef<Path>) -> Result<Vec<Expense>, ExpenseError>`, and `total_minor(&[Expense]) -> Result<u64, ExpenseError>`; must not print or terminate the process.
- `src/main.rs`: defines `run() -> Result<(), Box<dyn Error>>` and `main() -> ExitCode`, calls the library, prints the report, and converts failure into a message and nonzero status; must not duplicate parsing or summation.
- `tests/expense_tracker.rs`: tests fixture output data, parsing errors and sources, checked overflow, and invalid UTF-8 I/O; must not inspect private fields.

### Step-by-step build guide

1. Define `Expense` with private fields and read-only accessors.
2. Define an error enum before parsing; include the line number and underlying cause where available.
3. Implement `Display` and `Error::source` for the enum.
4. Parse a single row, then add a generic `BufRead` loop that numbers lines and skips blanks.
5. Add a path helper that attaches the path to open failures.
6. Sum amounts using `try_fold` and `checked_add`.
7. Keep printing and exit-code selection in `main`.
8. Add tests for both valid rows and each important failure boundary.

### Acceptance criteria

From `solutions/ch07/project`, run `cargo fmt --check`, `cargo clippy --all-targets -- -D warnings`, and `cargo test`. All four integration tests pass. Run `cargo run`; it prints `expense_count=3 total_minor=1825`. An invalid amount reports its row number and retains its parse error as a source.

### Stretch goals

- Add a date column and keep date parsing errors distinct from amount errors.
- Add a `--input` path argument while preserving a useful default fixture.
- Add a category column and produce deterministic totals by category.

Reference solution: [solutions/ch07/project](../solutions/ch07/project/).

## Recap

- `Option` represents absence; `Result` represents success or failure with a cause.
- Combinators make transformations and fallible composition explicit.
- `?` propagates compatible errors and uses `From` conversions when available.
- Typed error enums let callers distinguish domain failures without parsing text.
- `Display` is a summary; `Error::source` preserves lower-level causes.
- `unwrap` and `expect` panic and do not belong on ordinary input paths.
- Libraries expose useful structured errors; binaries choose presentation and exit behavior.
- The `thiserror` and `anyhow` sketches in this chapter are written, unverified examples.

## Self-check quiz

1. When should you use `and_then` instead of `map`?
2. What does `?` do when the expression evaluates to `Err`?
3. Why implement `Error::source` for a wrapped parse error?
4. Why is `unwrap()` a poor response to malformed user input?
5. What is the intended distinction between `thiserror` and `anyhow` in this chapter?

<details>
<summary>Answers</summary>

1. When the transformation itself returns a `Result` and should be flattened into the current fallible chain.
2. It returns early from the function, converting the error if the return type supports that conversion.
3. It keeps the underlying cause available to diagnostics and other error-chain consumers.
4. It turns an expected, recoverable input failure into a panic instead of reporting it normally.
5. `thiserror` helps define typed library errors; `anyhow` helps an application propagate errors with context. The chapter’s dependency examples remain unverified here.

</details>

## Further reading

- [The Rust Book: Error Handling](https://doc.rust-lang.org/book/ch09-00-error-handling.html)
- [Rust by Example: `Result`](https://doc.rust-lang.org/rust-by-example/error/result.html)
- [Rust standard library: `Result`](https://doc.rust-lang.org/std/result/enum.Result.html), [`Option`](https://doc.rust-lang.org/std/option/enum.Option.html), and [`std::error`](https://doc.rust-lang.org/std/error/index.html)
- [`thiserror` documentation](https://docs.rs/thiserror/) and [`anyhow` documentation](https://docs.rs/anyhow/) — dependency examples above are unverified in this environment
- [Rust API Guidelines](https://rust-lang.github.io/api-guidelines/) and [Rust Design Patterns](https://rust-unofficial.github.io/patterns/)
