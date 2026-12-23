# Chapter 15 — Building HTTP Services

## Title and Overview

HTTP handlers turn untrusted bytes into application values. This chapter builds that boundary with Axum, Tokio, Tower middleware, reqwest, and OpenAPI. You will keep transport parsing, validation, error mapping, and shared state explicit, then verify a small notes service without opening a network port.

The examples use locked Axum 0.8, Tokio 1.55, tower-http 0.7, reqwest 0.13, and utoipa 5.5. Audit dependency metadata before making a course-wide MSRV claim.

## Learning Objectives

After this chapter you can...

- Compose Axum routes and extract typed state and JSON.
- Validate request data and return consistent JSON errors with correct status codes.
- Apply request-size and timeout limits through Tower layers.
- Test a router directly with Tower's ServiceExt.
- Build a reusable reqwest client with a timeout and connection pooling.
- Generate an OpenAPI document from Rust types and endpoint annotations.
- Shut down a Tokio HTTP server gracefully.

## Concept 1 — Routes, extractors, and application state

An Axum router maps method and path pairs to handlers. Extractors turn request parts into typed arguments. State is cloned into the router as a handle; this example wraps a counter in Arc<Mutex<_>> so it can be shared safely. The lock guard ends before a handler returns, and no lock is held across an await point.

```rust
use axum::{Json, Router, body::Body, extract::State, http::Request, routing::get};
use serde::{Deserialize, Serialize};
use std::sync::{Arc, Mutex};
use tower::ServiceExt;

#[derive(Clone)]
struct AppState(Arc<Mutex<usize>>);

#[derive(Deserialize, Serialize)]
struct Health {
    status: String,
}

async fn health() -> Json<Health> {
    Json(Health {
        status: "ok".to_owned(),
    })
}

async fn note_count(State(state): State<AppState>) -> Json<usize> {
    let count = *state.0.lock().expect("brief in-memory lock");
    Json(count)
}

#[tokio::main]
async fn main() {
    let state = AppState(Arc::new(Mutex::new(0)));
    let app = Router::new()
        .route("/health", get(health))
        .route("/notes/count", get(note_count))
        .with_state(state);
    let health_response = app
        .clone()
        .oneshot(
            Request::builder()
                .uri("/health")
                .body(Body::empty())
                .expect("request"),
        )
        .await
        .expect("response");
    let health_body = axum::body::to_bytes(health_response.into_body(), 128)
        .await
        .expect("health body");
    let count_response = app
        .oneshot(
            Request::builder()
                .uri("/notes/count")
                .body(Body::empty())
                .expect("request"),
        )
        .await
        .expect("response");
    let count_body = axum::body::to_bytes(count_response.into_body(), 128)
        .await
        .expect("count body");
    let health: Health = serde_json::from_slice(&health_body).expect("health JSON");
    let count: usize = serde_json::from_slice(&count_body).expect("count JSON");
    println!("health={} note_count={count}", health.status);
}
```

Expected output:

```text
health=ok note_count=0
```

**Why Rust does it this way.** A handler signature documents which data it needs. Explicit state prevents unrelated handlers from reaching into a hidden global registry.

**Common mistakes.** Putting a database pool in a global static, accepting untyped strings and reparsing them in every branch, or retaining a synchronous lock guard across an await.

> **Idiomatic way:** use extractors for transport values and small cloneable state handles; keep each critical section synchronous and short.

## Concept 2 — JSON extraction and validation

Deserialization answers whether bytes fit a shape. Validation answers whether the shape makes sense. Reject unknown JSON keys when a typo must not be ignored, then check business constraints such as a nonempty title and maximum character count.

```rust
use serde::Deserialize;

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct CreateNote {
    title: String,
    body: String,
}

fn validate(input: CreateNote) -> Result<CreateNote, &'static str> {
    let title = input.title.trim();
    if title.is_empty() || title.chars().count() > 80 {
        return Err("title must contain 1 to 80 characters");
    }
    if input.body.chars().count() > 2000 {
        return Err("body must contain at most 2000 characters");
    }
    Ok(CreateNote {
        title: title.to_owned(),
        body: input.body,
    })
}

fn main() -> Result<(), Box<dyn std::error::Error>> {
    let input: CreateNote =
        serde_json::from_str(r#"{"title":" Release plan ","body":"Call the bank"}"#)?;
    let note = validate(input)?;
    println!(
        "title={} body_chars={}",
        note.title,
        note.body.chars().count()
    );
    Ok(())
}
```

