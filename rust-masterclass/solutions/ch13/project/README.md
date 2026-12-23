# Async payment pipeline reference

The reference parses the full fixture before scheduling work, rejects malformed
records with line numbers, then runs a bounded producer/worker/sink pipeline.
It uses one worker to preserve order. Each output adds a synthetic one-minor-unit
fee with checked arithmetic; this is a scheduling exercise and does not represent
a real pricing rule. `fixtures/payments.txt` should produce three records.

Shutdown is a one-way watch signal. New rows stop at the admission boundary;
accepted rows drain for the configured grace period. A drain timeout aborts and
joins both tasks and returns an error with the accepted count. This reference
does not perform external writes, so it makes no claim that task cancellation
can undo side effects. See `docs/decisions.md` for details.

Run from this directory:

```bash
cargo fmt --all -- --check
cargo clippy --all-targets -- -D warnings
cargo test --all-targets
cargo test --doc
cargo run -- fixtures/payments.txt
```

Expected summary: `processed=3 rejected=0`. `elapsed_ms` is intentionally
variable and is written to stderr. The tested dependency lockfile is committed.
This subproject does not set the dependency-compatible MSRV for the course.
