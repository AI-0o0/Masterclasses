# Reference: Cargo command choices

- Fast type feedback: `cargo check`; it is not a full test run.
- Compile: `cargo build`; optimized: `cargo build --release`.
- Execute: `cargo run`.
- Unit, integration, and doc tests: `cargo test`.
- Formatting gate: `cargo fmt --check`.
- Lint gate: `cargo clippy --all-targets -- -D warnings`; `--` passes the final option to Clippy.
- Generate docs: `cargo doc --no-deps` or `cargo doc --open` with a GUI.

