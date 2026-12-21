# Currency parsing and rounding library

## Overview and learning goals

Build a small library that parses USD amounts into integer cents and rounds using a declared increment. Practice unit, integration, table-style, and documentation tests. The checked-in reference currently uses only the standard library because crates.io is unavailable; the proptest variant is described as written, unverified in this environment and must be added after registry access returns.

## Functional requirements

1. Parse optional signs, whole-dollar values, and one or two fractional digits into signed cents.
2. Reject empty, malformed, over-precision, and overflowing values with a typed error.
3. Round to a positive cents increment using half-away-from-zero behavior.
4. Cover valid and invalid cases with integration tests and expose a doctest example.

## Non-functional requirements

- Never use floating-point arithmetic.
- Keep parsing and rounding deterministic and independent of locale.
- Return errors instead of panicking on input or arithmetic overflow.
- Keep tests independent and repeatable; test descriptions should identify behavior.
- Property testing with proptest is required for the completed course version but remains unverified until the dependency can be fetched and its MSRV checked.

## File structure

~~~text
project/
├── Cargo.toml
├── Cargo.lock
├── README.md
├── src/
│   └── lib.rs
└── tests/
    └── currency_cases.rs
~~~

## File-by-file description

| File | Responsibility and required items | Must not contain |
|---|---|---|
| Cargo.toml | Library package metadata and source path. | Network services or test-only runtime behavior. |
| Cargo.lock | Generated application/workspace resolution record. | Hand-edited dependency entries. |
| README.md | Requirements, tree, milestone guide, checks, and unverified property-test note. | A duplicate implementation. |
| src/lib.rs | MoneyError, parse_usd(&str) -> Result<i64, MoneyError>, round_to_increment(i64, i64) -> Result<i64, MoneyError>, and doctest. | Locale, file I/O, or floating point. |
| tests/currency_cases.rs | Public-API integration tests with tables and boundary values. | Private implementation access or network calls. |

## Step-by-step build guide

1. Define a compact error enum and implement Display and std::error::Error.
2. Parse the sign separately, split whole and fractional digits, and reject any third decimal place.
3. Convert the whole-dollar amount with checked multiplication by 100 and add the normalized fraction with checked arithmetic.
4. Implement increment rounding with quotient and remainder. State the tie rule and handle negative values symmetrically.
5. Add a doctest showing one parse and one rounding operation.
6. Add table-driven integration cases for valid forms, invalid precision, overflow, positive and negative ties, and invalid increments.
7. After crates.io is reachable, add proptest and generate values that test parse/format round trips and rounding invariants; inspect its rust-version before selecting a final MSRV.

## Acceptance criteria

From project/, run cargo fmt --all -- --check, cargo clippy --all-targets -- -D warnings, and cargo test. Four integration tests and the doctest must pass. The proptest requirement is not accepted as passed until the dependency-backed property suite is added and run.

Expected test summary includes four passing integration tests and one passing doctest.

## Stretch goals

- Add a currency-scale type supporting zero- and three-decimal currencies without floats.
- Add formatting from integer cents back to a canonical decimal string and property-test round trips.
- Benchmark parsing and rounding only after profiling shows these operations matter.
