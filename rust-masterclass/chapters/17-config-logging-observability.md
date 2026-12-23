# Chapter 17 — Configuration, Logging, and Observability

## Title and Overview

A service needs safe startup configuration, useful evidence when requests fail, and signals that tell operators whether it can accept work. This chapter builds those foundations with typed configuration and `tracing`. It distinguishes logs, metrics, and traces; explains request IDs, readiness, cardinality, and secret handling; and gives a small policy project that can be tested without production infrastructure.

## Learning Objectives

After this chapter you can...

- Parse environment variables once into validated, typed configuration.
- Explain why startup should fail fast while redacting secret values.
- Emit structured tracing events inside request spans.
- Propagate request context across asynchronous work.
- Distinguish liveness from readiness and bound dependency probes.
- Design metric labels with bounded cardinality.
- Connect logs, metrics, and traces without treating them as interchangeable.

## Configuration is an input boundary

Environment variables are strings supplied by the deployment environment. Treat them as untrusted input: parse them once, validate ranges and schemes, and pass a typed configuration value inward. Do not repeatedly read the environment from handlers; that makes behavior depend on ambient mutable process state and scatters validation.

```rust
use std::{env, num::NonZeroU16};

#[derive(Debug, Eq, PartialEq)]
struct Config {
    port: NonZeroU16,
    database_url: String,
    log_filter: String,
}

impl Config {
    fn from_lookup(mut get: impl FnMut(&str) -> Option<String>) -> Result<Self, String> {
        let port_text = get("APP_PORT").unwrap_or_else(|| "8080".into());
        let port = port_text
            .parse::<NonZeroU16>()
            .map_err(|_| "APP_PORT must be an integer from 1 to 65535".to_owned())?;
        let database_url =
            get("DATABASE_URL").ok_or_else(|| "DATABASE_URL is required".to_owned())?;
        if !(database_url.starts_with("postgres://") || database_url.starts_with("postgresql://")) {
            return Err("DATABASE_URL must use the postgres scheme".into());
        }
        Ok(Self {
            port,
            database_url,
            log_filter: get("RUST_LOG").unwrap_or_else(|| "info".into()),
        })
    }
}

fn main() {
    let config = Config::from_lookup(|key| env::var(key).ok()).unwrap_or_else(|error| {
        eprintln!("configuration error: {error}");
        std::process::exit(2);
    });
    println!(
        "port={} log_filter={} database_url=redacted",
        config.port, config.log_filter
    );
}
```

Expected output: `address=127.0.0.1:3000 pool_size=12`.

**Why Rust does it this way.** Parsing converts weakly typed external strings into values whose types express valid states. `NonZeroU16` makes a zero-sized pool impossible after validation.

**Common mistakes.** Calling `env::var` throughout the application, silently replacing invalid values with defaults, or including the full database URL in an error.

**Idiomatic way.** Build one `Config` during startup, return a typed error that identifies the setting but not its value, and stop startup when required configuration is invalid. Defaults should be deliberate and documented.

### Mid-chapter Task 1 — Validate a setting

- **Description:** Add a maximum request timeout setting with a default and a safe range.
- **Requirements:** Reject zero, malformed input, and values over 60 seconds; do not echo the supplied value in errors.
- **Example output:** `timeout_seconds=10`.
- **Hint:** Parse into an integer first, then check the range.
- **Difficulty:** Easy.
- **Reference:** [configuration validation](../solutions/ch17/tasks/config_validation.rs).

## Structured events and spans

A log line is most useful when fields are structured. `tracing` events carry named values, and spans describe an operation over time. A server can create a request span at the HTTP boundary with a request ID, method, and route template, then instrument the handler future so events across `.await` points remain associated with the request.

```rust
use tracing::{info, info_span};
use tracing_subscriber::EnvFilter;

fn main() {
    tracing_subscriber::fmt()
        .with_env_filter(EnvFilter::new("info"))
        .with_target(false)
        .without_time()
        .init();
    let span = info_span!(
        "http.request",
        request_id = "req-7f3a",
        method = "GET",
        route = "/v1/notes/{id}"
    );
    let _entered = span.enter();
    info!(status = 200_u16, elapsed_ms = 4_u64, "request completed");
}
```

Expected output includes a `http.request` span with `request_id="req-7f3a"`, `route="/v1/notes/{id}"`, and an event containing `status=200`.

**Why Rust does it this way.** Instrumented futures preserve context as work is polled. The span models the lifetime of the operation rather than relying on thread-local assumptions that fail when async tasks move between threads.

