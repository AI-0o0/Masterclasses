# Chapter 10 — Cargo Workspaces, Crates, and Project Layout

## Title and Overview

As Rust programs grow, the question shifts from “which function owns this value?” to “which crate owns this responsibility?” Cargo packages can contain library and binary targets, and a workspace coordinates multiple packages in one repository. A clear public API, controlled feature set, and deliberate versioning make code easier to test, reuse, and release.

This chapter builds on the modules from Chapter 02 and traits from Chapter 06. A module is a namespace inside a crate; a crate is a compilation unit; a package is a Cargo manifest and its targets; a workspace is a group of packages built together.

## Learning Objectives

After this chapter you can...

- Distinguish modules, crates, packages, library targets, binary targets, and workspaces.
- Organize reusable behavior in a library crate and process concerns in a binary crate.
- Curate an API with visibility and public re-exports.
- Define and select Cargo features and explain their additive behavior.
- Explain semantic-versioning expectations for a public Rust API.
- Use Cargo metadata, audit, deny, vendor, and publish commands for their intended purposes.

## Concept 1: Crate, package, and workspace boundaries

A crate is compiled as a unit. A package is described by Cargo.toml and can expose a library target, a binary target, or both. A workspace groups packages so commands can check or test them together. A library provides reusable behavior; a binary parses input, selects configuration, and turns errors into process exit codes.

For example, payment rules belong in a library that both a command-line tool and an HTTP service can use. The short source below keeps its implementation module private and re-exports one public type as the crate-facing API.

Runnable source mirror: [crate_api.rs](../solutions/ch10/examples/crate_api.rs).

```rust
mod fees {
    pub struct Schedule {
        basis_points: u16,
    }

    impl Schedule {
        pub fn new(basis_points: u16) -> Self {
            Self { basis_points }
        }

        pub fn fee_for(&self, amount_minor: u64) -> u64 {
            amount_minor * u64::from(self.basis_points) / 10_000
        }
    }
}

pub use fees::Schedule;

fn main() {
    let schedule = Schedule::new(125);
    println!("fee_minor={}", schedule.fee_for(20_000));
}
```

Expected output: fee_minor=250.

**Why Rust does it this way.** Visibility and crate boundaries are explicit and checked during compilation. Public visibility lets a type be named outside its private module; a re-export offers a stable path without exposing every implementation detail.

**Common mistakes.** Making every module public couples downstream callers to internal layout. Putting command-line parsing and business rules in one binary root makes reuse and testing harder.

> **Idiomatic way:** keep implementation modules private by default, expose a small public API, and re-export types when that gives callers a clear path.

> **Rust Proverb/Rule of Thumb:** the best public API is the smallest one that lets callers do the real work.

### Mid-chapter Task 1 — Publish a focused account identifier

- **Description:** Create a private account module with an AccountId newtype, then re-export AccountId at the crate root.
- **Requirements:** Keep its integer private; expose new(u64) -> AccountId and value(&self) -> u64.
- **Example output:** account_id=42.
- **Hint:** A public tuple field makes representation part of the API. Prefer a private field and a method.
- **Difficulty:** Easy.
- **Reference:** [library_api.rs](../solutions/ch10/tasks/library_api.rs).

## Concept 2: Workspaces, shared metadata, and local dependencies

A workspace root declares member packages and can hold shared metadata such as edition, version, and license. Members can inherit this metadata. A workspace also shares a lockfile and target directory, so common dependencies are resolved once and build artifacts are reused.

Use a path dependency when one package depends on another in the same repository. This remains an ordinary crate boundary: the caller sees only the dependency’s public API. Workspace membership does not make private types visible.

The Chapter Project contains the rate-core library and rate-cli binary joined by a workspace. From its root, inspect the graph with **cargo metadata --no-deps --format-version 1**. Then run **cargo test --workspace** to test every member.

**Why Rust does it this way.** Crates provide strong compile-time boundaries without requiring separate repositories. A workspace coordinates related packages while preserving independent manifests, targets, and dependency declarations.

**Common mistakes.** A virtual workspace root has no package target, so cargo run there can be ambiguous or fail. Select a package with -p package-name. Another mistake is forgetting to include a local package as a workspace member, which can leave normal workspace commands from covering it.

> **Tip:** cargo tree --workspace shows which packages depend on each other and why a crate is present.

> **Idiomatic way:** put domain logic in a library package, keep executables thin, and use the workspace root for shared build policy rather than application logic.

### Mid-chapter Task 2 — Select an opt-in feature

