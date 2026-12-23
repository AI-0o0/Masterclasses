# Chapter 13 project — Backpressured async pipeline

Build a Tokio producer/worker/sink pipeline for synthetic payment events. The
queue must be bounded and shutdown must stop admission and drain accepted work
within a deadline. Start from an empty package and use this complete project
contract; compare your work with `solutions/ch13/project/` only after attempting
the milestones.

## Goals and requirements

1. Read newline-delimited `payment_id,amount_minor` records from a fixture.
2. Reject malformed, zero-ID, and nonpositive-amount records with a typed error
   that carries the one-based source line. Validate before starting tasks.
3. Reject zero queue capacity and zero drain grace before starting work.
4. Use a bounded producer-to-worker channel and a bounded worker-to-sink channel.
5. Preserve stable source order in the final report.
6. Add one synthetic minor unit with checked arithmetic and report overflow.
7. Stop admitting records after shutdown, drain accepted rows for a finite grace
   period, and return an explicit timeout error if the drain fails.
8. Expose a library API and test it with local fixtures, including malformed
   input, overflow, closure, and shutdown cases.

Keep queue capacity finite; propagate task failures; do not use `unwrap` on input
or task results; do not log payment secrets. This exercise has no external writes.

## File tree

```text
async-payment-pipeline/
├── Cargo.toml
├── Cargo.lock
├── README.md
├── src/
│   ├── lib.rs
│   └── main.rs
├── tests/
│   └── pipeline.rs
├── fixtures/
│   └── payments.txt
└── docs/
    └── decisions.md
```

## File responsibilities

| File | Responsibility and APIs | Must not contain |
|---|---|---|
| `Cargo.toml` | Package metadata, Rust 2024, declared floor, and minimal Tokio runtime, macro, sync, time, signal features. | Unreviewed `full` feature. |
| `Cargo.lock` | Cargo-resolved binary dependency graph. | Guessed versions or checksums. |
| `README.md` | This project contract and run commands. | Passing claims without evidence. |
| `src/lib.rs` | `PipelineConfig`, `Receipt`, `PipelineReport`, `PipelineError`, parser, and `pub async fn process_lines(...)`. | CLI parsing or global runtime setup. |
| `src/main.rs` | Load fixture, request shutdown, invoke library, print summary. | Duplicate parser or worker rules. |
| `tests/pipeline.rs` | Integration tests for order, validation, resource bounds, and shutdown. | Access to private helpers. |
| `fixtures/payments.txt` | Three synthetic payment rows. | Customer or credential data. |
| `docs/decisions.md` | Queue capacity, accepted-work boundary, timeout and cancellation decisions. | Unmeasured throughput claims. |

## Milestones

1. Define public config/report types and typed errors.
2. Parse and validate all rows before creating tasks.
3. Implement a single bounded worker and stable output ordering.
4. Propagate worker and join failures without `unwrap`.
5. Add a one-way shutdown signal and drain deadline.
6. Test zero capacity, zero grace, malformed rows, overflow, ordering, and
   shutdown. Review each await for cancellation and resource ownership.

## Acceptance

From this directory, run `cargo fmt --all -- --check`,
`cargo clippy --all-targets -- -D warnings`, `cargo test --all-targets`,
`cargo test --doc`, and `cargo run -- fixtures/payments.txt`. The command should
print `processed=3 rejected=0`; tests must verify precise failure lines and
that shutdown never reports unaccepted work as completed.

Optional extensions: a fixed set of workers using `JoinSet`; an idempotent
retryable sink with backoff; tracing metrics for queue wait and processing time.