Expected output:

```text
title=Release plan body_chars=13
```

**Why Rust does it this way.** A validated request type separates untrusted input from values accepted by the application.

**Common mistakes.** Confusing valid JSON with valid business input, validating byte length when the documented limit is characters, and echoing raw parser errors to clients.

> **Warning:** a request-size limit protects allocation before field-level validation runs. A character limit does not replace a byte limit.

### Mid-chapter Task 1 — Validate a note request

- **Description:** Extend the reference validator with a rule that rejects control characters in the title.
- **Requirements:** Keep validation pure, return a stable reason, and test Unicode and control characters.
- **Example input/output:** title containing a newline → valid=false.
- **Hint:** Check char::is_control while counting Unicode scalar values.
- **Difficulty:** Easy.
- **Reference solution:** [validate_note.rs](../solutions/ch15/tasks/validate_note.rs).

## Concept 3 — One error type, one response shape

Handlers should return domain errors; one IntoResponse implementation maps each variant to a status and JSON response. Keep internal details out of the body. This runnable demo shows a stable response category.

```rust
use axum::{Json, http::StatusCode, response::IntoResponse};
use serde::Serialize;

#[derive(Debug)]
enum ApiError {
    NotFound,
    InvalidInput(&'static str),
}

#[derive(Serialize)]
struct ErrorBody {
    error: &'static str,
}

impl IntoResponse for ApiError {
    fn into_response(self) -> axum::response::Response {
        let (status, error) = match self {
            Self::NotFound => (StatusCode::NOT_FOUND, "note not found"),
            Self::InvalidInput(message) => (StatusCode::UNPROCESSABLE_ENTITY, message),
        };
        (status, Json(ErrorBody { error })).into_response()
    }
}

fn main() {
    let _not_found = ApiError::NotFound;
    let (status, error) = match ApiError::InvalidInput("title is required") {
        ApiError::NotFound => (StatusCode::NOT_FOUND, "note not found"),
        ApiError::InvalidInput(message) => (StatusCode::UNPROCESSABLE_ENTITY, message),
    };
    println!("status={} error={error}", status.as_u16());
}
```

Expected output:

```text
status=422 error=title is required
```

**Why Rust does it this way.** Exhaustive matching makes adding an error category a compile-time change. Handlers can use ? and leave response formatting at the HTTP boundary.

**Common mistakes.** Returning 200 with an error string, exposing SQL or parser messages, and duplicating status-code decisions across handlers.

> **Idiomatic way:** define a small API error enum and convert it to a stable response once.

### Mid-chapter Task 2 — Add a not-found response

- **Description:** Add GET /notes/{id} semantics to the error demo.
- **Requirements:** Missing IDs return 404 and a stable JSON error; malformed IDs remain a bad request.
- **Example output:** status=404 error=note not found.
- **Hint:** Match a domain NotFound variant rather than response strings.
- **Difficulty:** Medium.
- **Reference solution:** the ApiError and get_note implementation in [the notes API](../solutions/ch15/project/src/lib.rs).

## Concept 4 — Tower middleware, limits, and timeouts

A Tower layer wraps a service with a cross-cutting policy. Request limits and timeouts belong outside handlers, where every route gets the same protection. The reference service applies policy at router construction.

```rust
use axum::{Json, Router, http::StatusCode, routing::get};
use serde::Serialize;
use std::time::Duration;
use tower_http::{limit::RequestBodyLimitLayer, timeout::TimeoutLayer, trace::TraceLayer};

#[derive(Serialize)]
struct Health {
    status: &'static str,
}

async fn health() -> Json<Health> {
    Json(Health { status: "ok" })
}

fn app() -> Router {
    Router::new()
        .route("/health", get(health))
        .layer(TimeoutLayer::with_status_code(
            StatusCode::REQUEST_TIMEOUT,
            Duration::from_secs(2),
        ))
        .layer(RequestBodyLimitLayer::new(16 * 1024))
        .layer(TraceLayer::new_for_http())
}

#[tokio::main]
async fn main() {
    let _app = app();
    println!("body_limit_bytes=16384 timeout_seconds=2");
}
```

Expected output:

```text
body_limit_bytes=16384 timeout_seconds=2
```

**Why Rust does it this way.** Tower service and layer traits let libraries compose middleware without coupling application code to one framework.

**Common mistakes.** Assuming a client timeout protects server resources, accepting unbounded bodies, or applying permissive CORS origins without a product requirement.

