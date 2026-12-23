# Chapter 16 reference — Persistent notes API

This SQLx repository provides tenant-scoped create/read/update operations, a PostgreSQL migration, bounded pool startup, and optimistic version checks.

## Run

Set `DATABASE_URL` to a disposable PostgreSQL database, then run `cargo run`. It applies the embedded migration and prints `persistent-notes database=migrated pool_max=8`.

Run `cargo fmt --check`, `cargo clippy --all-targets -- -D warnings`, and `cargo test`. The current tests cover title validation without a database; PostgreSQL integration behavior requires a configured server.
