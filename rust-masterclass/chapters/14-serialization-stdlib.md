# Chapter 14 — Serialization and Standard Library Essentials

## Title and Overview

Production services cross boundaries constantly: JSON requests, CSV exports, TOML configuration, filesystem paths, environment variables, timestamps, and structured logs. Rust makes those boundaries explicit with typed deserialization, checked parsing, and Result-based I/O. This chapter builds a reporting CLI that validates data before aggregation and emits deterministic JSON.

The reference project uses serde 1.0.230, serde_json 1.0.157, csv 1.3.1, toml 0.9.5, clap 4.5.45, regex 1.12.3, time 0.3.36, and tracing 0.1.45. It passes local checks on Rust 1.100.1; the course-wide dependency MSRV remains unaudited.

## Learning Objectives

After this chapter you can...

- Define strict serde schemas with renames, defaults, and unknown-field rejection.
- Stream CSV records through BufReader without loading a file twice.
- Parse TOML configuration and validate semantic constraints separately from syntax.
- Build a typed clap command-line interface.
- Represent instants, offsets, and civil dates without silently using the machine timezone.
- Use regex for bounded validation and tracing events without corrupting machine-readable stdout.
- Explain why serialization is an input boundary rather than a convenience conversion.

## Concept 1 — Strict JSON schemas

A wire format is an API contract. serde derives the mechanical conversion, while attributes describe compatibility policy. Rename a field when the external name differs, default fields only when absence is safe, and use deny_unknown_fields when silently accepting typos would be dangerous.

```rust
use serde::{Deserialize, Serialize};

#[derive(Debug, Deserialize, Serialize)]
#[serde(deny_unknown_fields)]
struct Payment {
    #[serde(rename = "paymentId")]
    payment_id: String,
    amount_minor: i64,
    #[serde(default)]
    note: Option<String>,
}

fn main() -> Result<(), Box<dyn std::error::Error>> {
    let input = r#"{"paymentId":"pay-17","amount_minor":250}"#;
    let payment: Payment = serde_json::from_str(input)?;
    println!("{}", serde_json::to_string(&payment)?);
    Ok(())
}
```

Expected output:

```text
{"paymentId":"pay-17","amount_minor":250,"note":null}
```

Custom serde functions let the wire contract differ from the in-memory representation. Here minor units stay an i64 inside Rust but serialize as a JSON string; no floating-point value is involved.

```rust
use serde::{Deserialize, Deserializer, Serialize, Serializer, de::Error};

#[derive(Debug, Deserialize, Serialize)]
#[serde(deny_unknown_fields)]
struct Payment {
    #[serde(rename = "paymentId")]
    payment_id: String,
    #[serde(
        serialize_with = "minor_units::serialize",
        deserialize_with = "minor_units::deserialize"
    )]
    amount_minor: i64,
}

mod minor_units {
    use super::*;

    pub fn serialize<S>(value: &i64, serializer: S) -> Result<S::Ok, S::Error>
    where
        S: Serializer,
    {
        serializer.serialize_str(&value.to_string())
    }

    pub fn deserialize<'de, D>(deserializer: D) -> Result<i64, D::Error>
    where
        D: Deserializer<'de>,
    {
        let text = String::deserialize(deserializer)?;
        text.parse().map_err(D::Error::custom)
    }
}

fn main() -> Result<(), Box<dyn std::error::Error>> {
    let input = r#"{"paymentId":"pay-18","amount_minor":"250"}"#;
    let payment: Payment = serde_json::from_str(input)?;
    println!("{}", serde_json::to_string(&payment)?);
    Ok(())
}
```

Expected output:

```text
{"paymentId":"pay-18","amount_minor":"250"}
```

**Why Rust does it this way.** The type is the boundary: after deserialization, business code does not repeatedly inspect string keys. Unknown fields are a policy choice; strict APIs catch client mistakes early, while forward-compatible event consumers may intentionally allow them. A custom conversion still has to validate its input and return a useful error.

