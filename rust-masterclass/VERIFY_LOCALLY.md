# Checks to rerun locally

The following checks were blocked or unavailable in the authoring environment. Run them from this repository root when registry, Docker, and PostgreSQL access are available. Do not claim a check passed unless its command exits successfully. Never print a database secret in logs.

## Registry and dependency metadata

```bash
curl -I --max-time 15 https://crates.io
cargo search serde --limit 1
cargo metadata --format-version 1 --all-features > /tmp/rust-masterclass-metadata.json
```

After choosing dependencies, inspect every resolved package’s `rust_version` field in Cargo metadata and its manifest. Only then establish the dependency-compatible MSRV. Test the proposed Rust 1.85 floor explicitly (Rust distribution access may also be needed):

```bash
rustup toolchain install 1.85.0 --profile minimal --component rustfmt --component clippy
cargo +1.85.0 --version
cargo +1.85.0 check --workspace --all-targets
cargo +1.85.0 test --workspace --all-targets
```

If a dependency requires a newer compiler, use that exact version and revise the documented floor. Also run the repo gates with the pinned local toolchain:

```bash
cargo fmt --all -- --check
cargo clippy --workspace --all-targets -- -D warnings
cargo test --workspace --all-targets
```

## Docker daemon and deployment checks

```bash
docker info
docker compose -f capstone/ledgerly/docker-compose.yml config
docker compose -f capstone/ledgerly/docker-compose.yml up --build -d
docker compose -f capstone/ledgerly/docker-compose.yml ps
docker compose -f capstone/ledgerly/docker-compose.yml logs --no-color --tail=200 api worker
docker compose -f capstone/ledgerly/docker-compose.yml down -v
```

The last command deletes compose volumes and local data; run it only when cleanup is intended. Review health checks, then query `/health`, `/ready`, and `/metrics` on the documented API port.

## PostgreSQL and SQLx checks

Install/start PostgreSQL using the OS-supported method, set `DATABASE_URL` without echoing its value, and use a disposable test database.

```bash
pg_isready
psql "$DATABASE_URL" -c 'SELECT version();'
cargo sqlx migrate run --source capstone/ledgerly/migrations
cargo sqlx prepare --workspace -- --all-targets
cargo test --workspace --all-targets -- --include-ignored
```

Use the documented migrations path if it differs. Review and commit generated `.sqlx` metadata. Ensure integration tests isolate or clean their data.

## Snippets and full repository checks

```bash
./scripts/check-snippets.sh
./scripts/verify.sh
cargo test --workspace --doc
```

Scripts will be added during chapter delivery. If a script is not present yet, record the check as pending.


## Additional checks for the continued chapters

These commands are intentionally not reported as passed here. Run them after restoring registry access and installing the named tools or services.

### Dependency resolution and MSRV audit

    cargo fetch --locked
    cargo tree --workspace
    find . -name Cargo.toml -not -path './target/*' -exec cargo metadata --manifest-path {} --format-version 1 \;

Inspect each selected dependency rust-version field, then set and verify the final MSRV with cargo +1.85 check --workspace or the audited minimum.

### Chapters 11–12

    cargo add proptest --dev
    cargo add criterion --dev
    cargo add insta --dev
    cargo install cargo-llvm-cov
    cargo llvm-cov --workspace --all-features
    cargo bench --workspace
    cargo insta test --workspace
    cargo test --test postgres_integration
    cargo test --test containerized_postgres
    cargo add rayon --dev
    cargo add loom --dev
    cargo test --workspace --all-features

### Chapters 13–22

From each chapter project directory, run its documented fmt, clippy, test, doctest, and sample commands after adding current dependency versions. At minimum:

    cargo fmt --all -- --check
    cargo clippy --all-targets -- -D warnings
    cargo test --workspace
    cargo test --doc

For SQLx work, set DATABASE_URL, run migrations, run cargo sqlx prepare --workspace --check, and execute PostgreSQL tests. For security and observability, run the configured audit, metrics, and trace exporters. For performance, install Criterion, cargo-flamegraph, perf or an equivalent profiler, tokio-console, and dhat as required.

### Ledgerly capstone

    cd capstone/ledgerly
    cargo fetch --locked
    sqlx migrate run
    cargo sqlx prepare --workspace --check
    docker compose up -d postgres nats
    cargo fmt --all -- --check
    cargo clippy --workspace --all-targets -- -D warnings
    cargo test --workspace
    DATABASE_URL=postgres://... cargo test --workspace --test postgres_integration
    docker compose up --build
    curl -f http://localhost:3000/health
    curl -f http://localhost:3000/ready

Also run the parallel-transfer concurrency test, domain and service coverage, cargo deny, cargo audit, OpenAPI validation, webhook SSRF tests, refresh-token replay tests, and reconciliation on-demand tests. Never mark a command complete when a required service or tool is unavailable.
