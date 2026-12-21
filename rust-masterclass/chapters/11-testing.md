# Chapter 11 — Testing Rust Code

## Title and Overview

Tests are executable design notes. Rust’s built-in test harness makes unit, integration, and documentation tests easy to run without a test framework dependency. Good tests check observable behavior at boundaries, while traits make outside systems replaceable with small fakes. Property tests, benchmarks, snapshots, and database tests add specialized evidence when their cost is justified.

This chapter first verifies the standard-library test tools that work in this environment. The registry is unreachable, so proptest, Criterion, insta, llvm-cov, and testcontainers workflows are documented as written, unverified in this environment. Their checks are not counted as passed.

## Learning Objectives

After this chapter you can...

- Distinguish unit, integration, and documentation tests and explain where each lives.
- Write boundary-focused assertions, table-style tests, and narrow should-panic tests.
- Share test helpers and local fixtures without coupling tests to production internals.
- Replace an external dependency behind a trait with an in-memory fake.
- Explain what property testing, benchmarking, snapshot testing, coverage, and database integration tests contribute.
- Keep tests deterministic and separate environmental prerequisites from results.

## Concept 1: Unit, integration, documentation, and panic tests

Unit tests live beside implementation code in a cfg(test) module. They can inspect private items and are suited to small invariants. Integration tests live under tests/ and compile as separate crates; they can only use the public API. Documentation tests compile examples shown in API docs and protect examples from drifting. Cargo test runs these targets together, including doctests for library crates.

Use should_panic only when the panic itself is the documented behavior. Give it an expected substring so an unrelated panic does not accidentally satisfy the test. For untrusted values, prefer a Result and assert the error rather than deliberately panicking.

This library source uses a table of inputs, checks overflow, includes a narrow should-panic demonstration, and contains an indented doctest.

Runnable source mirror: [testing_patterns.rs](../solutions/ch11/examples/testing_patterns.rs).

```rust
//! Small pure functions make table-style unit tests easy to read.
//!
//!     use ch11_examples::checked_total;
//!     assert_eq!(checked_total(&[120, 80]), Some(200));
//!     assert_eq!(checked_total(&[u64::MAX, 1]), None);

pub fn checked_total(amounts: &[u64]) -> Option<u64> {
    amounts
        .iter()
        .try_fold(0_u64, |total, amount| total.checked_add(*amount))
}

#[cfg(test)]
mod tests {
    use super::checked_total;

    #[test]
    fn totals_a_table_of_receipts() {
        let cases = [
            (&[120, 80][..], Some(200)),
            (&[][..], Some(0)),
            (&[u64::MAX, 1][..], None),
        ];
        for (amounts, expected) in cases {
            assert_eq!(checked_total(amounts), expected, "amounts={amounts:?}");
        }
    }

    #[test]
    #[should_panic(expected = "deliberate invariant demonstration")]
    fn should_panic_is_for_a_specific_panic_contract() {
        panic!("deliberate invariant demonstration");
    }
}
```

Expected test output includes two passing unit tests and one passing doctest. The exact duration and harness formatting vary by machine.

**Why Rust does it this way.** Tests are ordinary Rust code compiled by Cargo, so they use the same types and compiler checks as production code. Integration tests model a consumer of the public API, while unit tests can focus on internal invariants.

**Common mistakes.** A should-panic test without an expected message can pass because the test panicked for the wrong reason. Tests that assert private implementation details can make harmless refactors painful. A test passing locally does not prove an external database, broker, or container daemon is available.

> **Idiomatic way:** test public behavior at the integration boundary, keep unit tests near complex invariants, and use precise failure assertions.

> **Rust Proverb/Rule of Thumb:** if a test needs a sleep to pass reliably, first look for an uncontrolled dependency or race.

### Mid-chapter Task 1 — Add cases without duplicating assertions

- **Description:** Test fee arithmetic for a normal payment, a zero rate, and multiplication overflow.
- **Requirements:** Put input and expected output together in a table, then run one assertion per row.
- **Example output:** table_cases_passed=3.
- **Hint:** A fixed array of tuples keeps each input beside its expected result.
- **Difficulty:** Easy.
- **Reference:** [table_test.rs](../solutions/ch11/tasks/table_test.rs).

## Concept 2: Test helpers, fixtures, fakes, and mocks

Test helpers should remove repetition while leaving each test’s intent visible. A small static fixture works well for stable input. include_str! embeds a file at compile time, so the test does not depend on its current working directory. Large or mutable data can instead be read from a path built from a known manifest directory.

When application logic talks to a database or payment gateway, put that interaction behind a trait. A fake is a small in-memory implementation that returns controlled outcomes. It is often easier to understand than a generated mock because the fake exposes only the behavior the test needs. A mocking library can help when expectations are numerous or call order matters, but it adds dependency and setup cost.

This runnable fake implements a read port with a map and lets the policy function stay generic over that port.

Runnable source mirror: [fake_repository.rs](../solutions/ch11/examples/fake_repository.rs).

