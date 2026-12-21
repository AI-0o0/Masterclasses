# Local-fixture URL checker

## Overview and learning goals

Build a bounded set of OS-thread workers that classify URL paths using local fixtures. No network request is made. Learn ownership transfer into threads, Arc and Mutex, channels, deterministic result ordering, and concurrency tests.

## Functional requirements

1. Read URL paths and available-path fixtures from checked-in files.
2. Process work on no more than the requested number of worker threads.
3. Return one result per input path and preserve original input order.
4. Report a zero worker limit as an error.
5. Print a total checked count and available count.

## Non-functional requirements

- Use only the standard library.
- Never hold the job-queue mutex while classifying a path or sending a result.
- Return worker failures rather than silently losing records.
- Make output deterministic even though workers complete in nondeterministic order.
- Tests must not require network access or Docker.

## File structure

`````text
project/
├── Cargo.toml
├── Cargo.lock
├── README.md
├── fixtures/
│   ├── available.txt
│   └── urls.txt
├── src/
│   ├── lib.rs
│   └── main.rs
└── tests/
    └── checks.rs
`````

## File-by-file description

| File | Responsibility and signatures | Must not contain |
|---|---|---|
| Cargo.toml | Defines one library and one binary package. | Third-party runtime dependencies. |
| Cargo.lock | Generated lockfile for the binary package. | Manual resolution changes. |
| README.md | Requirements, tree, responsibilities, milestones, checks, and stretch goals. | Duplicate checker implementation. |
| fixtures/available.txt | Newline-separated paths classified as available. | Secrets or production URLs. |
| fixtures/urls.txt | Newline-separated paths to check. | Runtime-generated state. |
| src/lib.rs | CheckStatus, CheckRecord, CheckError, and check_fixture_urls(&[String], &[String], usize) -> Result<Vec<CheckRecord>, CheckError>; includes unit tests. | HTTP clients or locks held during work. |
| src/main.rs | Loads embedded fixtures, calls the library, and prints a summary. | Queue synchronization or policy. |
| tests/checks.rs | Integration test for public behavior. | Private access or real networking. |

## Step-by-step build guide

1. Define result and error types.
2. Build an indexed queue behind Arc and Mutex.
3. Start at most min(worker_limit, jobs) workers.
4. Pop under the lock, classify outside it, and send indexed results.
5. Join workers, detect missing results, and sort by index.
6. Add unit and integration tests, then run the quality gate.

## Acceptance criteria

Run cargo fmt --all -- --check, cargo clippy --all-targets -- -D warnings, cargo test, and cargo run. The CLI prints checked=3 available=2. Three library unit tests and one integration test pass.

## Stretch goals

- Add cancellation with an AtomicBool and document its ordering.
- Add a bounded producer channel instead of a shared queue.
- Compare with Rayon after registry access is restored.
