# JavaScript → TypeScript → Express → NestJS Masterclass

## Purpose and completion standard

This project-led course takes a learner from JavaScript runtime fundamentals through strictly typed TypeScript, Express services, and structured NestJS systems. It contains 30 chapters. Each chapter will have an overview, 4–8 objectives, complete runnable examples with captured output, concept explanations and rationale, 2–4 tasks between concept sections, a complete project spec, recap, five-question quiz with collapsed answers, and further reading. Every theory-matrix topic receives a mental model and diagram, three increasingly difficult output puzzles with stepwise answers, a runnable experiment, a misconceptions callout, and 3–5 interview questions with model answers.

Estimated study time is 360 hours plus 100–160 hours for all projects and capstone work, for about 460–520 total hours.

## Toolchain and decisions

- Runtime: Node.js 26 LTS. Official release information lists v26.15.1 as current in the LTS line on 2026-12-21. Pin v26.15.1 in README, .nvmrc and engines. Its distribution bundles npm 11.21.3, which is the declared npm engine range.
- ESM throughout with package type module. Teach CommonJS as legacy and interop.
- npm workspaces and committed lockfile. Compare pnpm and yarn in chapter 00.
- TypeScript 6.0.3 is pinned as the newest stable compiler accepted by typescript-eslint 8.77.0. Registry latest TypeScript 7.1.2 falls outside the parser's declared peer range below 6.1. A reproducible compatible toolchain takes precedence here, and the deviation is documented. Strict config includes strict, noUncheckedIndexedAccess, exactOptionalPropertyTypes, noImplicitOverride, verbatimModuleSyntax, module nodenext and moduleResolution nodenext. Explain all flags when introduced.
- tsx for development, tsc for builds. Explain Node native type stripping and limitations.
- ESLint flat config, typescript-eslint and Prettier.
- node:test for Part I. Vitest, expectTypeOf and supertest for Parts II–III. Jest for Nest with comparison to Vitest.
- Express 5. Verify stable version and engine requirements. Explain native async handler rejection propagation versus Express 4.
- zod for Express and config. class-validator and class-transformer for Nest DTOs, plus a zod pipe alternative.
- PostgreSQL and pg first, then Drizzle and drizzle-kit migrations. Teach raw SQL, transactions, row locks and isolation. Retain raw SQL for locking-critical paths. Compare Prisma, TypeORM, Kysely and Drizzle.
- pino/nestjs-pino, prom-client and OpenTelemetry.
- argon2 for password hashes. Use jose for JWT and explain the choice, after engine verification.
- Money uses bigint minor units inside a branded type with currency metadata and checked arithmetic. Serialize money as decimal strings in JSON.
- Keep dependencies minimal and established. Verify package engine and native runtime requirements. Do not use deprecated packages.
- Capstone decisions are fixed: Nest Express adapter, PostgreSQL/pg/Drizzle, SQL locking path, NATS JetStream with in-memory test adapter, encrypted webhook secrets, HMAC-SHA256 signatures, worker-owned daily reconciliation, pure TypeScript domain package, and reconciliation reports that never silently rewrite history.

## Chapter outline

Hours cover study and exercises, not the larger project estimates. Every chapter project must have an overview/goals, functional and non-functional requirements, full tree, file-by-file responsibility and exported signatures, ordered build milestones, acceptance commands/output, stretch goals, and a matching reference solution.