**Common mistakes.** Treating serde_json::Value as the domain model, making every field Option, accepting unknown fields by accident, and using a default that changes money semantics.

> **Idiomatic way:** deserialize into a transport type, validate it, then convert into a domain type with stronger invariants.

### Mid-chapter Task 1 — Reject an unknown payment field

- **Description:** Add an extra JSON property and observe the strict deserialization error.
- **Requirements:** Keep the error at the input boundary and do not print a successful payment.
- **Example input/output:** extra field debug=true → unknown-field error.
- **Hint:** The derive attribute controls the policy.
- **Difficulty:** Easy.
- **Reference solution:** [unknown_json.rs](../solutions/ch14/tasks/unknown_json.rs).

## Concept 2 — Stream files, do not concatenate paths

BufReader and BufWriter make sequential I/O explicit. CSV deserialization can yield one typed record at a time. Paths should be built with PathBuf, never by concatenating untrusted strings with a slash; environment variables must be parsed and validated before use.

```rust
use std::io::{BufReader, Cursor};

fn main() -> Result<(), Box<dyn std::error::Error>> {
    let input = b"order_id,amount_minor\nord-1,1250\nord-2,750\n";
    let reader = BufReader::new(Cursor::new(input));
    let mut csv = csv::Reader::from_reader(reader);
    let mut rows = 0_usize;
    let mut total = 0_i64;
    for record in csv.deserialize::<(String, i64)>() {
        let (_order_id, amount) = record?;
        total = total.checked_add(amount).ok_or("amount overflow")?;
        rows += 1;
    }
    println!("rows={rows} total_minor={total}");
    Ok(())
}
```

Expected output:

```text
rows=2 total_minor=2000
```

**Why Rust does it this way.** Ownership of each record ends after the loop iteration, so a large export need not create one giant intermediate string. Result propagation retains the exact I/O or parse failure.

**Common mistakes.** Calling read_to_string on unbounded input, assuming CSV columns are in a fixed order, ignoring UTF-8 errors, and trusting a path supplied by a customer.

> **Warning:** a path that is syntactically valid can still escape its intended directory. Resolve it against an allowed root and check the resulting path before opening it.

This example sends lines through BufWriter, persists them under a temporary path constructed with PathBuf, reads them through BufReader, and uses std::env for the portable temporary directory.

```rust
use std::{
    env, fs,
    io::{BufRead, BufReader, BufWriter, Write},
    path::PathBuf,
};

fn main() -> Result<(), Box<dyn std::error::Error>> {
    let mut writer = BufWriter::new(Vec::new());
    writeln!(writer, "order=ord-9")?;
    writeln!(writer, "amount_minor=500")?;
    let buffered = writer.into_inner()?;

    let report_path = PathBuf::from("reports").join("daily.txt");
    let temp_path = env::temp_dir().join(format!(
        "rust-masterclass-{}-report.txt",
        std::process::id()
    ));
    fs::write(&temp_path, &buffered)?;
    let file = fs::File::open(&temp_path)?;
    let reader = BufReader::new(file);
    let rows = reader.lines().collect::<Result<Vec<_>, _>>()?;
    fs::remove_file(temp_path)?;
    println!(
        "buffered_rows={} extension={} cwd_available={}",
        rows.len(),
        report_path
            .extension()
            .is_some_and(|extension| extension == "txt"),
        env::current_dir().is_ok()
    );
    Ok(())
}
```

Expected output:

```text
buffered_rows=2 extension=true cwd_available=true
```

> **Idiomatic way:** compose path components with PathBuf and put a BufReader around sequential input; preserve errors with their source.

### Mid-chapter Task 2 — Add a row limit

