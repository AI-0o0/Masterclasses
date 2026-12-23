# Rust Masterclass

A practice-first course for programmers learning Rust and building toward production-style backend work. It starts with the language and ownership, then moves through testing, concurrency, async services, data, security, operations, and the Ledgerly fintech capstone. See [PROGRESS.md](PROGRESS.md) for what is written and verified.

## Prerequisites and environment

You should understand variables, loops, functions, and basic command-line use. Install Rust with rustup, then use Chapter 00 to check rustc, Cargo, rustfmt, and Clippy. The approved edition is **Rust 2024**. This checkout is **tested on Rust 1.100.1**. A dependency-compatible MSRV is not claimed yet; inspect resolved dependency `rust-version` metadata before setting one.

The initial sandbox could not resolve crates.io; approved Cargo access later fetched dependencies, and Chapters 14–15 have dependency-backed checks. Docker daemon access and PostgreSQL tools remain unavailable. Chapters 16–23 are currently incomplete drafts. See [VERIFY_LOCALLY.md](VERIFY_LOCALLY.md) for exact commands to rerun blocked checks.

## How to study

Read chapters in order, run every example, complete mid-chapter tasks before reading their references, and build each project from its specification. Draw ownership and borrowing relationships; interpret compiler messages instead of adding `.clone()` until an error disappears. A skipped check is not a passing check.

## Roadmap and estimated hours

Estimates include reading, tasks, and projects. Chapters 00–15 have verified teaching/reference work. Chapters 16–22 are incomplete drafts and Ledgerly remains unimplemented; see `PROGRESS.md` for the handoff.

| # | Chapter | Hours | Project |
|---:|---|---:|---|
| 00 | Setup and Tooling | 4–6 | Toolchain report CLI |
| 01 | Language Basics | 6–8 | Unit converter CLI |
| 02 | Functions and Modules Basics | 7–9 | Pricing and tax calculator |
| 03 | Ownership, Borrowing and Lifetimes I | 12–16 | Word-frequency counter |
| 04 | Structs, Enums and Pattern Matching | 8–10 | Inventory manager |
| 05 | Collections and Strings | 8–10 | Transaction categorizer |
| 06 | Traits and Generics | 10–12 | Shape/payment strategy library |
| 07 | Error Handling | 8–10 | File expense tracker |
| 08 | Iterators and Closures in Depth | 8–10 | Log analyzer |
| 09 | Smart Pointers and Interior Mutability | 8–10 | Shared filesystem tree |
| 10 | Cargo Workspaces, Crates and Project Layout | 6–8 | Multi-crate library and CLI |
| 11 | Testing | 10–14 | Currency parsing and rounding library |
| 12 | Concurrency Foundations | 10–14 | Local-fixture URL checker |
| 13 | Async Rust and Tokio | 12–16 | Backpressured async pipeline |
| 14 | Serialization and Standard Library Essentials | 10–12 | JSON/CSV reporting CLI |
| 15 | Building HTTP Services | 12–16 | Notes REST API |
| 16 | Databases | 12–16 | Persistent notes API |
| 17 | Configuration, Logging and Observability | 8–12 | Observable persistent API |
| 18 | Security and Authentication | 12–16 | Authentication service |
| 19 | Design Patterns and Architecture in Rust | 10–14 | Hexagonal service refactor |
| 20 | Unsafe, FFI and Macros | 8–10 | Safe FFI wrapper |
| 21 | Performance and Debugging | 10–12 | Optimized report service |
| 22 | Shipping Rust | 8–12 | Containerized service with CI |
| 23 | Ledgerly Capstone | 80–120 | Enterprise fintech backend |

## Skills checklist

A learner who completes and verifies the course should be able to:

- Read idiomatic Rust, use compiler and Clippy diagnostics, and explain ownership, borrowing, lifetimes, moves, and trait bounds.
- Model domain invariants with structs, enums, newtypes, checked arithmetic, and explicit errors.
- Organize tested libraries and binaries, use Cargo workspaces, and design APIs clear about ownership and failure.
- Write unit, integration, property, and database-backed tests without treating skipped checks as passes.
- Build bounded multithreaded and Tokio services with cancellation, timeouts, graceful shutdown, and safe synchronization.
- Implement HTTP and PostgreSQL APIs with tenant isolation, transactions, migrations, observability, and security controls.
- Diagnose performance and operational issues, package non-root containers, and maintain CI and release checks.
- Explain Ledgerly invariants, idempotency, outbox, reconciliation, and failure modes.

## Repository map

- `chapters/`: lessons.
- `projects/`: learner project specifications and starter workspaces.
- `solutions/`: runnable examples, task references, and project references.
- `capstone/ledgerly/`: final backend.
- `COURSE_PLAN.md`: curriculum and delivery checklist; `PROGRESS.md`: resumable handoff.
- `scripts/verify.sh` and `scripts/check-snippets.sh`: repository checks when available.

## Verification status

Do not infer completion from the roadmap. The progress log records checks actually run. Registry-, Docker-, and PostgreSQL-dependent work remains unverified until checked in an environment with those services.
