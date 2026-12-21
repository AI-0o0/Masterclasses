# File-based expense tracker

This standard-library-only program reads UTF-8 rows of `description,minor_units`, validates each row, and prints a checked total. Amounts must be positive integer minor units; the sample does not use floating-point currency.

Run `cargo fmt --check`, `cargo clippy --all-targets -- -D warnings`, and `cargo test` from this directory. Then run `cargo run`.

Expected output:

```text
expense_count=3 total_minor=1825
```
