# Rust Masterclass — course plan and delivery checklist

## Delivery contract

Write chapters sequentially, one file at a time. After each chapter, implement its runnable examples, task references, and project reference; run formatting, Clippy, tests, and doc tests; then update this checklist and `PROGRESS.md` before beginning the next chapter. Mark work complete only after actual verification. Any blocked check is explicitly labeled **written, unverified in this environment**.

Approved toolchain decision: Rust 2024 edition, minimum Rust 1.85. Do not claim this as the final dependency-compatible MSRV until chosen dependencies' `rust-version` fields can be inspected. Until registry access permits that audit, README wording must be “tested on Rust 1.100.1” (the current local version), not an MSRV claim. Pin an available toolchain, declare `rust-version` in every manifest once validated, and verify against the agreed minimum.

## Repository conventions

- Repository root is `rust-masterclass/`; it contains a Cargo workspace for instructional crates. Ledgerly may be a nested workspace if its dependency set warrants it. Commit lockfiles for binaries and the capstone.
- Chapter files are `chapters/NN-topic.md`. Task/project learner specs live in `projects/chNN-name/`; references live in `solutions/chNN/{examples,tasks,project}/`. The project reference tree matches its specification exactly.
- `scripts/verify.sh` runs `cargo fmt --check`, `cargo clippy --all-targets -- -D warnings`, and `cargo test` (including doc tests) over every workspace, plus MSRV and chapter-specific checks. `scripts/check-snippets.sh` verifies Rust chapter fences against `solutions/*/examples`.
- Deliberate errors are prose-only captured compiler output, compile-fail doc tests, or clearly separate `.rs.txt` files. They never break normal builds.
- A runnable snippet has expected output and a corresponding compilable solution example. Every code fence has a language label.

## Curriculum roadmap

Estimated hours include reading, hands-on tasks, and project work. Projects grow in scope and reuse prior material. Each chapter row includes its objectives, mid-chapter tasks, project, and completion state.

