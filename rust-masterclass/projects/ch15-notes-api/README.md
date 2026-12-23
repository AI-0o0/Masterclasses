# Notes REST API project


### Overview and learning goals

Build an in-memory JSON API with health, create, list, and read endpoints. Apply validation, uniform errors, body-size and timeout layers, graceful shutdown, and generated OpenAPI. Test the router directly and verify one reqwest client against a local ephemeral server.

### Functional requirements

1. GET /health returns 200 and {"status":"ok"}.
2. GET /notes returns a JSON array ordered by ascending ID.
3. POST /notes accepts {title, body} and returns 201 with an assigned ID.
4. Reject blank titles, titles longer than 80 Unicode scalar values, and bodies longer than 2,000 scalar values.
5. GET /notes/{id} returns 200 for an existing note and 404 for a missing note.
6. Reject malformed JSON with 400 and invalid semantic values with 422.
7. Reject request bodies larger than 16 KiB and apply a three-second handler timeout.
8. GET /openapi.json serves a generated OpenAPI document for routes and schemas.
9. Listen on 127.0.0.1:3000 and shut down gracefully on Ctrl-C.

### Non-functional requirements

Keep the store in an explicit cloneable state handle. Never hold a lock across await; do not log note bodies; use a stable JSON error shape; test handlers without external services.

### File structure

```text
solutions/ch15/project/
├── Cargo.toml
├── Cargo.lock
├── README.md
├── src/
│   ├── lib.rs
│   └── main.rs
└── tests/
    └── http_api.rs
```

### File-by-file description

| File | Responsibility and required signatures/types | Must not contain |
|---|---|---|
| Cargo.toml | Rust 2024 package; Axum, Tokio, tower-http, serde, tracing, utoipa and test-only Tower utility. | Unlocked floating dependency graph. |
| Cargo.lock | Resolved binary dependency graph. | Manual checksum edits. |
| README.md | Learner specification and acceptance commands. | Reference handler bodies. |
| src/lib.rs | AppState::new(), Note, CreateNote, ApiError: IntoResponse, app(AppState) -> Router, handlers, and OpenAPI metadata. | Socket binding or signal handling. |
| src/main.rs | Bind listener, construct state/router, log address, serve with Ctrl-C graceful shutdown. | Duplicate validation or storage policy. |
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

### Acceptance criteria

From the project directory run:

```bash
cargo fmt --all -- --check
cargo clippy --all-targets --locked -- -D warnings
cargo test --all-targets --locked
cargo test --doc --locked
cargo run --locked
```

Tests prove exact health JSON, create/list/get behavior, 400/404/422 responses, 413 body rejection without storing a note, and an OpenAPI document containing /notes/{id}. Stop the server with Ctrl-C; startup logs its bound address.

### Stretch goals

- Add a configurable exact-origin CORS policy and tests for allowed and denied origins.
- Add pagination with a stable (created_at, id) cursor.
- Replace the in-memory store with a repository port in the database and architecture chapters.