- **Description:** Read a compile-time feature and print standard or strict validation mode.
- **Requirements:** The default build says validation=standard; enabling the feature says validation=strict.
- **Example commands:** cargo run --example feature_selection and cargo run --features strict-mode --example feature_selection.
- **Example outputs:** validation=standard, then validation=strict.
- **Hint:** Declare features in Cargo.toml. A feature cfg selects code during compilation.
- **Difficulty:** Medium.
- **Reference:** [feature_selection.rs](../solutions/ch10/examples/feature_selection.rs).

## Concept 3: Features and conditional compilation

Cargo features expose optional compile-time capabilities. They are additive: if two dependencies activate different features of the same package, Cargo builds that package with the union. A feature should represent an optional capability, not a mutually exclusive runtime mode that callers assume can be combined safely.

Feature cfg attributes remove or include an item at compile time. The cfg! macro evaluates to a Boolean constant, so both sides of its if expression still need to type-check. An item-level cfg is useful when a platform-specific API does not exist on another platform.

Runnable source mirror: [feature_selection.rs](../solutions/ch10/examples/feature_selection.rs).

```rust
fn main() {
    #[cfg(feature = "strict-mode")]
    println!("validation=strict");

    #[cfg(not(feature = "strict-mode"))]
    println!("validation=standard");
}
```

Default expected output: validation=standard. With the strict-mode feature enabled: validation=strict.

This source reports the pointer width selected by the target.

Runnable source mirror: [conditional_compilation.rs](../solutions/ch10/examples/conditional_compilation.rs).

```rust
fn main() {
    let architecture = if cfg!(target_pointer_width = "64") {
        "64-bit"
    } else {
        "32-bit"
    };
    println!("pointer_width={architecture}");
}
```

Expected output on a 64-bit target: pointer_width=64-bit.

**Why Rust does it this way.** Conditional compilation keeps unsupported code out of a target build instead of asking runtime branches to name APIs that do not exist there. Cargo’s additive model lets dependency graphs converge on one compiled configuration.

**Common mistakes.** Features are not a security boundary; a consumer can enable them. Do not assume no-default-features means no optional behavior if dependencies enable features transitively. Avoid exclusive feature pairs unless the crate validates and documents that constraint.

> **Warning:** feature combinations can multiply quickly. Test the default, no-default-features, and meaningful combinations rather than assuming one successful build proves them all.

> **Idiomatic way:** give features descriptive capability names, keep defaults intentional, and gate the smallest possible module or dependency surface.

### Mid-chapter Task 3 — Review a proposed version bump

- **Description:** Compare two version triples and report whether the newer one is greater.
- **Requirements:** Use named major/minor/patch fields and lexicographic ordering; do not compare rendered strings.
- **Example output:** upgrade_available=true for 1.4.2 to 1.5.0.
- **Hint:** Deriving Ord on a struct compares fields in declaration order.
- **Difficulty:** Easy.
- **Reference:** [semver.rs](../solutions/ch10/tasks/semver.rs).

## Concept 4: Public APIs, semantic versioning, and release hygiene

Semantic versioning communicates the compatibility promise of a public API. In the common MAJOR.MINOR.PATCH scheme, patch releases fix compatible bugs, minor releases add compatible functionality, and major releases may break compatibility. Public item paths, public trait requirements, and feature behavior are part of the API users compile against. Removing a public function or changing a public trait requirement can break downstream crates.

Use **cargo doc --workspace --no-deps** to generate documentation. Use **cargo publish --dry-run -p package-name** to check packaging; publishing requires registry access and credentials. **cargo vendor** copies registry dependencies into a local vendor directory. **cargo audit** checks a lockfile against RustSec advisories. **cargo deny** can enforce configured policies for licenses, sources, and advisories. These tools require installation and usually current external registry or advisory data.

**Why Rust does it this way.** Rust libraries are compiled directly into downstream programs, so source compatibility affects whether consumer code compiles. A semver-aware release process makes this coupling visible before upgrades.

**Common mistakes.** A manifest version does not automatically guarantee semantic-versioning discipline. Publishing an unreviewed API, changing feature defaults casually, or editing a lockfile manually can surprise users. A lockfile pins exact resolutions for an application; libraries generally publish dependency constraints and do not impose their lockfile on downstream applications.

> **Tip:** review public docs with cargo doc --workspace --no-deps --open before release.

> **Idiomatic way:** treat every public item as a compatibility decision, document behavior and errors, and use an application lockfile as the reproducible record of resolved dependencies.

## Chapter Project — Rate calculator workspace

### Overview and learning goals

Separate checked fee arithmetic from command-line concerns. Practice workspace metadata inheritance, features, a public library API, unit tests, and one thin binary consumer.