| # / chapter file | Hours | Objectives and coverage | Mid-chapter tasks | Project | Status |
|---|---:|---|---|---|---|
| 00 `00-setup-and-tooling.md` | 4–6 | rustup, toolchains/channels, Cargo commands, manifest anatomy, crates.io, features/editions, rust-analyzer, docs.rs/`cargo doc`, debug/release profiles | Inspect toolchain; diagnose a Cargo error; inspect feature selection | Environment/toolchain report CLI | Written; verified on local Rust 1.100.1 |
| 01 `01-language-basics.md` | 6–8 | bindings, mutability/shadowing, scalar/compound types, overflow, const/static, expressions, control flow, formatting, Debug/Display, first unit/doc tests | Transfer summary; payment review; checked receipt total | Unit converter CLI | Written; verified on local Rust 1.100.1 |
| 02 `02-functions-and-modules-basics.md` | 7–9 | functions, parameters/returns/`()`, basic closure syntax/capture, function pointers, `?` preview, modules and visibility | Fee calculator; discount policy | Pricing and tax calculator | Written; verified on local Rust 1.100.1 |
| 03 `03-ownership-borrowing-lifetimes-i.md` | 12–16 | stack/heap, move, Copy/Clone, references/borrowing, slices, String/&str, Vec/slice, borrow-checker model/errors, function/struct lifetimes, elision, `'static` | Ownership ledger; borrowed transaction summary; borrowed excerpt | Word-frequency counter | Written; verified on local Rust 1.100.1 |
| 04 `04-structs-enums-pattern-matching.md` | 8–10 | struct kinds, impl/methods, data enums, Option/Result, exhaustive match/guards/destructuring, invariants, newtypes | Reorder line; approve a pending payment; review transfer outcomes | Inventory manager | Written; verified on local Rust 1.100.1 |
| 05 `05-collections-and-strings.md` | 8–10 | Vec, HashMap/BTreeMap/HashSet/VecDeque, entry, UTF-8, char/bytes, String, capacity/reallocation, sorting and deterministic output | Unicode count; entry update; stable report order | Transaction categorizer | Written; verified on local Rust 1.100.1 |
| 06 `06-traits-and-generics.md` | 10–12 | traits/defaults/bounds, impl Trait/dyn Trait, dispatch, associated types, operators, conversions, Default/derive, orphan/blanket rules, object safety, avoiding needless generics | Formatter bound; TryFrom conversion; choose dispatch | Shape/payment strategy library | Written; verified on local Rust 1.100.1 |
| 07 `07-error-handling.md` | 8–10 | combinators, `?`, custom errors/Error, thiserror/anyhow, context, panic/unwrap policy, library vs binary handling | Classify parse failures; attach context; replace unsafe unwrap | File expense tracker using minor units | Written; manual std error path verified, external-crate guidance unverified |
| 08 `08-iterators-closures-depth.md` | 8–10 | Iterator/IntoIterator, map/filter/fold/zip/flat_map/windows/chunks, laziness, collect, custom iterators, Fn/FnMut/FnOnce, closure capture by borrow/move, loop tradeoffs | Transform statement rows; implement iterator; compare loop pipeline | Log analyzer | Written; verified on local Rust 1.100.1 |
| 09 `09-smart-pointers-interior-mutability.md` | 8–10 | Box/Rc/Arc/Weak, Cell/RefCell, Cow, Drop/RAII, cycles, choosing pointers | Break reference cycle; shared cache; select Cow | File-system tree using `Rc<RefCell<_>>` nodes and `Weak` parent links | Written; verified on local Rust 1.100.1 |
| 10 `10-cargo-workspaces-crates-layout.md` | 6–8 | lib/bin crates, workspaces, features/cfg, re-exports/layout, semver, cargo deny/audit, publishing, vendor | Split crate; gate a feature; audit dependency policy | Multi-crate library and CLI | Written; verified on local Rust 1.100.1 |
| 11 `11-testing.md` | 10–14 | unit/integration/doc tests, should_panic, tables/fixtures, fake/mock traits, proptest, Criterion, llvm-cov, insta, Postgres and testcontainers | Table tests; fake a failing port; property test parser | Currency parsing/rounding library | Written; std-only checks verified; external test tooling unverified |
| 12 `12-concurrency-foundations.md` | 10–14 | threads/move, Send/Sync, mpsc, Mutex/RwLock/Arc, atomics/orderings, deadlock/poison, scoped threads, Rayon, optional Loom | Bound workers; find deadlock; test atomic invariant | Local-fixture URL checker | Written; std-only checks verified; Rayon and loom unverified |
| 13 `13-async-rust-tokio.md` | 12–16 | futures/executor, async/await, spawn/JoinSet/select, channels/primitives, cancellation/cancel safety, timeouts, spawn_blocking, Pin, streams, shutdown, async pitfalls | Read poll state; bound concurrency; trace cancellation/failure | Backpressured async pipeline | Complete; fmt, Clippy, tests, doc tests, snippet mirrors, and sample runs verified on Rust 1.100.1 |
| 14 `14-serialization-stdlib.md` | 10–12 | Serde formats/strict custom parsing, IO/fs/path/env, clap, time zones/DST, regex, tracing | Strict JSON; stream report; DST boundary | JSON/CSV reporting CLI | Complete; workspace gate, project/example Clippy/tests/doctest, source mirrors and samples pass on Rust 1.100.1; project and examples also tested on Rust 1.85.0 |
| 15 `15-http-services.md` | 12–16 | Axum routes/extractors/state, Tower, JSON validation/errors, limits/timeouts/shutdown, reqwest, tower-http, utoipa | Validate body; enforce size; test local client | Notes REST API | Complete; project and example fmt/Clippy/tests/doc tests pass on Rust 1.100.1 and 1.85.0; five HTTP integration tests pass; sample outputs and source mirrors verified; reqwest local loopback run passed with elevated permission. |
| 16 `16-databases.md` | 12–16 | SQLx/Postgres, pool/migrations/offline metadata, transactions/isolation/locking, repositories, N+1, SQL injection, optimistic concurrency | Rollback; stable row locks; prevent N+1 | Persistent notes API | Draft/incomplete |
| 17 `17-config-logging-observability.md` | 8–12 | typed env config, tracing/request IDs/spans, Prometheus, readiness/liveness, OpenTelemetry | Validate config; bound labels; propagate trace | Observable persistent API | Draft/incomplete |
| 18 `18-security-authentication.md` | 12–16 | Argon2, JWT/refresh rotation, RBAC, validation/rate limit/CORS, secrecy/zeroize, constant-time compare, OWASP, audit tools | Role matrix; refresh replay; safe error shape | Authentication service | Draft/incomplete |
| 19 `19-design-patterns-architecture.md` | 10–14 | builder/typestate/newtype/RAII, strategy/DI, hexagonal layers, outbox/idempotency, retry/backoff/jitter, circuit breaker, anti-patterns | Idempotency mismatch; retry classification; boundary review | Hexagonal notes-service refactor | Draft/incomplete |
| 20 `20-unsafe-ffi-macros.md` | 8–10 | unsafe contract, safe abstractions, pointers/C, Miri, macro_rules, procedural macro concepts | Audit unsafe block; wrap C call; define declarative macro | Safe FFI wrapper | Draft/incomplete |
| 21 `21-performance-debugging.md` | 10–12 | profiles, Criterion, flamegraph/perf, tokio-console, dhat, allocations/Cow/SmallVec, LTO/inlining, lldb/gdb, dbg/backtrace | Benchmark report; inspect allocation; trace async stall | Optimize slow report service | Draft/incomplete |
| 22 `22-shipping-rust.md` | 8–12 | multi-stage non-root Docker/cargo-chef, compose, Make/just, GitHub Actions, cross compile, release/versioning, Kubernetes | CI failure diagnosis; image build; readiness deploy | Containerized service with CI | Draft/incomplete |
| 23 `23-ledgerly-capstone.md` | 80–120 | Integrate secure multi-tenant fintech API, immutable ledger, async delivery, reconciliation and operations | Ledger invariant analysis; failure timeline; tenant-boundary review | Ledgerly | Draft/incomplete |

