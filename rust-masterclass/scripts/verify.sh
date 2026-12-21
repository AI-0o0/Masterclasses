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
printf '%s\n' '== dependency-compatible MSRV =='
printf '%s\n' 'Not asserted: dependency rust-version fields are not yet inspectable because crates.io is unreachable.'