### Functional requirements

1. Validate basis points from 0 through 10,000.
2. Calculate fees in integer minor units with checked multiplication.
3. Parse exactly two CLI arguments and reject malformed input or extra arguments.
4. Print a successful fee in the documented key/value format.
5. Enable the library’s declared strict-input feature from the binary manifest.

### Non-functional requirements

Use standard-library errors, avoid floating point, keep calculation in the library, and test normal, invalid, and overflow cases. No path may silently panic for untrusted CLI input.

### File structure

```text
solutions/ch10/project/
├── Cargo.toml
├── Cargo.lock
├── README.md
└── crates/
    ├── rate-core/
    │   ├── Cargo.toml
    │   └── src/lib.rs
    └── rate-cli/
        ├── Cargo.toml
        └── src/main.rs
```

### File-by-file description

| File | Responsibility, required items, and exclusions |
|---|---|
| Cargo.toml | Workspace members, resolver, and shared edition/version/license; no application logic or external dependencies. |
| Cargo.lock | Reproducible resolution for this binary workspace; generated by Cargo and not manually edited. |
| README.md | Requirements, full tree, file responsibilities, build milestones, acceptance commands, and extensions. |
| crates/rate-core/Cargo.toml | Library metadata and strict-input feature; no CLI dependency. |
| crates/rate-core/src/lib.rs | BasisPoints, RateError, TryFrom<u16>, fee_minor(u64, BasisPoints) -> Result<u64, RateError>, and unit tests; no argument parsing or process termination. |
| crates/rate-cli/Cargo.toml | Binary metadata and local path dependency enabling strict-input; no registry dependency. |
| crates/rate-cli/src/main.rs | main() -> ExitCode and private argument parsing/orchestration; no duplicate fee arithmetic. |

### Step-by-step build guide

Follow the nine milestones in the project README: define the workspace, inherit metadata, validate the newtype, define typed errors, implement checked arithmetic, test the library, enable a feature from the CLI, parse arguments, and run the quality gate.

### Acceptance criteria

From the project root, cargo fmt --all -- --check, cargo clippy --workspace --all-targets -- -D warnings, and cargo test --workspace pass. Running cargo run -p rate-cli -- 20000 125 prints fee_minor=250; an invalid rate exits unsuccessfully.

### Stretch goals

1. Add currency selection without adding I/O to the library.
2. Add a batch-processing workspace member.
3. Add a feature-dependent validation rule and explicitly test feature combinations.

## Recap

- A module is a namespace; a crate is compiled as a unit; a package is managed by a manifest; a workspace groups packages.
- Libraries hold reusable behavior; binaries coordinate process input and output.
- Private modules with selected re-exports form a deliberate API.
- Workspace metadata and path dependencies coordinate related crates without erasing crate boundaries.
- Cargo features are compile-time, additive capabilities and need combination testing.
- Public paths, trait contracts, and feature defaults carry compatibility expectations.
- Lockfiles support reproducible applications; audit, deny, vendor, and publish commands solve distinct release tasks.

## Self-check quiz

1. What is the distinction between a crate and a package?
2. Why might a package contain both a library root and a binary root?
3. What does a public re-export change for downstream callers?
4. Why are Cargo features additive, and what mistake follows from treating them as exclusive modes?
5. Which command checks a package archive without publishing it?

<details>
<summary>Answers</summary>

1. A crate is a compilation unit; a package is the Cargo manifest and targets it describes.
2. The library exposes reusable behavior, while the binary provides an application entry point.
3. It re-exports a public item at a chosen path, allowing callers to use a curated API path.
4. Multiple dependency edges can request features of the same package, so Cargo unions them. Code must not assume another feature is absent merely because one was selected.
5. cargo publish --dry-run -p package-name.

</details>

## Further reading

- [The Rust Book: Packages and Crates](https://doc.rust-lang.org/book/ch07-01-packages-and-crates.html)
- [The Cargo Book: Workspaces](https://doc.rust-lang.org/cargo/reference/workspaces.html)
- [The Cargo Book: Features](https://doc.rust-lang.org/cargo/reference/features.html)
- [The Cargo Book: Publishing](https://doc.rust-lang.org/cargo/reference/publishing.html)
- [Cargo command reference](https://doc.rust-lang.org/cargo/commands/index.html)
- [Rust API Guidelines](https://rust-lang.github.io/api-guidelines/)
- [Rust Design Patterns](https://rust-unofficial.github.io/patterns/)
- [Standard library documentation](https://doc.rust-lang.org/std/)
- [docs.rs](https://docs.rs/)