## Required chapter template

Every chapter must use this order: (1) Title and Overview; (2) 4–8 Learning Objectives; (3) concept sections, each with a plain-language explanation, complete runnable snippet and expected output, “Why Rust does it this way,” “Common mistakes,” “Idiomatic way,” and actual compiler output where relevant; (4) 2–4 Mid-chapter Tasks between concept sections, each with title, description, requirements, example input/output, hint, difficulty, and linked reference solution; (5) Chapter Project; (6) 5–10 Recap points; (7) five-question Self-check quiz with answers in collapsed `<details>`; (8) Further reading. Chapter 02 covers basic closure syntax and capture only; `Fn`, `FnMut`, and `FnOnce` belong in Chapter 08.

Further reading includes relevant references among The Rust Book, Rust by Example, Rustonomicon where relevant, std docs, Cargo Book, Rust API Guidelines, Rust Design Patterns, and crate documentation.

## Preserved style rules, gotchas, and dependencies

Teach idiomatic Rust, Rust API Guidelines, and relevant Clippy lints. Where useful, show a non-idiomatic or borrow-checker-fighting version first, then the idiomatic version and explain why. Use realistic names/scenarios (payments, orders, users), never meaningless `foo`/`bar`. Every code fence has a language (`rust`, `toml`, `bash`, `sql`, etc.); runnable examples state expected output. Include actual compiler diagnostics captured from the compiler, not invented output.

Use these callouts: `> **Tip**`, `> **Warning**`, and `> **Rust Proverb/Rule of Thumb**`. Introduce ownership, borrowing, and lifetimes gradually, with ASCII stack/heap/move diagrams and deliberate compiler errors that learners are taught to read.

Explicitly teach these gotchas: reflexive `.clone()` to appease borrow checking; `unwrap()` on production paths; integer overflow differences in debug/release; `String` versus `&str`; nondeterministic `HashMap` iteration; blocking inside async; holding a `std::sync::Mutex` across `.await`; cancellation and cancel safety; unbounded channels; forgetting `move`; returning references to locals; and deadlocks.

Keep dependencies minimal and well-known: `serde`, `thiserror`, `anyhow`, `tokio`, `axum`, `tower-http`, `sqlx`, `tracing`, `clap`, `reqwest`, `proptest`, `criterion`, `argon2`, `jsonwebtoken`, `async-nats`, and `prometheus` or `metrics`. Prefer `std` where reasonable. Never invent APIs or crate features; verify against documentation and compilation. The initial registry check failed. The later instruction supersedes the earlier checkpoint; continue sequentially. Verify std-only material locally and mark required external crate content written, unverified in this environment when it cannot be fetched or inspected. Never include unverified code in a passing-build claim.

## Project specification contract

Every chapter project and capstone includes overview/goals; numbered functional requirements; non-functional requirements; a complete tree including manifests/tests/fixtures/docs/config; a responsibility and API-signature description for every file plus what it must not contain; ordered milestones with hints/signatures but no full solutions; acceptance commands and expected output; 2–3 stretch goals. Reference solutions must match their described project tree exactly.

## Ledgerly capstone decisions (fixed)

Use NATS JetStream via `async-nats`, Axum/Tokio, and PostgreSQL through SQLx without an ORM. Use SQLx migrations and commit offline query metadata. Encrypt webhook secrets at rest and sign payloads with HMAC-SHA256. Schedule daily reconciliation with an in-process worker timer and provide an on-demand test trigger. Keep the domain crate free of I/O and async-runtime dependencies. These decisions are final and must not be reopened.

