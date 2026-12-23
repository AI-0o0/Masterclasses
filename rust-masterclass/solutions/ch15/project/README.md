# Chapter 15 project — Notes REST API

This is the reference implementation for [Chapter 15](../../../chapters/15-http-services.md). The externally visible route contract is in [docs/api-contract.md](docs/api-contract.md).

## Goals and requirements

Build an in-memory JSON API with health, create, list, and read endpoints. Apply validation, uniform errors, body-size and timeout layers, graceful shutdown, and generated OpenAPI. Test the router directly and verify a reqwest client against an ephemeral loopback server.

1. GET /health returns 200 and {"status":"ok"}.
2. GET /notes returns notes ordered by ascending ID.
3. POST /notes accepts {title, body} and returns 201 with an assigned ID.
4. Reject blank titles, titles longer than 80 Unicode scalar values, and bodies longer than 2,000 scalar values.
5. GET /notes/{id} returns 200 for an existing note and 404 for a missing note.
6. Malformed or unknown JSON returns 400; semantic validation failures return 422.
7. Bodies above 16 KiB are rejected; handlers have a three-second timeout.
8. GET /openapi.json serves generated route and type metadata.
9. The binary listens on 127.0.0.1:3000 and shuts down on Ctrl-C.

Non-functional requirements: explicit shared state, no lock held across await, no logging note bodies, a stable error response shape, and tests that require no external service.

## Files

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

Cargo.toml declares package metadata and dependencies; Cargo.lock records resolved versions. src/lib.rs owns state, types, handlers, error mapping, routes, and OpenAPI metadata, but no socket lifecycle. src/main.rs initializes tracing, binds, and shuts down gracefully, but does not duplicate validation. The integration test exercises public routes without a database or internet. The fixture is synthetic. The API contract documents externally visible statuses and constraints.

## Build milestones

1. Define Note, CreateNote, and in-memory state.
2. Add /health and exercise it through tower::ServiceExt::oneshot.
3. Add strict JSON extraction and semantic validation to POST /notes.
4. Centralize 400, 404, 413, 422, and 500 mapping in ApiError.
5. Add list and item routes, using BTreeMap for deterministic order.
6. Add tracing, request-size and timeout layers; test oversized input.
7. Generate and serve OpenAPI from request and response types.
8. Add loopback startup and Ctrl-C graceful shutdown.
9. Review the API contract against route tests.

## Acceptance

Run from this directory:

```bash
cargo fmt --all -- --check
cargo clippy --all-targets --locked -- -D warnings
cargo test --all-targets --locked
cargo test --doc --locked
cargo run --locked
```

Tests cover health JSON, create/list/get, malformed JSON, 404/422 errors, request-size rejection before storage, and OpenAPI output. Startup logs the bound address; stop with Ctrl-C.

Stretch goals: exact-origin CORS with allowed/denied tests; cursor pagination; a repository port and persistent implementation in Chapter 16.