| No. | Part and chapter | Hours | Objectives and theory | Tasks in chapter | Project |
|---:|---|---:|---|---|---|
| 00 | I · Setup and Tooling | 5 | Node/version manager, REPL, npm and package.json, scripts/watch, lint/format, editor/debugger, ECMAScript versus host, V8 and runtime. | Inspect globals; create and run an npm script; repair lint/format. | Toolcheck CLI |
| 01 | I · Values, Types and Operators | 10 | Values, primitive/reference behavior, typeof, null/undefined, number representation, NaN, BigInt, strings, Symbol, ToPrimitive, coercion, equality, truth table, operators and control flow. First node:test. | Diagnose coercion; test number edge cases; build a conversion table. | Unit converter CLI |
| 02 | I · Variables, Scope, Hoisting and TDZ | 13 | Execution contexts, creation/execution, stack/overflow, lexical environments and chain, all scopes, shadowing, strict/sloppy mode, hoisting of every declaration form, TDZ/typeof, var block leaks, closure loop bug. | Predict declaration output; fix closure loop; find accidental globals. | Shopping cart/pricing calculator and bug museum |
| 03 | I · Functions, Closures and this | 12 | Function forms, arguments/default/rest, higher-order functions, closure retention/private state/stale values, IIFE, currying, composition, memoization, recursion, all this bindings and callback loss, purity. | Repair state capture; bind callback; bound recursive calculation. | EventEmitter and middleware-pipeline library |
| 04 | I · Objects, Prototypes and Classes | 12 | Descriptors/accessors, prototype chain, __proto__ and prototype, Object.create, new steps, lookup/shadowing, instanceof, class, private fields, super, composition, clone/immutability, GC, WeakMap/WeakRef. | Inspect descriptors; trace lookup; refactor inheritance. | Inventory class hierarchy versus composition |
| 05 | I · Arrays, Collections, Iteration and Text | 13 | Array APIs and mutations, copying methods, sort and map pitfalls, Map/Set, iterator protocol, generators/async iterators, UTF-16/code points/graphemes/Segmenter/normalization, regex and ReDoS, Date/Intl/Temporal status, JSON and BigInt. | Fix parseInt/map and sort; segment Unicode; build generator. | Text-analytics CLI |
| 06 | I · Modules and Packages | 9 | ESM/CJS, live binding, evaluation order, cycles, TLA, dynamic import, require cache, exports/imports, resolution, registry, semver, lockfiles, audit, supply chain, workspaces. | Trace cycle; design exports; inspect lockfile. | Multi-module plugin loader |
| 07 | I · Error Handling and Debugging | 8 | Error types/cause/AggregateError, finally override, thrown non-Errors, sync/async errors, stacks/source maps, inspector and one-time error handling. | Repair finally; add context; debug failure. | Resilient file processor and error hierarchy |
| 08 | I · Event Loop and Asynchronous JavaScript | 18 | Full queues/stack/heap model, browser and Node differences, phases, nextTick/immediate/timers, await scheduling, libuv pool, workers, starvation, blocking, lag metrics, callbacks and error-first style. At least 15 deterministic puzzles. | Trace queues; measure CPU block; move CPU work to worker. | Event-loop visualizer/tracer |
| 09 | I · Promises, async/await and Concurrency | 14 | Promise states/resolution procedure, thenables, chains/errors, combinators, await model, forgotten await, forEach async, bounded concurrency, cancellation, retries, async iterators and EventEmitter. | Fix rejection handling; bound requests; add abort. | Concurrent API client with retries/timeouts |
| 10 | I · Node.js Essentials | 14 | fs/promises, path, Buffer, streams/backpressure, events/process, child processes, worker_threads, crypto, fetch, URL, parseArgs, readline and large files. | Stream large file; handle pipeline failure; parse CLI options. | Log-processing stream pipeline |
| 11 | I · Testing and Quality Tooling | 10 | node:test, hooks/subtests/mocks/timers, async/event-loop testing, coverage, deterministic AAA design, ESLint, Prettier, JSDoc and @ts-check. | Isolate time; test async error; add missing case. | Fully tested JS library with fake timers |
| 12 | II · From JavaScript to TypeScript | 12 | Static/dynamic and structural/nominal types, erasure, unsound holes, compiler phases, config flags, tsc/tsx/bundlers/type stripping, source maps and migration. | Inspect emit; enable strict flags incrementally; diagnose boundary. | Migrate Part I project in stages |
| 13 | II · Core Type System | 16 | Inference/widening/narrowing, control flow, unions/discriminants/never, any/unknown/void, structural/excess checks, readonly/optional, assertions and satisfies. | Type API payload; exhaust state union; remove unsafe assertion. | Typed order workflow state machine |
| 14 | II · Functions, Objects, Classes and Enums | 13 | Function types/overloads/this, variance, callbacks, Record/Map/index signatures, TS classes and access, abstract/implements/override, declaration merging, enum options, unique symbol, fluent builders. | Type callback API; model lookup; refactor enum. | Typed event bus and repository interfaces |
| 15 | II · Generics and Type-Level Programming | 18 | Generics/constraints, keyof/typeof/indexed access, conditional/distributive types, infer, mapped/template literal types, utilities, variance, brands, Money, Result and readability. | Constrained selector; mapped DTO; branded IDs/Result. | Generic collection and Result library with type tests |
| 16 | II · TypeScript in the Real World | 16 | Declarations, DefinitelyTyped, node16/nodenext/bundler resolution, ESM/CJS, references, async/catch unknown, zod parse-don't-validate, lint/errors/performance/anti-patterns and Vitest type tests. | Add Express augmentation; validate input; fix module boundary. | Typed config and validation layer |
| 17 | III · HTTP and Node Servers from Scratch | 16 | HTTP semantics, status, headers, caching, negotiation, cookies, CORS/preflight, keep-alive, HTTP/1.1/2, TLS, raw node:http then Express 5. | Inspect preflight; implement route; compare framework behavior. | Notes REST API |
| 18 | III · Express in Depth | 16 | Chain-of-responsibility and error middleware, async Express 5, zod, AppError, REST design, CORS/helmet/limits/timeouts/compression/shutdown/OpenAPI/fetch. | Fix middleware order; validate payload; add pagination. | Production notes API |
| 19 | III · Databases with Express | 20 | SQL modeling/joins/indexes/EXPLAIN, pg/pooling/injection, transactions/isolation/locks/optimistic concurrency, migrations, Drizzle, repositories/N+1/pagination. | Read query plan; reproduce lost update; compare data tools. | Persistent PostgreSQL notes API |
| 20 | III · Configuration, Logging and Observability | 12 | Validated startup config, pino, AsyncLocalStorage context, liveness/readiness, bounded metrics, tracing/correlation. | Fail fast on config; propagate request ID; spot cardinality issue. | Observable API |
| 21 | III · Security and Authentication | 18 | Argon2/JWT/rotation, sessions/cookies/CSRF/XSS, RBAC/ABAC/rates, prototype pollution, ReDoS, eval, unsafe deserialize, traversal, secrets, SSRF, OWASP and npm supply chain. | Review token rules; block unsafe keys; validate outbound address. | Authentication service |
| 22 | III · Testing and Architecture of Express Services | 18 | Unit/integration/e2e, supertest and database strategy, fakes, layering/hexagonal design/manual DI, outbox/idempotency/retry/circuit breaker/domain, anti-patterns. | Replace global dependency; test transaction; review DTO boundary. | Hexagonal refactor with tests |
| 23 | IV · NestJS Foundations and Theory | 18 | Nest role, legacy/standard decorators, metadata/reflect-metadata, modules/providers/container/scopes/tokens/dynamic modules/cycles/lifecycle/full request order, CLI and adapters. | Inspect metadata; resolve provider token; log lifecycle sequence. | Nest notes service |
| 24 | IV · Nest Data, Validation and Configuration | 16 | Config validation, DTO transformation, pipes and zod alternative, Drizzle provider, clean transaction boundary, repositories, response DTO, pagination and filters. | Reject unknown property; inject repository; shape response DTO. | Nest data/validation layer |
| 25 | IV · Nest Authentication and Authorization | 15 | JWT, guards, Reflector metadata, roles/public, tenant authorization, refresh rotation, throttling, Passport comparison and hardening. | Test roles; add tenant check; revoke token family. | Nest auth module |
| 26 | IV · Nest Advanced Topics | 18 | Events, queue abstractions/BullMQ, scheduling, NATS, caching, interceptors, OpenAPI/versioning/health/shutdown, TestingModule and CQRS tradeoffs. | Override provider; test memory broker; document retry behavior. | Jobs and events module |
| 27 | IV · Performance and Debugging Node Services | 14 | Lag, CPU/heap profiles, DevTools/flame graphs/heap snapshots, backpressure/workers/pools/caching/load tests and incident diagnosis. | Find retained listener; measure benchmark; diagnose blocked loop. | Profile slow report service |
| 28 | IV · Shipping Node/TypeScript | 12 | Multi-stage non-root Docker, npm ci production mode, Compose, ignore files, CI, audit, promotion/versioning, health rollout and Kubernetes overview. | Inspect image; gate build; exercise shutdown readiness. | Containerize with CI |
| 29 | IV · Ledgerly Fintech Capstone | 50 | Integrate money safety, tenant boundaries, double-entry ledger, locking, idempotency, outbox, reconciliation, security and operations. | Ledger invariant analysis; failure timeline; tenant review; event-loop/transaction-boundary review. | Ledgerly enterprise fintech backend |

