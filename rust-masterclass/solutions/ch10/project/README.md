# Rate calculator workspace project

## Overview and learning goals

Build a small library crate and a binary crate in one Cargo workspace. Learn how workspace-level package metadata keeps versions and edition consistent, how a library exposes a curated API, and how a feature is selected by a dependent package.

## Functional requirements

1. The rate-core library validates a basis-point rate from 0 through 10,000.
2. The rate-core library computes a fee in integer minor units and returns a typed error for invalid rates or multiplication overflow.
3. The rate-cli binary accepts exactly amount-minor and basis-points and prints fee_minor followed by the value.
4. Invalid input prints a useful error to stderr and exits unsuccessfully.
5. The CLI enables the strict-input feature of rate-core; the feature must be declared even though this first version does not change calculation behavior.

## Non-functional requirements

- Use only the standard library and a local path dependency.
- Expose only the types and functions required by callers.
- Do not use floating point for monetary values.
- Unit-test rate validation and overflow handling; run doctests through Cargo.
- Keep the CLI thin: parsing and process exit behavior belong in the binary, calculation belongs in the library.

## File structure

```text
project/
├── Cargo.toml
├── Cargo.lock
├── README.md
└── crates/
    ├── rate-core/
    │   ├── Cargo.toml
    │   └── src/
    │       └── lib.rs
    └── rate-cli/
        ├── Cargo.toml
        └── src/
            └── main.rs
```

## File-by-file responsibilities

| File | Responsibility and required public API | Must not contain |
|---|---|---|
| Cargo.toml | Workspace membership, resolver, and shared edition/version/license. | Application logic or third-party dependencies. |
| Cargo.lock | Reproducible resolution for the binary workspace. | Hand-edited dependency decisions. |
| README.md | Requirements, milestones, commands, acceptance criteria, and extensions. | A second implementation of the fee logic. |
| crates/rate-core/Cargo.toml | Library package metadata and strict-input feature declaration. | CLI dependencies. |
| crates/rate-core/src/lib.rs | BasisPoints, RateError, TryFrom<u16>, fee_minor(u64, BasisPoints) -> Result<u64, RateError>, and unit tests. | Argument parsing, environment access, or process termination. |
| crates/rate-cli/Cargo.toml | Binary package metadata and path dependency enabling strict-input. | Registry dependencies. |
| crates/rate-cli/src/main.rs | main() -> ExitCode and private argument parsing/calculation orchestration. | Fee arithmetic duplicated from rate-core. |

## Step-by-step build guide

1. Create the workspace manifest and list both crate members.
2. Add shared edition, version, and license metadata, then inherit them from each member manifest.
3. Define BasisPoints as a private-field newtype. Add checked construction with TryFrom<u16>.
4. Define a small error enum that implements Display and std::error::Error without a derive dependency.
5. Implement fee calculation using checked integer multiplication and document its rounding rule: fractional minor units are truncated.
6. Add library unit tests for a normal value, an invalid rate, and overflow.
7. Add the binary crate and a path dependency that enables strict-input.
8. Parse exactly two arguments, convert errors into user-facing messages, and keep the binary free of domain arithmetic.
9. Run formatting, Clippy, tests, and the documented CLI invocations from the workspace root.

## Acceptance criteria

Run these commands from project/:

```bash
cargo fmt --all -- --check
cargo clippy --workspace --all-targets -- -D warnings
cargo test --workspace
cargo run -p rate-cli -- 20000 125
```

Expected CLI output:

```text
fee_minor=250
```

The test command must report three passing library unit tests and zero failing doctests. An invalid rate such as 10001 must exit nonzero and print an error mentioning the allowed maximum.

## Stretch goals

- Add a currency option while keeping rate-core independent of terminal I/O.
- Add a second workspace member that reads a file of amounts and uses the public library API.
- Add a feature that changes only input validation policy, and test both feature configurations explicitly.
