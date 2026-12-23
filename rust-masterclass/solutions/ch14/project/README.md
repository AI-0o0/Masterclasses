# JSON and CSV reporting CLI reference

This reference reads a strict CSV schema, validates currency/amount/timestamp fields, loads a TOML configuration, counts invalid emails with a regex, and prints deterministic JSON. It uses `clap` for CLI parsing and `tracing::info!` for a structured event; no subscriber is installed so normal stdout remains machine-readable.

Run from this directory:

```bash
cargo fmt --all -- --check
cargo clippy --all-targets --locked -- -D warnings
cargo test --all-targets --locked
cargo test --doc --locked
cargo run --locked -- --input fixtures/orders.csv --config fixtures/report.toml
```

Expected JSON contains `"rows": 2`, `"total_minor": 2000`, `"currency": "USD"`, and `"invalid_emails": 0`.
