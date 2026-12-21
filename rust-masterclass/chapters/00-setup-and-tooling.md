# Chapter 00 — Setup and Tooling

## Title and Overview

Rust gives you a compiler, package manager, formatter, linter, documentation generator, and test runner as one toolchain. This chapter establishes a repeatable workflow and teaches you to inspect what each tool proves. In production, a successful `cargo check` is useful evidence, but it is not the same as passing tests or running an integration service.

This chapter uses only the standard library and Cargo. Commands and compiler output were checked on Rust 1.100.1 in this course environment.

## Learning Objectives

After this chapter you can...

- Explain the roles of rustup, rustc, Cargo, rustfmt, Clippy, and rust-analyzer.
- Create and inspect a Rust package using the 2024 edition.
- Choose Cargo commands for checking, building, testing, formatting, linting, and documenting.
- Explain how manifests, editions, dependency features, and profiles affect a package.
- Distinguish a toolchain channel from an exact compiler release.
- Record which checks passed and which were blocked by the environment.

## Concept 1: Toolchains, channels, and compiler versions

`rustup` installs and selects toolchains. A channel such as `stable`, `beta`, or `nightly` is a moving name; a version such as `1.100.1` identifies a release. `rustc` compiles Rust source. Cargo invokes the compiler and coordinates package metadata, dependencies, tests, and other tools.

Inspect your setup:

```bash
rustup toolchain list
rustc --version
cargo --version
rustfmt --version
cargo clippy --version
```

Example output; version strings vary by installation:

```text
stable-x86_64-unknown-linux-gnu (active, default)
rustc 1.100.1 (20ddd0171 2026-11-25)
cargo 1.100.1 (3acc79c0c 2026-11-05)
rustfmt 1.11.0-stable (20ddd01716 2026-11-25)
clippy 0.1.100 (20ddd01716 2026-11-25)
```

Pinning a toolchain in `rust-toolchain.toml` makes a project request a known compiler instead of whatever `stable` means months later. A `rust-version` manifest field communicates the package’s minimum supported compiler. It is a compatibility promise, not a record of the compiler used today. This repository will not label its dependency-compatible MSRV until dependency metadata can be audited.

**Why Rust does it this way.** rustup handles installation and selection, rustc handles compilation, and Cargo orchestrates the project. Teams can test a compiler floor while developers use a suitable installed toolchain.

> **Common mistakes:** Treating `stable` as an immutable version; assuming a recent compiler proves compatibility with an older floor; forgetting that rustfmt and Clippy are installed per toolchain.

> **Idiomatic way:** Pin a toolchain for reproducible work, declare and test the actual supported compiler floor, and state precisely which checks ran.

> **Tip:** Run `rustup component list --installed` when a standard tool is missing.

### Mid-chapter Task 1 — Toolchain inventory

Record the active toolchain, compiler and Cargo versions, installed components, target triple, and whether the registry, Docker daemon, and PostgreSQL are reachable.

- **Requirements:** Include commands and literal results; label unavailable services blocked, not passed.
- **Example:** `rustc --version` → `rustc 1.100.1 (...)`; `docker info` → daemon access denied.
- **Hint:** Save each command’s output separately so one failure does not hide later checks.
- **Difficulty:** Easy.
- **Reference:** [toolchain inventory](../solutions/ch00/tasks/toolchain-inventory.md).

## Concept 2: Cargo packages and manifests

A package has a `Cargo.toml` manifest and one or more targets. A binary conventionally starts at `src/main.rs`; a library starts at `src/lib.rs`. `cargo new` creates a starter package. `cargo run` builds and runs a binary, while `cargo test` compiles and runs unit, integration, and documentation tests.

Create a package and inspect it:

```bash
cargo new receipt-check --edition 2024
cd receipt-check
cargo run
```

Expected program output:

```text
Hello, world!
```

A minimal manifest:

```toml
[package]
name = "receipt-check"
version = "0.1.0"
edition = "2024"

[dependencies]
```

`[package]` holds metadata. `edition` selects edition-specific language and tooling behavior; it does not select a compiler version. `[dependencies]` declares external crates. Features are named optional capabilities exposed by dependencies or your package. Enabling fewer dependency features can reduce compile time and dependency surface, provided needed APIs remain available. A workspace root centralizes metadata and lets Cargo operate on related packages.

**Why Rust does it this way.** Cargo makes project structure and dependency intent explicit in a text manifest. Editions allow language evolution while supporting code written under earlier rules.