### Capstone functional and engineering scope

- Multi-tenant users, organizations, memberships, and admin/operator/auditor/customer roles; JWT access tokens and rotating refresh tokens stored as digests.
- Multi-currency accounts/wallets. Money is signed integer minor units with currency metadata and checked `checked_add`/`checked_sub` returning `Result`; no panic, floating point, or implicit conversion. Document sign convention and funding flow.
- Double-entry balanced debit/credit ledger. Application logic and database constraints/triggers enforce append-only immutability.
- Transfers run in DB transactions, lock accounts in stable order, prevent overdrafts, and atomically write idempotency result, postings, audit record, and outbox event. Idempotency keys are scoped by tenant and route; mismatched payloads are rejected.
- Stable `(timestamp, id)` cursor history with tenant filtering. At-least-once NATS outbox publishing with deduplication IDs. Webhook signing, encrypted secrets, bounded retry/backoff/jitter/timeouts, rotation policy, and SSRF-safe destination validation.
- Audit all sensitive actions. Daily reconciliation checks per-currency sums, posting totals, account projections, and incomplete operations without rewriting history. Enforce rate and request-size limits.
- Endpoints: `GET /health`, `/ready`, `/metrics`; auth register/login/refresh; account create/get/balance; transfer create (Idempotency-Key)/get; account transaction history; webhook create; auditor/admin audit logs.
- Workspace crates: domain, service, repository, API binary, worker binary, platform, or a documented justified equivalent. Hexagonal ports; in-memory fakes for domain/service tests. Typed env configuration, `tracing` request IDs, OpenTelemetry hooks, Prometheus, graceful shutdown.
- Unit/property tests for Money and ledger invariants; real PostgreSQL integration and parallel-transfer balance test; 70%+ domain/service coverage target. Multi-stage non-root Dockerfile, compose API/worker/Postgres/NATS, Makefile, GitHub Actions, Clippy/rustfmt/deny config, OpenAPI.
- `docs/` architecture Mermaid, ADRs (including crate split), threat model, runbook. Include complete file tree/file descriptions, DB schema/tables/constraints/indexes, transfer sequence Mermaid, and final acceptance checklist.

### Required capstone milestones

1. Domain and checked Money.
2. Database schema and immutable-ledger enforcement.
3. Tenant, organization, membership, and role model.
4. Authentication and refresh rotation.
5. Accounts and documented funding workflow.
6. Transfers, stable locking, and overdraft prevention.
7. Idempotency and payload mismatch handling.
8. Tenant-filtered cursor history.
9. Outbox and NATS JetStream delivery.
10. Signed webhooks, retry policy, and SSRF protection.
11. Audit and non-mutating reconciliation.
12. Telemetry, deployment, and operations documentation.
13. Final quality gate and acceptance checklist.

## Decision log and open issues

- **Edition:** Rust 2024, approved.
- **Minimum compiler:** Rust 1.85 minimum language floor, but do not claim final dependency-compatible MSRV until dependency metadata is inspectable. README says “tested on Rust 1.100.1” meanwhile.
- **Environment:** initial sandbox DNS failed, but approved Cargo fetches later resolved Tokio and futures-util for Chapter 13. Docker daemon access remains denied and PostgreSQL tools were not found during the initial check.
- **Fixed capstone choices:** recorded above.
- **Unresolved:** establish registry access and a usable MSRV toolchain; make Docker/PostgreSQL available or explicitly preserve blocked status for affected checks.

## Overall checklist

- [ ] README with intro, prerequisites, full roadmap/hours, edition and tested compiler wording (do not claim MSRV until dependency audit), junior SWE skills checklist.
- [ ] Workspace, pinned toolchain, per-manifest `rust-version`, lockfiles, scripts.
- [ ] Chapters 00–23 authored in order and verified with chapter logs.
- [ ] All project specs and matching solution trees complete.
- [ ] Ledgerly implementation, database, tests, deployment, and docs complete.
- [ ] Final snippets/links/output/MSRV/verification audit complete.

## Delivery checkpoint history

The earlier staged checkpoint stopped after Chapter 09. The user later authorized continuing through the remaining chapters. Chapters 10–12 have verified standard-library work; Chapter 13 is implemented and verified on Rust 1.100.1. Chapters 14–22 remain incomplete drafts and Chapter 23 is a design scaffold. Continue sequentially and do not treat unavailable checks as a substitute for missing content.