## Part outcomes

Part I leaves the learner able to reason about execution contexts, lexical scope, hoisting, closures, this, prototypes, descriptors, coercion, numbers, Unicode, iteration, modules, errors, event-loop ordering, promises and Node I/O. Projects progress through Toolcheck, converter, cart, emitter/pipeline, inventory, text analytics, plugin loader, resilient processor, event-loop visualizer, API client, stream processing and a tested library.

Part II leaves the learner able to explain erasure and soundness, choose types and runtime validation, reason about narrowing/variance, use generics clearly, and work with declarations and ESM resolution. Projects migrate JavaScript, model a state machine, build typed events/repositories, implement Result/branded values and validate config.

Part III leaves the learner able to explain HTTP and middleware, build Express 5 APIs, validate and serialize safely, use PostgreSQL with transactional reasoning, and test/observe/secure an API. Projects progress through notes, persistence, observability, authentication and hexagonal refactoring.

Part IV leaves the learner able to explain decorators and DI, follow Nest's request lifecycle, construct validated/authenticated modules, operate workers, diagnose performance and ship. Projects cover Nest notes/data/auth/jobs, report profiling and deployment before the capstone.

## Ledgerly capstone specification

### Architecture and functional requirements

Create npm workspaces for packages/domain, packages/contracts when justified, packages/platform, apps/api, apps/worker and capstone/ledgerly docs as needed. Domain is plain TypeScript without Nest, decorators or I/O. Use ports as TypeScript interfaces and DI tokens at outer layers. Unit tests use in-memory fakes. PostgreSQL/Drizzle migrations are committed, pg is available for raw critical SQL, and API and worker are Nest applications. Worker runs outbox/webhooks and scheduled reconciliation. NATS JetStream is production adapter; memory broker is test/fallback adapter behind the same interface.