> **Warning:** a timeout cannot undo a side effect that already committed. Design cancellation and transaction boundaries deliberately.

### Mid-chapter Task 3 — Prove the body limit

- **Description:** Post a body larger than the configured limit.
- **Requirements:** Assert rejection happens before a note is stored; use valid content type and oversized body.
- **Example output:** status=413 stored_notes=0.
- **Hint:** Use Tower oneshot and a body larger than 16 KiB.
- **Difficulty:** Medium.
- **Reference solution:** [http_api.rs](../solutions/ch15/project/tests/http_api.rs).

## Concept 5 — A reusable reqwest client and graceful shutdown

Build a client once and reuse its connection pool. Give requests a timeout, check status before decoding, and use structured methods. The example binds an ephemeral loopback port and signals graceful shutdown after one response.

```rust
use axum::{Json, Router, routing::get};
use serde::{Deserialize, Serialize};
use std::time::Duration;
use tokio::sync::oneshot;

#[derive(Deserialize, Serialize)]
struct Health {
    status: String,
}

async fn health() -> Json<Health> {
    Json(Health {
        status: "ok".to_owned(),
    })
}

#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    let listener = tokio::net::TcpListener::bind("127.0.0.1:0").await?;
    let address = listener.local_addr()?;
    let app = Router::new().route("/health", get(health));
    let (shutdown, signal) = oneshot::channel::<()>();
    let server = tokio::spawn(async move {
        axum::serve(listener, app)
            .with_graceful_shutdown(async {
                let _ = signal.await;
            })
            .await
    });

    let client = reqwest::Client::builder()
        .timeout(Duration::from_secs(2))
        .pool_max_idle_per_host(8)
        .build()?;
    let response = client
        .get(format!("http://{address}/health"))
        .send()
        .await?
        .error_for_status()?;
    let health: Health = response.json().await?;
    let _ = shutdown.send(());
    server.await??;
    println!("status={}", health.status);
    Ok(())
}
```

Expected output:

```text
status=ok
```

**Why Rust does it this way.** The client and server are values with explicit lifetimes and shutdown signals. Tests can exercise the real HTTP stack locally without a public service.

**Common mistakes.** Creating one client per request, forgetting error_for_status, omitting timeouts, and aborting a server before it drains requests.

> **Rust Proverb/Rule of Thumb:** make the boundary typed, bounded, and observable before adding business behavior.

## Concept 6 — Keep an OpenAPI contract beside the types

OpenAPI describes the external contract for humans and generated clients. Utoipa derives schemas from Rust types and attaches method, path, and response metadata. Treat the generated document as an artifact to inspect and validate in CI.

```rust
use serde::Serialize;
use utoipa::{OpenApi, ToSchema};

#[derive(Serialize, ToSchema)]
struct Health {
    status: String,
}

#[utoipa::path(
    get,
    path = "/health",
    responses((status = 200, description = "Service is alive", body = Health))
)]
#[allow(dead_code)]
fn health_documentation() {}

#[derive(OpenApi)]
#[openapi(paths(health_documentation), components(schemas(Health)))]
struct ApiDoc;

fn main() {
    let document = ApiDoc::openapi();
    let json = document.to_json().expect("OpenAPI document serializes");
    println!("contains_health={}", json.contains("/health"));
}
```

Expected output:

```text
contains_health=true
```

**Why Rust does it this way.** Request and response types remain the source of truth, reducing drift. The generated document still needs review for compatibility and security details.

**Common mistakes.** Omitting error responses, assuming generation captures authorization rules, and treating schema generation as input validation.

> **Idiomatic way:** document success and failure responses, then test the served document for routes clients rely on.

## Chapter Project — Notes REST API

### Overview and learning goals

Build an in-memory JSON API with health, create, list, and read endpoints. Apply validation, uniform errors, body-size and timeout layers, graceful shutdown, and generated OpenAPI. Test the router directly and verify a reqwest client against an ephemeral local server.

### Functional requirements

1. GET /health returns 200 and {"status":"ok"}.
2. GET /notes returns a JSON array ordered by ascending ID.
3. POST /notes accepts {title, body} and returns 201 with an assigned ID.
4. Reject blank titles, titles longer than 80 Unicode scalar values, and bodies longer than 2,000 scalar values.
5. GET /notes/{id} returns 200 for an existing note and 404 for a missing note.
6. Reject malformed JSON with 400 and invalid semantic values with 422.
7. Reject request bodies larger than 16 KiB and apply a three-second handler timeout.
8. GET /openapi.json serves generated OpenAPI for all routes and schemas.
9. Listen on 127.0.0.1:3000 and shut down gracefully on Ctrl-C.

