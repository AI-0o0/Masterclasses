# Iterator-based log analyzer

Analyze lines in `LEVEL message` format. The library uses an iterator pipeline to skip blanks, parse entries, count levels in deterministic order, and collect error messages.

From this directory, run `cargo fmt --check`, `cargo clippy --all-targets -- -D warnings`, and `cargo test`. Run `cargo run` for the sample report.

Expected output:

```text
ERROR=1
INFO=2
WARN=1
alerts=payment rejected
```