Model organizations, users and memberships with admin/operator/auditor/customer roles. Use short-lived access JWTs and rotating refresh tokens stored only as digests. Accounts have currency, tenant and explicit funding workflow. No implicit conversion. Money uses bigint minor units and JSON decimal strings. Every transfer creates balanced debit/credit postings. Document sign convention. Ledger is append-only, protected by application rules, DB triggers and database privileges.

Transfers run in a DB transaction. Claim idempotency, lock all account rows in stable ascending ID order, verify tenant/status/currency/funds, persist transfer, postings, account projections, audit row, outbox event and idempotency response atomically. Idempotency scope is tenant plus route plus key, and payload mismatch conflicts. History uses tenant-filtered stable (timestamp,id) cursor ordering. Audit every sensitive action. Reconciliation checks per-currency debit/credit totals, account projections and incomplete work, reporting discrepancies without modifying history.

Outbox uses at-least-once publish and deduplication IDs. Webhooks encrypt secrets at rest and HMAC-SHA256 sign payloads. Include bounded exponential retry with jitter, timeout, rotation policy, destination validation and SSRF defenses. Add rate and request size limits. Include pino/request IDs via AsyncLocalStorage, OpenTelemetry hooks, Prometheus metrics, graceful API/worker shutdown, Docker/Compose, CI, committed generated OpenAPI, architecture diagram, ADRs, threat model and runbook. Unit/property tests use fast-check or an equivalent property technique. Add real PostgreSQL integration, supertest e2e and a concurrent-transfer test. Target 70%+ domain/application coverage.

Minimum routes are GET /health, GET /ready, GET /metrics; POST auth register/login/refresh; POST accounts; GET account and balance; POST transfers with Idempotency-Key; GET transfer; GET account transactions; POST webhooks; GET audit logs for auditor/admin.

### Schema design

Use UUID identifiers, UTC timestamps, tenant_id on every tenant-owned row, composite tenant-aware foreign keys, parameterized queries and least-privilege DB roles.

