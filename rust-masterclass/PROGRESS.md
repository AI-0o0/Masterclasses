# Rust Masterclass progress

## Current state

Chapters 00–15 have verified teaching/reference work on Rust 1.100.1. Chapters 14 and 15 project/example work was additionally tested on Rust 1.85.0. Chapter 15 is complete. Chapters 17–22 remain incomplete drafts and Ledgerly is scaffolding rather than an implementation. Chapter 16 has verified local code and lesson work; PostgreSQL-backed integration remains unverified.

## Environment check (2026-12-22)

- `rustc --version`: `rustc 1.100.1 (20ddd0171 2026-11-25)`.
- `cargo --version`: `cargo 1.100.1 (3acc79c0c 2026-11-05)`.
- `rustup toolchain list`: stable 1.100.1 active/default.
- rustfmt 1.11.0-stable; Clippy 0.1.100.
- Docker CLI 29.10.1; daemon access denied at `/var/run/docker.sock`.
- PostgreSQL: `pg_isready` and `postgres` absent from PATH; no `DATABASE_URL` connection tested.

## Decisions

- Edition 2024, approved. Rust 1.85 is the requested language floor, but do not claim dependency-compatible MSRV until crate `rust-version` metadata is inspected. README says “tested on Rust 1.100.1” meanwhile.
- Chapter 02 teaches basic closures only; `Fn`, `FnMut`, and `FnOnce` belong in Chapter 08.
- Chapter 09 project is a filesystem tree using `Rc<RefCell<_>>` and `Weak` parent links.
- Fixed Ledgerly decisions are recorded in `COURSE_PLAN.md`.

## Open issues

- Continue auditing dependency `rust-version` fields before making a course-wide MSRV claim.
- Docker permission blocks daemon-backed checks.
- PostgreSQL binaries/readiness tooling are absent and server reachability could not be tested.

## Chapter log

| Chapter | State | Verification |
|---|---|---|
| 00 Setup and Tooling | Written | `./scripts/verify.sh` passed on Rust 1.100.1; snippet mirror check passed; project tests passed (2 integration tests). MSRV not asserted. |
| 01 Language Basics | Written | `./scripts/verify.sh` passed on Rust 1.100.1; snippet mirror check passed; project and doc tests passed. All examples and project sample commands run; debug/release overflow behavior observed. |
| 02 Functions and Modules Basics | Written | `./scripts/verify.sh` passed; snippet mirror check passed; 5 project tests plus task/example runs passed. MSRV not asserted. |
| 03 Ownership, Borrowing and Lifetimes I | Written | `./scripts/verify.sh` passed on Rust 1.100.1 (fmt, Clippy, workspace tests/doc tests, source-mirror check); all five examples, three task binaries, and project sample command ran with documented output. MSRV not asserted. |
| 04 Structs, Enums and Pattern Matching | Written | `./scripts/verify.sh` passed on Rust 1.100.1 (fmt, Clippy, workspace tests/doc tests, source-mirror check); all four examples, three task binaries, and inventory demo ran with documented output. Three inventory integration tests passed. MSRV not asserted. |
| 05 Collections and Strings | Written | `./scripts/verify.sh` passed on Rust 1.100.1 (fmt, Clippy, workspace tests/doc tests, source-mirror check); all three examples and transaction-categorizer sample ran with documented output. Three project integration tests passed, including category and grand-total overflow. MSRV not asserted. |
| 06 Traits and Generics | Written | `./scripts/verify.sh` passed on Rust 1.100.1 (fmt, Clippy, workspace tests/doc tests, source-mirror check); all four examples, three tasks, and payment-strategy project sample ran with documented output. Three project integration tests passed. MSRV not asserted. |
| 07 Error Handling | Written | `./scripts/verify.sh` passed on Rust 1.100.1, including fmt, Clippy, workspace tests/doc tests, and source-mirror check. Three standard-library examples, task context/unwrap demos, and expense project sample ran; four project tests passed. thiserror/anyhow `.rs.txt` examples are written, unverified because crates.io is unreachable. MSRV not asserted. |
| 08 Iterators and Closures in Depth | Written | `./scripts/verify.sh` passed on Rust 1.100.1 (fmt, Clippy, workspace tests/doc tests, source-mirror check); all four examples, three task binaries, and log-analyzer sample ran with documented output. Three project integration tests passed. MSRV not asserted. |
| 09 Smart Pointers and Interior Mutability | Written | `./scripts/verify.sh` passed on Rust 1.100.1 (fmt, Clippy, workspace tests/doc tests, source-mirror check); all three examples, three tasks, and filesystem-tree sample ran with documented output. Three project integration tests passed. MSRV not asserted. |