- **Description:** Stop after a configured maximum and report whether input was truncated.
- **Requirements:** Keep the limit separate from CSV parsing; test zero and one-row limits.
- **Example output:** max_rows=1 truncated=true rows=1.
- **Hint:** Count successfully deserialized rows, not physical lines.
- **Difficulty:** Medium.
- **Reference solution:** [row_limit.rs](../solutions/ch14/tasks/row_limit.rs).

## Concept 3 — Typed TOML configuration

Syntax validity is not semantic validity. A TOML document can parse while naming an unsupported currency or an impossible date. Parse into a struct, reject unknown fields for operator-facing configuration, then validate values.

```rust
use serde::Deserialize;

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct ReportConfig {
    currency: String,
    max_rows: usize,
    #[serde(default)]
    include_invalid: bool,
}

fn main() -> Result<(), Box<dyn std::error::Error>> {
    let config: ReportConfig =
        toml::from_str("currency = \"USD\"\nmax_rows = 100\ninclude_invalid = true\n")?;
    println!(
        "currency={} max_rows={} include_invalid={}",
        config.currency, config.max_rows, config.include_invalid
    );
    Ok(())
}
```

Expected output:

```text
currency=USD max_rows=100 include_invalid=true
```

**Why Rust does it this way.** Configuration errors fail at startup, before a service accepts requests. A typed config also provides one place to document defaults and required fields.

**Common mistakes.** Reading environment variables throughout the codebase, hiding parse errors behind defaults, logging secrets, and treating a timezone name as an instant.

> **Tip:** load and validate configuration once; pass an immutable config object to the components that need it.

> **Idiomatic way:** parse to a typed struct once, then run a separate validator that returns field-specific errors.

### Mid-chapter Task 3 — Make a configuration error actionable

- **Description:** Change report_date to an impossible date or remove currency, then report a field-specific error.
- **Requirements:** Preserve the source context and do not fall back to an unsafe default.
- **Example output:** invalid report_date rejected=true.
- **Hint:** Separate TOML syntax errors from domain validation errors.
- **Difficulty:** Medium.
- **Reference solution:** [config_validation.rs](../solutions/ch14/tasks/config_validation.rs).

## Concept 4 — CLI arguments and civil time

clap turns command-line syntax into a typed value. An instant is not a civil date, and a wall-clock time during a daylight-saving transition may be ambiguous or nonexistent. Parse an explicit offset from external data and store the instant; interpret a business date under a documented zone policy.

```rust
use clap::Parser;

#[derive(Debug, Parser)]
#[command(about = "Summarize a payment file")]
struct Args {
    #[arg(long)]
    input: String,
    #[arg(long, default_value_t = 1000)]
    max_rows: usize,
}

fn main() {
    let args = Args::parse_from(["report", "--input", "payments.csv", "--max-rows", "25"]);
    println!("input={} max_rows={}", args.input, args.max_rows);
}
```

Expected output:

```text
input=payments.csv max_rows=25
```

The time example compares the same wall-clock text with two offsets:

```rust
use time::{OffsetDateTime, format_description::well_known::Rfc3339};

fn main() -> Result<(), Box<dyn std::error::Error>> {
    let winter_edge = OffsetDateTime::parse("2026-10-25T01:30:00+01:00", &Rfc3339)?;
    let summer_edge = OffsetDateTime::parse("2026-10-25T01:30:00+02:00", &Rfc3339)?;
    println!(
        "same_wall_clock=true distinct_instants={}",
        winter_edge.unix_timestamp() != summer_edge.unix_timestamp()
    );
    Ok(())
}
```

Expected output:

```text
same_wall_clock=true distinct_instants=true
```

**Why Rust does it this way.** A timestamp with an offset contains enough information to identify an instant. A date alone does not. Rust's time types make that missing information visible at the parsing boundary.

**Common mistakes.** Calling now in business-logic tests, converting to local timezone implicitly, sorting timestamp strings with mixed offsets, and treating a date as midnight UTC without a policy.

> **Idiomatic way:** accept explicit-offset timestamps, store an instant, and apply a documented business-zone rule only when grouping by date.

