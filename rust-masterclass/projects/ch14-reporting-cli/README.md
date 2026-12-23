# JSON and CSV reporting CLI

### Overview and learning goals

Build a CLI that reads orders from CSV, loads a TOML report configuration, validates currency, amount and timestamps, counts malformed email-shaped values, and prints deterministic JSON. The reference uses a library for policy and a thin binary for I/O and argument parsing.

### Functional requirements

1. Accept --input PATH and --config PATH arguments.
2. Require CSV headers order_id, customer_email, amount_minor, currency, and occurred_at; reject unknown or missing headers.
3. Parse positive minor units, one expected currency, and RFC3339 timestamps with explicit offsets.
4. Parse TOML containing currency and ISO calendar report_date; reject invalid values before processing.
5. Aggregate with checked addition and return an overflow error rather than panic.
6. Count invalid email-shaped values, but keep valid order rows in the report.
7. Print pretty JSON containing rows, total_minor, currency, business_day, and invalid_emails.
8. Keep diagnostics off stdout and never log credentials or full customer records.

### Non-functional requirements

Use typed errors with source context, deterministic fixtures, no floating-point money, and no implicit local timezone. The library must be testable without launching the CLI. cargo fmt, Clippy with warnings denied, unit/integration tests, and doc tests must pass.

### File structure

```text
solutions/ch14/project/
├── Cargo.toml
├── Cargo.lock
├── README.md
├── src/
│   ├── lib.rs
│   └── main.rs
├── tests/report.rs
├── fixtures/
│   ├── orders.csv
│   └── report.toml
└── docs/decisions.md
```

### File-by-file description

| File | Responsibility and required APIs | Must not contain |
|---|---|---|
| Cargo.toml | Pin serde, serde_json, csv, toml, clap, regex, time, and tracing versions; declare Rust 2024 and compiler floor. | Unreviewed full feature sets. |
| Cargo.lock | Cargo-generated binary dependency graph. | Hand-edited checksums. |
| README.md | Completed project usage, fixture invocation, and gate commands. | Hidden setup steps. |
| src/lib.rs | InputRow, Config, Report, ReportError; load_config(&str) -> Result<Config, ReportError>; parse_rows<R: Read>(R, &str) -> Result<Vec<InputRow>, ReportError>; build_report(&[InputRow], &Config) -> Result<Report, ReportError>; report_json(&Report) -> Result<String, ReportError>; read_input(&Path) -> Result<String, ReportError>. | CLI argument parsing or global logging setup. |
| src/main.rs | Args, file reads, library calls, and safe stdout output. | Duplicate validation or raw secrets. |
| tests/report.rs | Success, currency mismatch, and timestamp failure tests. | Private helper access. |
| fixtures/orders.csv | Synthetic deterministic order rows. | Real personal data. |
| fixtures/report.toml | A USD report date used by the sample command. | Credentials or deployment overrides. |
| docs/decisions.md | Date, validation, output, and regex policy. | Claims about untested timezones. |

### Step-by-step build guide

1. Define transport structs and error variants before choosing CLI output.
2. Add strict serde/TOML parsing and a semantic configuration validator.
3. Add CSV header validation and typed row parsing.
4. Parse RFC3339 timestamps and reject currency/amount violations.
5. Aggregate with checked_add; produce a serializable report.
6. Add clap arguments, then keep stdout JSON-only.
7. Add integration tests for valid data, mismatch, invalid timestamp, overflow, and unknown fields.
8. Run formatting, Clippy, tests, doc tests, and the fixture command.

### Acceptance criteria

From solutions/ch14/project, run:

```bash
cargo fmt --all -- --check
cargo clippy --all-targets --locked -- -D warnings
cargo test --all-targets --locked
cargo test --doc --locked
cargo run --locked -- --input fixtures/orders.csv --config fixtures/report.toml
```

The final JSON must contain rows=2, total_minor=2000, currency=USD, business_day=2026-12-22, and invalid_emails=0. Tests must prove a currency mismatch and invalid timestamp fail before aggregation.

### Stretch goals

- Add a --format csv output mode while keeping JSON as the default.
- Install a tracing subscriber that writes structured events to stderr.
- Add a property test for checked report totals and a fixture with quoted CSV fields.