> **Common mistakes:** Confusing edition with MSRV; enabling every optional feature; editing generated files without checking the manifest.

> **Idiomatic way:** Keep manifests intentional, enable only needed features, use workspaces for related crates, and commit lockfiles for applications and binaries.

### Mid-chapter Task 2 — Manifest reading

Inspect a generated package and annotate each manifest field. Add `rust-version` only after choosing and checking the supported compiler.

- **Requirements:** Explain package name/version, edition, targets, dependencies, and features; do not invent an MSRV.
- **Example input:** A small `Cargo.toml` with one dependency and one named feature.
- **Example output:** A field-by-field explanation and a note that dependency compatibility must be checked.
- **Hint:** `cargo metadata --no-deps --format-version 1` shows Cargo’s local package metadata.
- **Difficulty:** Medium.
- **Reference:** [manifest reading](../solutions/ch00/tasks/manifest-reading.md).

## Concept 3: The Cargo feedback loop

Cargo commands answer different questions. `check` type-checks quickly without producing a normal final binary. `build` compiles. `run` builds and executes. `test` compiles and runs tests, including doc tests by default. `fmt --check` checks formatting without changing files. Clippy reports common correctness and style concerns. `doc` generates API documentation. `--release` selects optimized settings instead of the default development profile.

Save this complete program as `src/main.rs`:

```rust
fn total_minor_units(prices: &[u64]) -> Option<u64> {
    prices
        .iter()
        .try_fold(0_u64, |total, price| total.checked_add(*price))
}

fn main() {
    let receipt = [1_250, 375, 2_000];
    match total_minor_units(&receipt) {
        Some(total) => println!("total_minor_units={total}"),
        None => println!("total overflowed"),
    }
}
```

Run checks from the package directory:

```bash
cargo fmt --check
cargo check
cargo clippy --all-targets -- -D warnings
cargo test
cargo run
cargo build --release
cargo doc --no-deps
```

Expected program output:

```text
total_minor_units=3625
```

`cargo doc --open` generates and opens docs locally. On a headless system, use `cargo doc --no-deps` and open `target/doc/<package>/index.html`. External crate docs are hosted at docs.rs; the content depends on the crate release.

**Why Rust does it this way.** Separate fast feedback commands isolate type errors, lint concerns, tests, formatting, and runtime behavior. Debug and release profiles optimize for different needs, so understand which profile produced an observation.

> **Common mistakes:** Treating `cargo check` as a full build/test; assuming `cargo test` checks formatting or Clippy; ignoring doc tests; benchmarking debug output; assuming HashMap iteration is stable.

> **Idiomatic way:** Use formatting, Clippy with warnings denied, and tests including doctests as a combined gate. Use release builds when evaluating optimized behavior.

### Mid-chapter Task 3 — Choose the right command

For quick type feedback, runnable binary, test suite, formatting gate, lint gate, generated docs, and optimized build, name the Cargo command and explain what it does and does not prove.

- **Requirements:** Give a command for each situation and explain the `--` separator in the Clippy invocation.
- **Example input:** “I need to know whether documentation examples compile.”
- **Example output:** `cargo test` runs unit, integration, and doc tests; it does not replace formatting or lint checks.
- **Hint:** Cargo options go before `--`; options after it are passed to the underlying tool.
- **Difficulty:** Easy.
- **Reference:** [Cargo command choices](../solutions/ch00/tasks/cargo-commands.md).

## Concept 4: Editors, registries, and dependency features

Rust-analyzer is a language server commonly used by editors. It provides diagnostics, completion, navigation, and refactoring support by analyzing your workspace; it does not replace compiling and testing. Cargo resolves dependencies from configured registries, commonly crates.io, and records resolved versions in `Cargo.lock` when appropriate. A registry outage can prevent fresh resolution even if some sources are cached.

Inspect a workspace and its enabled dependency features:

```bash
cargo metadata --no-deps --format-version 1
cargo tree -e features
cargo doc --open
```

`cargo tree -e features` and `cargo doc --open` may need resolved dependencies. If they fail because the registry is unavailable, record the result as blocked. Do not call it a source-code failure or a successful check.

**Why Rust does it this way.** Explicit feature selection supports optional capabilities without compiling every integration into every project. Cargo’s lockfile supports repeatable application builds; registries distribute shared crates.

> **Common mistakes:** Assuming editor diagnostics prove CI success; treating network errors as source errors; assuming a lockfile means sources are cached; enabling dependency features without checking their impact.