### Non-functional requirements

Keep the store in an explicit cloneable state handle. Never hold a lock across await; do not log note bodies; use a stable JSON error shape; test handlers without external services.

### File structure

```text
solutions/ch15/project/
├── Cargo.toml
├── Cargo.lock
├── README.md
├── docs/
│   └── api-contract.md
├── fixtures/
│   └── create-note.json
├── src/
│   ├── lib.rs
│   └── main.rs
└── tests/
    └── http_api.rs
```

### File-by-file description

| File | Responsibility and required signatures/types | Must not contain |
|---|---|---|
| Cargo.toml | Rust 2024 package; Axum, Tokio, tower-http, serde, tracing, utoipa and test-only Tower utility. | Unlocked dependency graph. |
| Cargo.lock | Resolved binary dependency graph. | Manual checksum edits. |
| README.md | Learner specification and acceptance commands. | Reference handler bodies. |
| docs/api-contract.md | Human-readable route, status, and error contract checked against tests. | Credentials or claims that authorization exists. |
| fixtures/create-note.json | Synthetic request body consumed by the create/list/get integration test. | Personal or payment-card data. |
| src/lib.rs | AppState::new(), Note, CreateNote, ApiError: IntoResponse, app(AppState) -> Router, handlers, and OpenAPI metadata. | Socket binding or signal handling. |
| src/main.rs | Initialize structured logging, bind listener, construct state/router, and serve with Ctrl-C graceful shutdown. | Duplicate validation or storage policy. |
| tests/http_api.rs | Tokio tests via tower::ServiceExt::oneshot for success, errors, size limit, and OpenAPI. | Public network or database dependency. |

### Step-by-step build guide

1. Define Note, CreateNote, and an in-memory store.
2. Add /health and prove it with oneshot.
3. Add POST /notes, strict JSON extraction, and semantic validation.
4. Implement ApiError once and test 400, 404, and 422 responses.
5. Add list and item routes; use BTreeMap for stable ordering.
6. Add body-limit, timeout, and tracing layers; test oversized bodies.
7. Derive OpenAPI metadata for public routes and serve /openapi.json.
8. Bind the listener and add graceful Ctrl-C handling.
9. Compare the route contract in `docs/api-contract.md` with the router and integration tests.

### Acceptance criteria

From the project directory run:

```bash
cargo fmt --all -- --check
cargo clippy --all-targets --locked -- -D warnings
cargo test --all-targets --locked
cargo test --doc --locked
cargo run --locked
```

Tests prove exact health JSON, create/list/get behavior, 400/404/422 responses, 413 body rejection without storage, and OpenAPI containing /notes/{id}. Stop with Ctrl-C; startup logs the bound address.

### Stretch goals

- Add a configurable exact-origin CORS policy and tests for allowed and denied origins.
- Add pagination with a stable (created_at, id) cursor.
- Replace the in-memory store with a repository port in the database and architecture chapters.

## Recap

- Routers compose method, path, handler, state, and policy.
- Extractors convert request parts into typed values.
- Deserialization and validation solve different problems.
- One error mapping creates consistent statuses and JSON bodies.
- Body limits and timeouts protect resources at the boundary.
- Reuse reqwest clients and set timeouts.
- Graceful shutdown lets the server finish active requests.
- OpenAPI still requires review.

## Self-check quiz

1. What is the difference between JSON deserialization and domain validation?
2. Why avoid holding a synchronous mutex guard across await?
3. Which layer protects the server from a large request body?
4. Why reuse a reqwest client?
5. What does OpenAPI generation fail to guarantee about authorization?

<details>
<summary>Answers</summary>

1. Deserialization checks shape and types; validation checks application invariants.
2. It can block a runtime worker or make the future non-Send, hurting concurrency.
3. RequestBodyLimitLayer.
4. Reuse preserves the connection pool and avoids repeated setup.
5. Generation cannot prove the implementation enforces documented authorization.

</details>

## Further reading

- The Rust Book on errors and testing.
- Rust by Example on web programming and errors.
- std documentation for Arc, Mutex, and SocketAddr.
- Tokio, Axum, Tower, tower-http, reqwest, serde, and utoipa docs.
- The Cargo Book on dependency resolution and lockfiles.
- Rust API Guidelines and Rust Design Patterns.