| Table | Fields and invariants | Indexes |
|---|---|---|
| organizations | id, name, created_at; normalized uniqueness per product rule | unique normalized name |
| users | id, email, password_hash, created_at; unique lower(email) | unique lower(email) |
| memberships | tenant_id, user_id, role; composite key/FKs and role check | user_id,tenant_id and tenant_id,role |
| refresh_tokens | id, tenant_id, user_id, token_digest, family_id, expires_at, revoked_at | unique digest; active family lookup |
| accounts | id, tenant_id, owner_id, currency, balance_minor, status, version, created_at; currency/status checks, nonnegative balance and composite owner FK | tenant/id; tenant/owner/currency |
| transfers | id, tenant_id, idempotency_id, from/to account, currency, positive amount_minor, status, created_at; tenant-aware same-currency account FKs | tenant/time/id; idempotency lookup |
| ledger_postings | id, tenant_id, transfer_id, account_id, currency, side, positive amount_minor, created_at; append-only update/delete trigger | tenant/account/time/id; transfer; currency/time |
| idempotency_records | tenant_id, route, key, request_hash, status_code, response_json, created_at, expires_at; unique tenant/route/key | expiry cleanup |
| audit_logs | id, tenant_id, actor_id, action, subject, metadata, created_at; append-only trigger | tenant/time/id; tenant/actor/time |
| outbox_events | id, tenant_id, event_type, payload, created_at, published_at, attempts, next_attempt_at | partial pending scan |
| webhooks | id, tenant_id, destination, encrypted_secret, secret_version, enabled, created_at | tenant/enabled |
| webhook_deliveries | id, webhook_id, outbox_event_id, attempts, next_attempt_at, delivered_at, last_error; unique webhook/event | retry scan |
| reconciliation_runs | id, business_date, started/completed, status, report; unique business_date | status/start time |

Use deferred constraint trigger or transaction-level invariant checks for exactly two balanced postings per completed transfer. A simple CHECK cannot aggregate sibling rows. Restrict production permissions so app role cannot mutate protected records.

### Transfer flow

~~~~mermaid
sequenceDiagram
    participant C as Client
    participant A as API
    participant S as Transfer service
    participant D as PostgreSQL
    C->>A: POST /v1/transfers + Idempotency-Key
    A->>A: Authenticate, validate and resolve tenant
    A->>S: Transfer command
    S->>D: BEGIN and claim idempotency key
    S->>D: Compare request hash and lock accounts by ascending ID
    S->>D: Check tenant, currency, status and funds
    S->>D: Insert transfer, postings and projection changes
    S->>D: Insert audit and outbox event, save response, COMMIT
    D-->>S: Committed result
    S-->>A: Result or stored replay
    A-->>C: 201 or idempotent replay
~~~~

### Outbox flow

~~~~mermaid
sequenceDiagram
    participant W as Worker
    participant D as PostgreSQL
    participant N as NATS JetStream
    participant H as Webhook destination
    W->>D: Claim pending outbox row with lock or lease
    W->>N: Publish with deduplication ID
    N-->>W: Acknowledgement
    W->>D: Mark published
    W->>D: Load webhook and decrypt current secret
    W->>W: Validate destination, sign payload, set timeout
    W->>H: POST signed event
    H-->>W: Result
    alt Success
      W->>D: Mark delivery complete
    else Retryable failure
      W->>D: Schedule bounded jittered retry
    else Permanent or exhausted
      W->>D: Record terminal error for operator review
    end
~~~~

At-least-once means consumers deduplicate. Database commit and broker publish are not one distributed transaction.

### Milestones

1. Pure domain and Money, checked arithmetic and property tests.
2. Schema, migrations, constraints, immutable triggers and migration tests.
3. Tenant organizations, users, memberships, roles and isolation tests.
4. Argon2 authentication, JWTs, digest-stored refresh tokens, rotation/replay tests.
5. Account creation and explicit funding workflow.
6. Transfer use case, stable lock order, currency checks, overdraft prevention and balanced postings.
7. Tenant/route/key idempotency, canonical request hash and mismatch conflict.
8. Tenant-filtered transaction history and stable cursor pagination.
9. Outbox, NATS adapter, memory adapter and deduplication.
10. Webhook encryption/signing, destination safety, retry/timeout/rotation.
11. Audit and reconciliation report for totals, projections and incomplete operations.
12. Config, pino context, metrics, tracing, readiness and request controls.
13. Shutdown, containers, CI, OpenAPI, architecture docs, threat model and runbook.
14. Final quality gate across tests, concurrency and coverage.