**Common mistakes.** Logging whole request bodies, credentials, tokens, or raw database errors; using `println!` for production events; and recording an ID without attaching it to downstream work.

**Idiomatic way.** Use `#[tracing::instrument(skip(state, secret))]` or explicit spans, skip sensitive arguments, record stable fields, and classify errors at the boundary. Add a request ID to responses and logs, but do not mistake a request ID for a distributed trace ID.

> **Tip:** log a failure once at the layer that can add useful context. Re-logging the same error at every layer creates noise.

### Mid-chapter Task 2 — Propagate request context

- **Description:** Design spans for a request that calls a repository and then queues a notification.
- **Requirements:** Carry a request ID and trace context, record outcome and duration, and exclude credentials and message contents.
- **Example output:** `request_id=req-7f3a operation=save_note outcome=ok`.
- **Hint:** Create the request span at the outer boundary and instrument child operations.
- **Difficulty:** Medium.
- **Reference:** [request context review](../solutions/ch17/tasks/request_context.md).

## Metrics: useful counts with bounded labels

Metrics summarize behavior over time. Counters count events, gauges represent current values, and histograms record distributions such as latency. Labels create separate time series. A user ID, raw URL, or error string can create a new series for every request, exhausting memory and making dashboards expensive.

```rust
use std::collections::BTreeSet;

fn main() {
    let routes = [
        "/v1/notes/{id}",
        "/v1/notes/{id}",
        "/health",
        "/v1/notes/{id}",
    ];
    let route_labels: BTreeSet<_> = routes.into_iter().collect();
    println!(
        "requests_total=4 route_label_values={} user_id_label=forbidden",
        route_labels.len()
    );
}
```

Expected output: `route_label_values=2 raw_path_label=unsafe`.

**Why Rust does it this way.** Metric labels are ordinary strings at runtime, so the application must enforce a finite vocabulary. Types and normalization functions can make that policy explicit.

**Common mistakes.** Using customer IDs, request IDs, full paths, or exception messages as labels; reporting only averages; and assuming a metric explains why a request failed.

**Idiomatic way.** Label by route template, method, status class, and a small outcome enum. Use histograms for latency and inspect percentiles. Put high-detail values in access-controlled logs or traces instead.

### Mid-chapter Task 3 — Review cardinality

- **Description:** Review labels `route`, `customer_id`, `status`, and `error_message`.
- **Requirements:** Keep a bounded label set and move useful per-request detail to structured logs.
- **Example output:** `metric_labels=route,status_class customer_id=log_only`.
- **Hint:** Ask whether the number of possible values has a known upper bound.
- **Difficulty:** Medium.
- **Reference:** [cardinality review](../solutions/ch17/tasks/cardinality_review.md).

## Health, readiness, and dependency checks

Liveness answers “should the process be restarted?” It should usually be cheap and independent of dependencies. Readiness answers “should this instance receive traffic?” It may check the database and broker, but each probe needs a short timeout. A failed dependency should make readiness fail without making the process appear dead; otherwise an orchestrator can restart every instance during a shared outage.

**Why Rust does it this way.** Explicit health policy is easy to test as a pure function, while adapters perform bounded I/O and translate results to HTTP status codes.

**Common mistakes.** Returning success from readiness without checking required dependencies, running expensive deep diagnostics on every probe, or exposing secret-bearing error details publicly.

**Idiomatic way.** Keep `/health` process-local. Make `/ready` check only dependencies needed to serve requests, use timeouts and connection pooling, and return a small safe response. Metrics scraping should also have bounded work.

> **Warning:** readiness probes can amplify an outage. Cache briefly where appropriate and set realistic probe intervals and timeouts.

## Putting the signals together

Logs record discrete events, metrics show aggregate trends, and traces explain the path of an individual operation across services. A useful incident workflow starts with an alerting metric, narrows the time and route, then follows a trace or request ID into structured events. OpenTelemetry can export trace context and spans to a collector; it is an instrumentation/export path, not a substitute for choosing good fields or protecting sensitive data.

## Chapter Project — Observable persistent API

### Overview and learning goals

Extend the Chapter 16 service's startup and operational policy. The reference implements typed configuration, bounded pool settings, route normalization, readiness policy, and structured startup logging. The learner project should attach these policies to the HTTP and database service from Chapter 16.

### Functional requirements