| 11 Testing | Written | Root fmt/Clippy/tests/doc tests and snippet mirrors pass. Four project integration tests and one project doctest pass; all five runnable example/task invocations match output. Proptest, Criterion, insta, llvm-cov, testcontainers, and real-Postgres checks remain written, unverified in this environment. |
| 12 Concurrency Foundations | Written | Root fmt/Clippy/tests/doc tests and snippet mirrors pass. Three project unit tests, one integration test, and all seven example/task/project commands pass; the poison task intentionally emits its captured panic message before recovery. Rayon and loom remain written, unverified in this environment. |
## Local verification handoff

See [`VERIFY_LOCALLY.md`](VERIFY_LOCALLY.md) for registry, compiler-floor, Docker, PostgreSQL, SQLx, and repository-gate commands. Never mark blocked checks passed.

| 10 Cargo Workspaces, Crates, and Project Layout | Written | Root workspace fmt/Clippy/tests/doc tests passed; source mirrors verified. Nested project workspace fmt/Clippy/tests passed (3 unit tests); all 8 chapter/task/project invocations produced documented output. Dependency-compatible MSRV not asserted. |

| 13 | Written | Async teaching, examples, project, reference solutions, captured compiler error, and source mirrors checked on Rust 1.100.1. Project and example lockfiles committed; eight integration tests and one timeout unit test pass. Whole-course MSRV not asserted. |
| 14 Serialization and Standard Library Essentials | Written and verified | Repository `./scripts/verify.sh` passed on Rust 1.100.1: root fmt/Clippy/tests/doc tests, chapters 10–14 gates, all sample commands, and source mirrors. Chapter 14 project passed 6 integration tests plus 1 doctest; row-limit task passed 2 tests. Chapter 14 project and examples passed all-target tests on Rust 1.85.0. Dependency MSRV is not declared course-wide. |
| 15 Building HTTP Services | Complete | Project and example fmt/Clippy/tests/doc tests passed on Rust 1.100.1 and 1.85.0. Five API integration tests and two task tests passed; all six examples plus task produced documented output. Reqwest loopback example passed with elevated networking permission. Source mirrors pass. |
| 16 Databases with SQLx and PostgreSQL | Written; verified locally | Rust 1.100.1: fmt check, Clippy with warnings denied, all-target tests/doc tests, five example runs, and snippet mirrors passed. Both project tests passed against PostgreSQL 16 in a disposable local container, including migration, CRUD, tenant isolation, and stale-version conflict. |
| 17–23 | Draft/incomplete | Continue in order. These chapters need full teaching content, runnable mirrors, project implementations and verification. Ledgerly is not implemented. |
| 16 Databases with SQLx and PostgreSQL | Written; local checks pass | SQLx 0.8.6 examples/project compile on Rust 1.100.1; fmt, Clippy, tests/doc tests pass and snippet mirrors verified. PostgreSQL-backed integration and migration execution remain written, unverified because no PostgreSQL server is available. |
| 17 Configuration, Logging, and Observability | Written; locally verified | Detailed lesson, four source-mirrored examples, three task references, project policy reference, and two tests. Rust 1.100.1 fmt, Clippy with warnings denied, all-target tests, doc tests, four example runs, project startup, and source mirrors passed. No external collector or running persistent HTTP service is part of this policy reference. |