Mid-capstone tasks: ledger invariant analysis; failure timeline from commit to publish acknowledgment; tenant-boundary review from route to SQL; event-loop and transaction-boundary review identifying external or slow awaits while database locks are held.

### Final acceptance checklist

- [ ] Domain has no Nest or I/O imports.
- [ ] Checked Money rejects currency mismatch/overflow and serializes as decimal strings.
- [ ] Tenant isolation is tested and backed by composite DB constraints.
- [ ] Concurrent transfers lock in stable order and preserve nonnegative projections and balanced ledger.
- [ ] Idempotent retry replays result; mismatched request conflicts.
- [ ] App role cannot update/delete ledger postings or audit history.
- [ ] Outbox is at-least-once with deduplication identity.
- [ ] Webhook encryption, signatures, SSRF controls, timeout, bounded retries and rotation are tested.
- [ ] Reconciliation reports discrepancies without changing history.
- [ ] Health/readiness/metrics and graceful shutdown work for API and worker.
- [ ] OpenAPI and architecture/threat/runbook docs match implementation.
- [ ] Workspace typecheck, lint, format, tests and build pass.
- [ ] PostgreSQL/NATS/Docker tests are explicitly marked written, unverified in this environment where blocked.
- [ ] Domain/application coverage exceeds 70% and is reported.

## Style, example and verification rules

Use realistic payment/order/user names. Label every fenced code block with its language. Teach modern idioms and show the legacy/naive form when it reveals why behavior exists. Explain theory rather than hand-wave. Use Tip, Warning, Rule of Thumb and Interview Question callouts where useful. Show each prediction puzzle before a collapsed answer, then explain it step by step. Every printed runnable example has expected-output.txt. Runtime and type errors are captured from real runs in isolated failure files excluded from builds and checked for expected diagnostics. Event-loop and hoisting output must be deterministic. Chapter code blocks must match files under solutions/chNN/examples. scripts/verify.sh checks build/lint/format/tests; check-expected.sh diffs output; check-snippets.sh checks snippets. Do not report blocked or skipped checks as passed.

Further reading per chapter includes relevant MDN, the ECMAScript spec with guidance on navigating algorithms, javascript.info, Node docs, TypeScript Handbook, framework docs and package docs. Projects specify all files and signatures and have reference solutions at matching tree paths. After each chapter, update this file's checklist and PROGRESS.md with verification, decisions and open issues.

## Build checklist

