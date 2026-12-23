#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_root"

printf '%s\n' '== rustc =='
rustc --version
printf '%s\n' '== formatting =='
cargo fmt --all -- --check
printf '%s\n' '== clippy =='
cargo clippy --workspace --all-targets -- -D warnings
printf '%s\n' '== tests, including documentation tests =='
cargo test --workspace
printf '%s\n' '== snippet source checks =='
./scripts/check-snippets.sh
printf '%s\n' '== Chapter 10 nested workspace =='
cargo fmt --manifest-path solutions/ch10/project/Cargo.toml --all -- --check
cargo clippy --manifest-path solutions/ch10/project/Cargo.toml --workspace --all-targets -- -D warnings
cargo test --manifest-path solutions/ch10/project/Cargo.toml --workspace
printf '%s\n' '== Chapter 11 project workspace =='
cargo fmt --manifest-path solutions/ch11/project/Cargo.toml --all -- --check
cargo clippy --manifest-path solutions/ch11/project/Cargo.toml --all-targets -- -D warnings
cargo test --manifest-path solutions/ch11/project/Cargo.toml
printf '%s\n' '== Chapter 12 project =='
cargo fmt --manifest-path solutions/ch12/project/Cargo.toml --all -- --check
cargo clippy --manifest-path solutions/ch12/project/Cargo.toml --all-targets -- -D warnings
cargo test --manifest-path solutions/ch12/project/Cargo.toml
printf '%s\n' '== Chapter 13 pipeline project =='
cargo fmt --manifest-path solutions/ch13/project/Cargo.toml --all -- --check
cargo clippy --manifest-path solutions/ch13/project/Cargo.toml --all-targets --locked -- -D warnings
cargo test --manifest-path solutions/ch13/project/Cargo.toml --all-targets --locked
cargo test --manifest-path solutions/ch13/project/Cargo.toml --doc --locked
printf '%s\n' '== Chapter 13 std example workspace =='
cargo fmt --manifest-path solutions/ch13/examples/Cargo.toml --all -- --check
cargo clippy --manifest-path solutions/ch13/examples/Cargo.toml --all-targets --locked -- -D warnings
cargo test --manifest-path solutions/ch13/examples/Cargo.toml --all-targets --locked
printf '%s\n' '== Chapter 13 Tokio example workspace =='
cargo fmt --manifest-path solutions/ch13/examples/tokio/Cargo.toml --all -- --check
cargo clippy --manifest-path solutions/ch13/examples/tokio/Cargo.toml --all-targets --locked -- -D warnings
cargo test --manifest-path solutions/ch13/examples/tokio/Cargo.toml --all-targets --locked
printf '%s\n' '== Chapter 14 reporting project =='
cargo fmt --manifest-path solutions/ch14/project/Cargo.toml --all -- --check
cargo clippy --manifest-path solutions/ch14/project/Cargo.toml --all-targets --locked -- -D warnings
cargo test --manifest-path solutions/ch14/project/Cargo.toml --all-targets --locked
cargo test --manifest-path solutions/ch14/project/Cargo.toml --doc --locked
(cd solutions/ch14/project && cargo run --locked -- --input fixtures/orders.csv --config fixtures/report.toml)
printf '%s\n' '== Chapter 14 example workspace =='
cargo fmt --manifest-path solutions/ch14/examples/Cargo.toml --all -- --check
cargo clippy --manifest-path solutions/ch14/examples/Cargo.toml --all-targets --locked -- -D warnings
cargo test --manifest-path solutions/ch14/examples/Cargo.toml --all-targets --locked
cargo run --manifest-path solutions/ch14/examples/Cargo.toml --locked --example strict_json
cargo run --manifest-path solutions/ch14/examples/Cargo.toml --locked --example custom_minor_units
cargo run --manifest-path solutions/ch14/examples/Cargo.toml --locked --example stream_csv
cargo run --manifest-path solutions/ch14/examples/Cargo.toml --locked --example typed_config
cargo run --manifest-path solutions/ch14/examples/Cargo.toml --locked --example cli_args
cargo run --manifest-path solutions/ch14/examples/Cargo.toml --locked --example time_offsets
cargo run --manifest-path solutions/ch14/examples/Cargo.toml --locked --example io_paths
cargo run --manifest-path solutions/ch14/examples/Cargo.toml --locked --example regex_tracing
cargo run --manifest-path solutions/ch14/examples/Cargo.toml --locked --bin task_unknown_json
cargo run --manifest-path solutions/ch14/examples/Cargo.toml --locked --bin task_row_limit
cargo run --manifest-path solutions/ch14/project/Cargo.toml --locked --bin task_config_validation
printf '%s\n' '== Chapter 15 notes API project =='
cargo fmt --manifest-path solutions/ch15/project/Cargo.toml --all -- --check
cargo clippy --manifest-path solutions/ch15/project/Cargo.toml --all-targets --locked -- -D warnings
cargo test --manifest-path solutions/ch15/project/Cargo.toml --all-targets --locked
cargo test --manifest-path solutions/ch15/project/Cargo.toml --doc --locked
printf '%s\n' '== Chapter 15 HTTP examples =='
cargo fmt --manifest-path solutions/ch15/examples/Cargo.toml --all -- --check
cargo clippy --manifest-path solutions/ch15/examples/Cargo.toml --all-targets --locked -- -D warnings
cargo test --manifest-path solutions/ch15/examples/Cargo.toml --all-targets --locked
cargo run --manifest-path solutions/ch15/examples/Cargo.toml --locked --example routes_state
cargo run --manifest-path solutions/ch15/examples/Cargo.toml --locked --example json_validation
cargo run --manifest-path solutions/ch15/examples/Cargo.toml --locked --example api_errors
cargo run --manifest-path solutions/ch15/examples/Cargo.toml --locked --example middleware_limits
cargo run --manifest-path solutions/ch15/examples/Cargo.toml --locked --example openapi
cargo run --manifest-path solutions/ch15/examples/Cargo.toml --locked --bin task_validate_note
cargo run --manifest-path solutions/ch15/examples/Cargo.toml --locked --example reqwest_client
printf '%s\n' '== dependency-compatible MSRV =='
printf '%s\n' 'Not asserted for the whole course: selected dependency metadata has not been audited.'