```rust
use std::collections::BTreeMap;

trait AccountReader {
    fn balance_minor(&self, account_id: u64) -> Option<i64>;
}

struct MemoryAccounts(BTreeMap<u64, i64>);

impl AccountReader for MemoryAccounts {
    fn balance_minor(&self, account_id: u64) -> Option<i64> {
        self.0.get(&account_id).copied()
    }
}

fn can_cover<R: AccountReader>(accounts: &R, account_id: u64, amount_minor: i64) -> bool {
    accounts
        .balance_minor(account_id)
        .is_some_and(|balance| balance >= amount_minor)
}

fn main() {
    let accounts = MemoryAccounts(BTreeMap::from([(18, 5_000)]));
    println!("transfer_allowed={}", can_cover(&accounts, 18, 1_250));
}
```

Expected output: transfer_allowed=true.

**Why Rust does it this way.** Traits define behavior independently of a concrete database client. The test can provide a fake without starting infrastructure, and the compiler checks that both the real and fake implementations satisfy the same contract.

**Common mistakes.** A fake that reimplements too much production logic can repeat the same bug. A mock that checks every internal call can freeze implementation details. A fixture that is silently read relative to the shell’s current directory can work in an IDE and fail in CI.

> **Tip:** start with a tiny fake. Add a mocking crate only when expectation setup becomes more complex than the behavior being tested.

> **Idiomatic way:** define ports around meaningful application behavior, then make fakes return clear values and failures.

### Mid-chapter Task 2 — Exercise a failing payment port

- **Description:** Implement a fake payment adapter that returns a controlled decline.
- **Requirements:** Keep the application-facing trait small and print a stable decline label.
- **Example output:** authorization=declined.
- **Hint:** Do not simulate a real network error with a sleep; return the failure directly.
- **Difficulty:** Medium.
- **Reference:** [fake_failure.rs](../solutions/ch11/tasks/fake_failure.rs).

## Concept 3: Fixtures and repeatable integration tests

An integration test lives in its own crate and exercises only public APIs. It can use a local fixture when parsing realistic input is part of the behavior. A fixture should be small, named for its purpose, and checked into version control when it is deterministic test data.

For a file embedded by include_str!, the path is resolved relative to the source file. That removes a runtime working-directory dependency. It is useful for compact fixtures, while very large inputs may be better streamed from disk.

Runnable source mirror: [fixture_reader.rs](../solutions/ch11/examples/fixture_reader.rs).

```rust
const FIXTURE: &str = include_str!("fixtures/amounts.txt");

fn main() {
    let count = FIXTURE.lines().count();
    println!("fixture_rows={count}");
}
```

Expected output: fixture_rows=3.

**Why Rust does it this way.** A compile-time embedded fixture is portable across test runners because runtime lookup does not depend on the process working directory.

**Common mistakes.** Including a fixture makes it part of the binary, so it is a poor choice for huge data. Snapshot files should not be accepted blindly: reviewers need to understand why visible output changed.

> **Idiomatic way:** use a tiny embedded fixture for parser tests and a temporary directory or controlled database for tests of actual filesystem behavior.

### Mid-chapter Task 3 — Count stable fixture records

- **Description:** Count the supplied amount fixture and report the number of records.
- **Requirements:** Do not hard-code the answer; read the same fixture used by the example.
- **Example output:** fixture_values=3.
- **Hint:** Locate the file relative to the source file, not relative to the terminal’s working directory.
- **Difficulty:** Easy.
- **Reference:** [fixture_count.rs](../solutions/ch11/tasks/fixture_count.rs).

## Concept 4: Property tests, benchmarks, snapshots, coverage, and databases

Example-based tests name chosen cases. Property tests generate many inputs and check an invariant, such as parsing a canonical amount and formatting it again. proptest is useful when a small set of hand-picked examples cannot cover a large input space; shrinking can reduce a failure to a simpler counterexample. The planned currency project property suite is documented in [proptest_currency.rs.txt](../solutions/ch11/unverified/proptest_currency.rs.txt) and is written, unverified in this environment.

Criterion measures performance repeatedly and reports statistical comparisons. Benchmarks should isolate the operation of interest and avoid including unrelated setup. insta stores reviewable snapshots for structured or rendered output; update snapshots intentionally and review diffs. cargo llvm-cov collects coverage, which helps find unexecuted branches but does not establish correctness. These tools do not replace focused assertions.

Database integration tests should use a dedicated test database configured by DATABASE_URL or provision an isolated Postgres instance with testcontainers when Docker is available. Tests must apply migrations, isolate or clean their data, and test transaction behavior against the real engine. A skipped database test is not a passed test.

**Why Rust does it this way.** Rust’s ordinary test harness stays small; specialized crates add generation, benchmarking, snapshot review, or environment provisioning only when needed.

**Common mistakes.** Treating coverage percentage as a quality score can reward tests that execute lines but assert nothing. Benchmarks that include allocation of fixtures can measure setup instead of the target operation. Shared database rows make tests order-dependent.

> **Warning:** These crate- and service-backed checks are written, unverified in this environment. Do not report them as passing until dependencies are resolved and Postgres or Docker is actually available.