### Mid-chapter Task 4 — Choose a DST policy

- **Description:** Write a one-page policy for a daily report when the business zone repeats an hour.
- **Requirements:** State the zone, input representation, ordering rule, and test dates.
- **Example output:** zone=America/New_York ordering=instant ambiguous=reject.
- **Hint:** Store the instant and retain the original offset for audit display.
- **Difficulty:** Hard.
- **Reference solution:** [dst_policy.md](../solutions/ch14/tasks/dst_policy.md).

## Concept 5 — Regex and tracing at the output boundary

Regex is useful for small lexical checks such as an email-shaped value, but it is not a complete email or address validator. Structured tracing events should go to a configured subscriber; machine-readable report output should remain on stdout while diagnostics go to stderr.

The project uses a bounded email pattern and counts invalid values rather than silently dropping rows. It emits one tracing event after the report is built. The default binary has no subscriber, so the JSON remains clean; an application can install a subscriber in main.

**Why Rust does it this way.** Validation policy is visible and testable. Separating logs from data output lets a shell pipeline consume JSON without parsing log prefixes.

**Common mistakes.** Compiling a regex per row, logging customer emails or tokens, relying on tracing macros without installing a subscriber, and mixing logs into stdout.

This example emits a tracing event, but no subscriber is installed; only the stable summary is written to stdout.

```rust
use regex::Regex;

fn main() -> Result<(), Box<dyn std::error::Error>> {
    let email_shape = Regex::new(r"^[^@\s]+@[^@\s]+\.[^@\s]+$")?;
    let addresses = ["alice@example.com", "missing-at-sign"];
    let invalid = addresses
        .iter()
        .filter(|value| !email_shape.is_match(value))
        .count();
    tracing::info!(
        rows = addresses.len(),
        invalid,
        "email shape check complete"
    );
    println!("invalid_email_rows={invalid}");
    Ok(())
}
```

Expected output:

```text
invalid_email_rows=1
```

> **Rust Proverb/Rule of Thumb:** parse once at the boundary, validate once at the boundary, and keep the interior working with types.

> **Why Rust does it this way.** Types and Result keep syntax, validation, I/O, and telemetry decisions visible instead of hiding them in string conversions.

> **Idiomatic way:** compile a bounded regex, treat it as a lexical screen, and log metadata without secrets.

## Chapter Project — JSON and CSV reporting CLI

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

## Recap

- Serialization attributes encode compatibility policy.
- Strict schemas catch typos at the boundary.
- BufReader and CSV iterators keep processing incremental.
- TOML syntax and semantic configuration validation are separate steps.
- A date, an offset, and an instant are different values.
- Regex is a lexical tool, not a complete domain validator.
- Keep logs off machine-readable stdout.
- Checked aggregation turns overflow into an explicit error.

## Self-check quiz

1. When should deny_unknown_fields be used?
2. Why is a CSV iterator safer for a large report than concatenating strings?
3. What is the difference between an instant and a civil date?
4. Why should a CLI keep tracing output off stdout when stdout is JSON?
5. What should happen when a report total overflows i64?

<details>
<summary>Answers</summary>

1. When silently accepting unknown input fields would hide client or operator mistakes.
2. It keeps ownership and memory proportional to the records being processed.
3. An instant identifies a point on the timeline; a civil date needs a zone/business policy to map to instants.
4. Consumers can parse stdout as JSON without log prefixes corrupting the document.
5. Return a typed error and preserve input for investigation; never wrap or panic.

</details>

## Further reading

- The Rust Book chapters on I/O, error handling, and command-line programs.
- Rust by Example: file I/O and serialization examples.
- The std documentation for BufReader, BufWriter, fs, Path, and env.
- The Cargo Book on features and lockfiles.
- serde, serde_json, csv, toml, clap, regex, time, and tracing documentation.
- Rust API Guidelines and Rust Design Patterns.