1. Parse bind address, database URL, pool size, log filter, and request timeout at startup.
2. Reject malformed settings and redact secrets from all diagnostics.
3. Emit a structured startup event and a request span containing request ID, method, route template, status, and elapsed time.
4. Expose liveness and readiness endpoints; readiness must check required dependencies with bounded timeouts.
5. Export request count and latency metrics using bounded labels.
6. Document how trace context is propagated to background work and external services.

### Non-functional requirements

Use one configuration parse at startup, structured tracing, bounded metric cardinality, safe public health output, and tests for invalid config and unavailable dependencies. Never put credentials, user IDs, raw paths, or request bodies in metric labels.

### File structure

```text
solutions/ch17/project/
├── Cargo.toml
├── Cargo.lock
├── README.md
├── src/lib.rs
├── src/main.rs
├── src/config.rs
├── src/health.rs
├── src/telemetry.rs
├── tests/policy.rs
└── docs/decisions.md
```

### File-by-file description

| File | Responsibility and expected API | Must not contain |
|---|---|---|
| `Cargo.toml` | Dependencies, edition, Rust version, and targets. | Unused telemetry exporters. |
| `Cargo.lock` | Reproducible binary dependency versions. | Hand-edited resolution data. |
| `README.md` | Run instructions and accepted behavior. | Claims for checks not run. |
| `src/lib.rs` | Public `Config`, `parse_config`, `readiness`, and route normalization policy. | HTTP server startup or secret output. |
| `src/main.rs` | Parse environment, initialize tracing, and wire the application. | Domain policy duplication. |
| `src/config.rs` | Configuration parsing and validation (may be re-exported from `lib.rs`). | Logging raw secret values. |
| `src/health.rs` | Readiness decision and dependency probe policy. | Unbounded probe loops. |
| `src/telemetry.rs` | Subscriber and instrumentation setup. | High-cardinality labels or secret fields. |
| `tests/policy.rs` | Config, readiness, and label-policy tests. | Reliance on production services. |
| `docs/decisions.md` | Cardinality, redaction, and probe-timeout rationale. | Unsupported availability promises. |

### Step-by-step build guide

1. Define a typed configuration struct and parse required environment keys.
2. Validate URL schemes, address syntax, nonzero pool size, and timeout bounds.
3. Add a tracing subscriber before constructing service dependencies.
4. Create request spans at the HTTP boundary and normalize route labels.
5. Implement liveness and dependency-aware readiness with timeouts.
6. Add counters and latency histograms, then test bounded label choices.
7. Run locally with a deliberately invalid setting and confirm the diagnostic contains no secret.

### Acceptance criteria

`cargo fmt --check`, `cargo clippy --all-targets -- -D warnings`, `cargo test`, and all example commands pass. Tests prove invalid configuration is rejected, readiness returns 503 for a required unavailable dependency, and arbitrary paths map to a bounded route template. For a full service, verify endpoints and metrics with a running Chapter 16 database.

### Stretch goals

- Export traces through an OpenTelemetry OTLP collector.
- Add Prometheus histograms and a dashboard with p50/p95/p99 latency.
- Add a trace-link test for a queued background operation.

## Recap

- Parse environment once into validated types.
- Fail startup clearly while redacting secret values.
- Use spans for operation context and events for outcomes.
- Keep metric labels bounded and stable.
- Separate liveness from dependency-aware readiness.
- Put timeouts around probes and remote work.
- Use metrics for trends, traces for paths, and logs for event details.
- Never put credentials or unbounded identifiers in telemetry.

## Self-check quiz

1. Why parse configuration once at startup?
2. How does a span differ from an event?
3. Why are customer IDs poor metric labels?
4. What should liveness check?
5. What should an unavailable database do to readiness?

<details>
<summary>Answers</summary>

1. It validates external strings once and provides typed values to the application.
2. A span represents an operation over time; an event records something at a point in that operation.
3. They create an unbounded number of time series.
4. Whether the process is functioning enough to avoid restart.
5. Make readiness fail safely while liveness remains independent.

</details>

## Further reading

- [The Rust Book](https://doc.rust-lang.org/book/)
- [The Cargo Book](https://doc.rust-lang.org/cargo/)
- [tracing documentation](https://docs.rs/tracing)
- [tracing-subscriber documentation](https://docs.rs/tracing-subscriber)
- [OpenTelemetry Rust](https://opentelemetry.io/docs/languages/rust/)
- [Prometheus instrumentation practices](https://prometheus.io/docs/practices/instrumentation/)
- [Rust API Guidelines](https://rust-lang.github.io/api-guidelines/)