> **Idiomatic way:** begin with deterministic unit and integration tests, add a specialized tool to answer a specific question, and report skipped or blocked checks separately.

```bash
cargo test --workspace
cargo test --doc
cargo llvm-cov --workspace --all-features
cargo bench --workspace
cargo insta test --workspace
DATABASE_URL=postgres://... cargo test --test postgres_integration
cargo test --test containerized_postgres
```

The first two commands are verified for the standard-library workspace here. The remaining commands require external tools, dependencies, or infrastructure and are written, unverified in this environment.

## Chapter Project — Currency parsing and rounding library

The reference tree and full specification are in [the project README](../solutions/ch11/project/README.md). The locally verified implementation uses integer cents and the standard test harness. The required property-test extension is explicitly unverified because the registry cannot currently be reached.

### Overview and learning goals

Build a library that parses signed USD values into cents and rounds to a declared increment. Practice a public API, typed errors, doctests, table-driven integration tests, and clear boundaries between verified checks and blocked tooling.

### Functional requirements

1. Parse signed decimal strings with at most two fractional digits into i64 cents.
2. Reject malformed, over-precision, and out-of-range inputs with a typed error.
3. Round to a positive increment using half-away-from-zero behavior.
4. Test normal and boundary behavior through public integration tests and a doctest.
5. Add proptest round-trip and rounding properties when registry access is available.

### Non-functional requirements

Never use floating point, never panic on bad input, keep locale out of parsing, and make tests deterministic. The dependency-backed property suite is not counted as verified.

### File structure

```text
solutions/ch11/project/
├── Cargo.toml
├── Cargo.lock
├── README.md
├── src/
│   └── lib.rs
└── tests/
    └── currency_cases.rs
```

### File-by-file description

| File | Responsibility, required API, and exclusions |
|---|---|
| Cargo.toml | Library package and source path; no external dependencies in the verified version. |
| Cargo.lock | Generated lockfile; no manual edits. |
| README.md | Complete project requirements, file descriptions, milestones, checks, and blocked property-test note. |
| src/lib.rs | MoneyError, parse_usd(&str) -> Result<i64, MoneyError>, round_to_increment(i64, i64) -> Result<i64, MoneyError>, and doctest; no floats or I/O. |
| tests/currency_cases.rs | Public API cases for signs, precision, overflow, rounding ties, and invalid increments; no private access or external service calls. |

### Step-by-step build guide

Follow the seven milestones in the project README: typed errors, sign and decimal parsing, checked cents conversion, quotient/remainder rounding, doctest, table-driven integration cases, then property testing after registry access returns.

### Acceptance criteria

The project fmt, Clippy, unit, integration, and doctest checks pass locally. Four integration tests and the doctest pass. The proptest requirement remains unverified and must not be marked complete until it is added and run.

### Stretch goals

1. Add canonical formatting and test parse/format round trips.
2. Support explicit currency scales without floats.
3. Benchmark only after profiling demonstrates a meaningful performance question.

## Recap

- Unit tests inspect internal invariants; integration tests exercise the public API; doctests keep examples executable.
- Use should_panic narrowly and specify the expected panic text.
- Tables keep inputs and expected results together; fixtures should be deterministic and located reliably.
- Traits allow small in-memory fakes to replace external systems.
- Property tests explore broad input spaces; benchmarks measure performance; snapshots review output changes.
- Coverage measures execution, not correctness.
- A skipped or infrastructure-blocked database test is not a pass.

## Self-check quiz

1. What can a unit test access that an integration test cannot?
2. Why should a should-panic test include an expected message?
3. What makes a fake different from a real database adapter?
4. Does 100 percent line coverage prove a function is correct?
5. Why must a test skipped because Postgres is unavailable not be reported as passed?

<details>
<summary>Answers</summary>

1. Unit tests in the module can access private implementation items; integration tests use only public APIs.
2. The expected text ensures the test did not pass because of an unrelated panic.
3. A fake is a controlled in-memory implementation used for tests; it does not perform real persistence or network I/O.
4. No. It shows lines ran, not that assertions cover the relevant behavior or edge cases.
5. The database behavior was never exercised, so there is no evidence that the check succeeded.

</details>

## Further reading

- [The Rust Book: How to Write Tests](https://doc.rust-lang.org/book/ch11-00-testing.html)
- [The Rust Book: Test Organization](https://doc.rust-lang.org/book/ch11-03-test-organization.html)
- [Rust By Example: Testing](https://doc.rust-lang.org/rust-by-example/testing.html)
- [Cargo Book: cargo test](https://doc.rust-lang.org/cargo/commands/cargo-test.html)
- [Standard library test attributes](https://doc.rust-lang.org/reference/attributes/testing.html)
- [proptest documentation](https://docs.rs/proptest/)
- [Criterion documentation](https://docs.rs/criterion/)
- [insta documentation](https://docs.rs/insta/)
- [cargo-llvm-cov documentation](https://github.com/taiki-e/cargo-llvm-cov)
- [testcontainers-rs documentation](https://docs.rs/testcontainers/)
- [Rust API Guidelines](https://rust-lang.github.io/api-guidelines/)