> **Idiomatic way:** Use editor assistance continuously and verify with Cargo. Inspect features and versions before adding a crate; keep offline limitations in the handoff record.

> **Rust Proverb/Rule of Thumb:** Make dependency boundaries visible, then compile the boundary you intend to ship.

## Chapter Project — Toolchain and package report

### Overview and learning goals

Build a small CLI that reports the Rust toolchain and project-check commands a teammate should run. Practice clear reporting without dependencies or external service calls.

### Functional requirements

1. Print the course edition and actual compiler version from `rustc --version` when available.
2. Accept `--check` and print the standard local verification commands.
3. Label optional unavailable tool probes as unavailable while still exiting successfully.
4. Never claim a check passed unless the program ran it and observed success.

### Non-functional requirements

- Use only std; handle expected process failures without panicking.
- Keep output deterministic and test report formatting and arguments.
- Do not automatically invoke Docker, PostgreSQL, or network probes.

### File structure

```text
toolcheck/
├── Cargo.toml
├── README.md
├── src/
│   ├── main.rs
│   └── report.rs
└── tests/
    └── report_cli.rs
```

### File-by-file description

- `Cargo.toml`: package metadata, edition 2024, no third-party dependencies; must not claim an unverified dependency MSRV.
- `README.md`: usage and limitations; must not claim external services were checked.
- `src/main.rs`: CLI entry with `fn main()` and fallible `fn run() -> Result<(), Box<dyn std::error::Error>>`; must not own report-formatting policy.
- `src/report.rs`: pure report types and helpers, including `pub fn render(check_mode: bool) -> String`; must not mutate the host or start services.
- `tests/report_cli.rs`: integration tests for stable output and arguments; must not use network, Docker, or PostgreSQL.

### Step-by-step build guide

1. Create a binary package with edition 2024 and no dependencies.
2. Define report sections and keep formatting in `report.rs`.
3. Parse `--check` with `std::env::args`; reject unknown flags helpfully.
4. Probe `rustc --version` with `std::process::Command`; report missing/nonzero commands honestly.
5. Test plain and check modes, ensuring suggested commands are not represented as results.
6. Run acceptance commands and compare observed output with the README.

### Acceptance criteria

Run `cargo fmt --check`, `cargo clippy --all-targets -- -D warnings`, and `cargo test`. Output includes a compiler version when available and labels unavailable probes honestly. Tests require no external services.

### Stretch goals

- Add JSON output with correct string escaping.
- Print the active target triple.
- Compare a requested compiler version without claiming it is the dependency-compatible MSRV.

Reference project: [solutions/ch00/project](../solutions/ch00/project/).

## Recap

- rustup selects toolchains; rustc compiles; Cargo coordinates packages and checks.
- A channel is a moving name; an exact release is more reproducible.
- Edition and compiler floor are distinct decisions.
- Cargo check, build, test, fmt, Clippy, and doc answer different questions.
- Doc tests are part of `cargo test`.
- Feature selection changes which optional capabilities compile.
- A registry or service outage is blocked, never silently passed.

## Self-check quiz

1. Which tool installs and selects Rust toolchains?
2. Does `cargo check` run tests?
3. Does edition specify the minimum compiler?
4. What does `--` do in `cargo clippy --all-targets -- -D warnings`?
5. How should a crates.io DNS failure be recorded?

<details>
<summary>Answers</summary>

1. rustup.
2. No; use `cargo test`.
3. No. Edition and `rust-version` are distinct.
4. It ends Cargo options and passes `-D warnings` to Clippy.
5. As an environment-blocked registry check, not a pass.

</details>

## Further reading

- [The Rust Book: Getting Started](https://doc.rust-lang.org/book/ch01-00-getting-started.html)
- [Rust by Example](https://doc.rust-lang.org/rust-by-example/)
- [Cargo Book](https://doc.rust-lang.org/cargo/)
- [Rustup Book](https://rust-lang.github.io/rustup/)
- [Rust Edition Guide](https://doc.rust-lang.org/edition-guide/)
- [rust-analyzer manual](https://rust-analyzer.github.io/book/)
- [rustc](https://doc.rust-lang.org/rustc/), [Clippy](https://doc.rust-lang.org/clippy/), and [rustfmt](https://rust-lang.github.io/rustfmt/)
- [docs.rs](https://docs.rs/) and [crates.io](https://crates.io/)