- [x] Environment checked: Node 26.15.1, npm registry, Docker, PostgreSQL and NATS probes recorded.
- [x] Root layout, package metadata, npm workspaces, lockfile and verification scripts created.
- [x] 00 Setup and Tooling — reference project checks passed under Node 26.15.1.
- [x] 01 Values, Types and Operators — reference project checks passed under Node 26.15.1.
- [x] 02 Variables, Scope, Hoisting and the TDZ — examples, project checks and isolated failures passed.
- [x] 03 Functions, Closures and this — examples, project checks and output checks passed.
- [x] 04 Objects, Prototypes and Classes — examples, project checks and output checks passed.
- [x] 05 Arrays, Collections, Iteration and Text — examples, project checks and output checks passed.
- [x] 06 Modules and Packages — examples, project checks and output checks passed.
- [x] 07 Error Handling and Debugging — examples, project checks and output checks passed.
- [x] 08 The Event Loop and Asynchronous JavaScript — 15 puzzles, deterministic experiments and project checks passed.
- [x] 09 Promises, async/await and Concurrency Patterns — 16 project/task tests, lint, format, build, CLI output, 16 expected outputs, 8 linked snippets and 3 intentional failures passed under Node 26.15.1; root typecheck remains blocked by unrelated Ledgerly errors.
- [x] 10 Node.js Essentials — 3 project tests, lint, format, build, CLI fixture, 142 stored outputs and 135 linked snippets passed under Node 26.15.1.
- [x] 11 Testing and Quality Tooling for JavaScript — 4 project tests, lint, format, build, 100% line/branch/function coverage, 142 stored outputs and 135 linked snippets passed under Node 26.15.1.
- [x] 12 From JavaScript to TypeScript — strict typecheck, 14 Vitest tests, lint, format, build, 142 stored outputs and 135 linked snippets passed under Node 26.15.1.
- [x] 13 The Core Type System — strict typecheck, 6 Vitest tests, lint, format, build, 143 stored outputs and 136 linked snippets passed under Node 26.15.1.
- [x] 14 Functions, Objects, Classes and Enums in TypeScript — strict typecheck, 4 Vitest tests, lint, format, build, 143 stored outputs and 136 linked snippets passed under Node 26.15.1.
- [x] 15 Generics and Type-Level Programming — strict typecheck, 8 Vitest tests, lint, format, build, 143 stored outputs and 136 linked snippets passed under Node 26.15.1.
- [x] 16 TypeScript in the Real World — strict typecheck, 10 Vitest tests, lint, format, build, 147 stored example outputs, and 140 linked snippets verified under Node 26.15.1; declaration files, NodeNext/bundler resolution, ESM/CJS interop, compiler stages, project references, and diagnostics coverage expanded.
- [x] 17 HTTP and Node Servers from Scratch — typecheck, 3 tests, lint, format, build, 125 stored outputs, and 128 snippets verified.
- [x] 18 Express in Depth — typecheck, 4 tests, lint, format, build, stored output, and snippets verified.
- [x] 19 Databases with Express — repository project typecheck, 4 tests, lint, format, build, stored output, and snippets verified; PostgreSQL adapter remains an extension.
- [x] 20 Configuration, Logging and Observability — typecheck, 5 tests, lint, format, build, stored output, and snippets verified.
- [x] 21 Security and Authentication — typecheck, 5 tests, lint, format, build, stored output, and snippets verified; refresh persistence remains an extension.
- [x] 22 Testing and Architecture of Express Services — typecheck, 4 tests, lint, format, build, stored output, and snippets verified; external database/Testcontainers checks remain unverified extensions.
- [x] 23 NestJS Foundations and Theory — typecheck, Jest test, lint, format, build, stored output, and snippets verified under Nest 12.7.4.
- [x] 24 Nest: Data, Validation and Configuration — typecheck, Jest test, lint, format, build, stored outputs, and snippets verified; real PostgreSQL/Drizzle adapter remains an explicit unverified extension.
- [x] 25 Nest: Authentication and Authorization — typecheck, 2 Jest HTTP tests, lint, format, build, expected output and snippets passed; throttler integration explicitly unverified under Jest ESM.
- [x] 26 Nest: Advanced Topics — reviewed; at-least-once/outbox, cache/interceptor policy, CQRS tradeoffs, lifecycle, and provider-overridden e2e testing covered. Workspace typecheck/lint/format/build and 7 Jest tests pass under Node 26.15.1; 150 expected outputs and 143 linked snippets pass. NATS/Redis/PostgreSQL integrations remain unverified in this environment.
- [x] 27 Performance and Debugging Node Services — typecheck, lint, Prettier, build, 3 Jest tests, and CLI output passed; all 150 stored outputs and 143 linked snippets verified under Node 26.15.1.
- [x] 28 Shipping Node/TypeScript — Node 26.15.1: typecheck, 2 node:test tests, lint, Prettier, build, Compose config, 150 stored outputs and 143 linked snippets passed. Docker build, non-root API/worker, JetStream startup, PostgreSQL outage/recovery and clean shutdown verified.
- [x] 29 Ledgerly Fintech Capstone — enterprise guide, learner specification, canonical reference tree, PostgreSQL/NATS/Docker implementation, generated OpenAPI, domain/application tests, refresh rotation and reconciliation tests, and a real concurrent PostgreSQL transfer/idempotency integration test verified under Node 26.15.1. Docker image rebuild and Compose health/readiness/shutdown checks passed.
- [ ] Final chapter-template and theory-matrix coverage audit
- [ ] README roadmap, hours, versions and junior competency checklist rechecked against the finished course
- [ ] Full verification completed or all environment blocks labeled precisely
