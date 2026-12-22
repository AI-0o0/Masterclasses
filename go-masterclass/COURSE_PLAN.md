# Go Masterclass — course plan and delivery checklist

## Contract

Minimum language version: Go 1.23. The Go proxy check succeeded for go1.23.0. Every module must declare Go 1.23 unless a chosen dependency requires a higher minimum; verify dependency go directives and record any increase before using it. Build against Go 1.23 in CI as the compatibility floor.

Write chapters sequentially. For each chapter: finish prose and examples, implement task solutions and project reference, run build/vet/test for every associated module, run examples and compare output, then update this checklist before starting the next chapter. Concurrency modules also require race tests. A checked box means verified work, not merely a generated file.

## Repository conventions

- `chapters/NN-topic.md`: complete chapter using the required seven-part template.
- `projects/chNN-name/`: learner workspace with README specification and module metadata; clearly marked starter code where appropriate.
- `solutions/chNN/`: one module containing runnable `examples/`, `tasks/`, and a `project/` reference matching the project's specified file structure.
- `capstone/ledgerly/`: runnable reference service, workers, deployment, tests, and documentation.
- All Go snippets are complete programs mirrored in examples directories. Commands and configuration blocks are labeled separately.
- `scripts/verify.sh` runs build, vet, test, and race checks where required across all Go modules; failures stop verification. `scripts/check-snippets.sh` checks that fenced Go snippets are represented by files under `solutions/*/examples`.
- Project trees describe the finished learner project. Module files, tests, documentation, fixtures, and configuration all receive file-by-file descriptions. No unexplained directory placeholders in final specs.

## Required chapter structure

1. Title/overview and 4–8 learning objectives.
2. Concept sections: explanation, complete runnable example, expected output, rationale, common mistakes, idiomatic approach.
3. Two to four tasks placed between concept sections; each includes requirements, I/O, hint, difficulty, and linked reference.
4. Project: goals, numbered functional requirements, non-functional requirements, complete tree, every file's responsibility/API/exclusions, incremental guide, acceptance commands, 2–3 stretches, solution link.
5. Five to ten recap points.
6. Five-question quiz with collapsed answers.
7. Official documentation, Effective Go, Go Blog, Go Proverbs, and relevant package references.

## Style and quality rules

- Use the original requested callouts: `> **Tip**`, `> **Warning**`, and `> **Go Proverb**`. Use them to explain a real choice or gotcha.
- When useful, show a non-idiomatic version first, then the idiomatic version, and explain the practical difference.
- Use realistic payments, orders, accounts, and users in examples; avoid meaningless foo/bar identifiers.
- Keep third-party dependencies minimal, established, and justified; prefer standard library features where reasonable.
- Explicitly teach production gotchas: nil maps; range loop variable semantics under the module language version; typed nil pointer versus nil interface; slice aliasing; goroutine leaks; time.Time equality versus Equal and monotonic data; plus other relevant boundary failures.
- Every code fence has a language. Every runnable code example includes expected output and is mirrored under a solutions chapter examples directory.
- Never invent APIs. Verify dependency APIs against official documentation and compile examples.

## Sequential curriculum

| Chapter / file | Hours | Learning objectives and scope | Mid-chapter tasks | Chapter project |
|---|---:|---|---|---|
| 00 `00-setup-and-tooling.md` | 4–6 | Install/inspect Go; distinguish GOPATH/modules; initialize modules; run/build/test/fmt/vet; configure editor, goimports, golangci-lint; read docs | Runtime report; diagnose build failure; module import | Toolcheck: environment-report command with tested formatting |
| 01 `01-language-basics.md` | 6–8 | Declarations/zero values/shadowing; types; constants/iota; conversion; if/for/switch/goto; fmt verbs | Score bands; typed unit conversions; deterministic formatting | Unit converter CLI |
| 02 `02-functions.md` | 6–8 | Multiple/named results; variadics; function values/closures; defer order; panic/recover boundaries | Closure accumulator; deferred resource cleanup; recover boundary | Configurable pricing calculator |
| 03 `03-collections-and-text.md` | 8–10 | Arrays/slices/length/capacity; append/aliasing/copy/slices; maps/order; strings/strconv; UTF-8/runes; Builder | Aliasing repair; Unicode statistics; sorted frequencies | Word-frequency CLI |
| 04 `04-structs-methods-pointers.md` | 6–8 | Model invariants; tags; pointer/value receivers; useful zero values; constructors; ownership | Stock mutation; optional values; receiver method sets | Inventory manager |
| 05 `05-interfaces-composition.md` | 8–10 | Implicit/small interfaces; accept interfaces/return structs; embedding; assertions/switches/any; typed nil; Stringer; Reader/Writer | Nil-interface diagnosis; writer adapter; strategy implementation | Payment-method simulator without real payment integration |
| 06 `06-error-handling.md` | 6–8 | error contract; sentinels/custom types; wrapping/Is/As/Join; context; handle once; panic boundaries | Classify failures; joined validation; wrapping chain | File expense tracker with integer minor units |
| 07 `07-packages-modules-layout.md` | 6–8 | Package design/exporting; internal/cmd/pkg tradeoffs; import cycles; versions/dependencies; workspaces; vendoring | Break a cycle; local go.work; review dependency update | Multi-package shipping library and CLI |
| 08 `08-generics.md` | 6–8 | Type parameters; type sets/~; comparable/cmp.Ordered; generic collections; abstraction tradeoffs | Generic minimum; set operations; domain alternative | Generic collection library |
| 09 `09-concurrency-foundations.md` | 10–14 | Goroutines; channel buffering/directions/select; WaitGroup; Mutex/RWMutex/Once/atomic; happens-before; race/leak detection | Race repair; close ownership; one-time initialization | Bounded URL checker using local fixtures |
| 10 `10-concurrency-patterns.md` | 10–14 | Context cancellation/deadlines/values; pools/fan-out/fan-in/pipelines; rate limiting; errgroup/semaphore; shutdown/bugs | Cancel pipeline; bound work; retry deadline | Streaming log-processing pipeline |
| 11 `11-testing.md` | 10–14 | Tables/subtests/helpers; standard assertions vs testify; fakes; httptest; benchmarks/fuzz/coverage/golden; testcontainers | Table test; fake failure; fuzz parser | Currency parsing/rounding library with integer arithmetic |
| 12 `12-standard-library.md` | 10–14 | io/bufio/os; JSON/custom marshalers; time zones/monotonic pitfalls; slog/flag/regexp; sort/slices/maps/embed | Strict JSON; DST/time comparisons; embedded template | JSON/CSV reporting CLI |
| 13 `13-http-services.md` | 12–16 | ServeMux 1.22 routes; handlers/middleware; JSON validation/errors; server/client timeouts; shutdown; OpenAPI | Request limit; middleware order; local client test | Notes REST service |
| 14 `14-databases.md` | 12–16 | database/sql pools; pgx/Postgres; migrate; isolation/locking; repository/sqlc; N+1; injection prevention | Transaction rollback; concurrent conflict; query plan | Persistent notes API |
| 15 `15-config-observability.md` | 8–12 | Environment/12-factor config; slog/request IDs; Prometheus; live/ready; OpenTelemetry hooks | Validate env; bounded metric labels; trace propagation | Observable persistent API |
| 16 `16-security-authentication.md` | 12–16 | Established bcrypt/argon2 libraries; JWT/refresh lifecycle; RBAC; validation/limits/CORS; secrets; OWASP; govulncheck | Role matrix; refresh replay handling; safe error responses | Authentication service |
| 17 `17-architecture.md` | 10–14 | Functional options; manual DI; hexagonal boundaries; repository/service/handler; outbox/idempotency/backoff/circuit breaker; anti-patterns | Idempotent request; retry classification; options validation | Refactor notes service into hexagonal architecture |
| 18 `18-performance-debugging.md` | 10–14 | Representative benchmarks; CPU/heap/goroutine pprof; trace; escape/allocation; Pool; Delve | Allocation comparison; leak profile; debugger investigation | Profile and optimize report service |
| 19 `19-shipping-go.md` | 8–12 | Multi-stage/non-root Docker; compose; Make; CI lint/test/build/vuln; versions/releases; Kubernetes basics | Build metadata; CI failure; readiness deployment | Containerized service with CI |
| 20 `20-ledgerly-capstone.md` | 80–120 | Integrate multi-tenant identity/RBAC, safe Money, immutable double entry, transactional transfers, idempotency, outbox/webhooks, reconciliation, operations | Ledger invariant analysis; failure timeline; tenant-boundary review | Ledgerly API and worker, full production-style reference |

## Ledgerly design requirements to specify before coding

- Tenant-scoped users/memberships: admin, operator, auditor, customer. Established JWT library; rotating refresh tokens persisted as digests.
- NATS JetStream is the broker. Webhook secrets are encrypted at rest. Reconciliation is scheduled by a ticker in `cmd/worker`.
- Money is signed integer minor units with currency metadata and checked arithmetic; no floating-point amounts. No implicit currency conversion.
- Accounts, transfers, balanced debit/credit postings, immutable ledger. A documented sign convention and funding workflow.
- Transfer transaction locks accounts in stable order, prevents overdrafts, persists idempotency result, postings, audit, outbox atomically. Scope uniqueness to tenant and route; reject payload mismatch.
- Cursor history uses stable (timestamp, ID) ordering and tenant filtering.
- Outbox worker delivers broker events at least once with deduplication identifiers. Webhooks have signed payloads, bounded retries, timeouts, secret rotation policy, destination validation.
- Daily reconciliation checks per-currency balances, posting totals, account projections, and incomplete operations without silently changing history.
- API: health/ready/metrics; auth register/login/refresh; account create/get/balance; transfer create/get; account transactions; webhook register; auditor/admin audit query.
- API and worker graceful shutdown; pgx/no ORM; migrations; env config; slog/request IDs; tracing; Prometheus; body and request limits.
- Full file tree and file-by-file descriptions; SQL tables/constraints/indexes; architecture and transfer sequence Mermaid diagrams; ADRs; threat model; runbook; OpenAPI.
- At least 12 milestones: domain/Money, schema, tenant model, auth, accounts/funding, transfers/locking, idempotency, history, outbox/broker, webhooks, audit/reconciliation, telemetry/deployment, final quality gate.
- Unit and testcontainers integration tests; parallel transfer invariant test; domain/service coverage target >=70%; non-root Docker; compose API/worker/Postgres/broker; Make; GitHub CI; lint config.

## Delivery checklist

- [x] Plan exists before chapter authoring.
- [x] README: roadmap, per-chapter hours, minimum Go, skills checklist.
- [x] 00: chapter, examples, tasks, project, build/vet/test/race, output checks.
- [x] 01: chapter, examples, tasks, project, build/vet/test, output checks.
- [x] 02: chapter, examples, tasks, project, build/vet/test/race, output checks.
- [x] 03: chapter, examples, tasks, project, build/vet/test/race, output checks.
- [x] 04: chapter, examples, tasks, project, build/vet/test/race, output checks.
- [x] 05: chapter, examples, tasks, project, build/vet/test/race, output checks.
- [x] 06: chapter, examples, tasks, project, build/vet/test/race, output checks.
- [x] 07: chapter, examples, tasks, project, build/vet/test/race, snippet mirror, output checks.
- [x] 08: chapter, examples, tasks, project, build/vet/test/race, snippet mirror, output checks.
- [x] 09: chapter, examples, tasks, project, build/vet/test/race, snippet mirror, output checks.
- [x] 10: chapter, examples, tasks, project, build/vet/test/race, snippet mirror, output checks.
- [x] 11: chapter, examples, tasks, project, build/vet/test/race, fuzz, coverage, Testcontainers integration.
- [x] 12: chapter, examples, tasks, project, build/vet/test/race, snippet mirror, output checks.
- [x] 13: chapter, examples, tasks, project, build/vet/test/race, snippet mirror, HTTP checks.
- [x] 14: chapter, examples, tasks, project, Go 1.23.12 build/vet/test/race, snippet mirror, PostgreSQL 16 Testcontainers integration. Native PostgreSQL via DATABASE_URL: unverified in this environment (variable absent; no native server/client).
- [x] 15: chapter, examples, tasks, project, Go 1.23.12 build/vet/test/race, snippet mirror, telemetry/health/readiness checks. Test exporter used; external collector export unverified by design.
- [x] 16: chapter, examples, tasks, project, Go 1.23.12 build/vet/test/race, snippet mirror, example outputs, authorization and refresh replay checks.
- [x] 17: chapter, examples, tasks, project, Go 1.23.12 build/vet/test/race, five snippets/outputs; idempotency and failed-publication retention verified.
- [x] 18: chapter, examples, tasks, project, Go 1.23.12 build/vet/test/race, snippet mirror, benchmark comparison and CLI output.
- [x] 19: chapter, examples, tasks, project, Go 1.23.12 build/vet/test/race, snippet mirror, Docker Compose health/version smoke. Remote GitHub Actions, golangci-lint, and govulncheck service execution are unverified in this environment.
- [x] 20: capstone spec, implementation, Go 1.23.12 build/vet/test/race, Testcontainers integration (including 100 parallel transfers), domain/service coverage, snippet mirror, alternate-port Compose smoke, API idempotency/balance/history smoke. Native DATABASE_URL path and remote CI/vulnerability scans remain unverified in this environment.
- [x] Final audit: repository-wide verify.sh, snippet mirror check, capstone integration/race, example outputs, local-link audit, and Compose/API smoke completed. Native PostgreSQL via DATABASE_URL, remote GitHub Actions, golangci-lint, and govulncheck execution remain unverified in this environment.

## Verification log

Initial system toolchain: Go 1.27.5-X:nodwarf5 on Linux/amd64. Proxy access succeeded and Go 1.23.12 was downloaded and used for Chapter 00 verification. Docker server 29.10.2 is reachable. PostgreSQL executables are not on PATH; use Docker/Testcontainers or DATABASE_URL for integration. Mark any unavailable service check unverified. Chapter 00 passed Go 1.23.12 build, vet, test, and race checks across its modules; snippet mirror checking passed. Chapter 01 examples, starter, task references, and project passed Go 1.23.12 build, vet, test, and race checks; all seven fenced Go snippets match mapped files; example outputs were run.

Chapter 02 Functions: examples, learner starter, task references, and pricing calculator passed the full module build/vet/test/race sweep with Go 1.23.12. All five fenced Go snippets match mapped files; example output and both discount-threshold CLI cases were run. Verification disables VCS stamping because this workspace has no usable Git metadata.

Chapter 03 Collections and Text: examples, learner starter, task references, and Word-Frequency CLI passed the full module build/vet/test/race sweep with Go 1.23.12. All five fenced Go snippets match mapped files; all example outputs and three CLI report cases were run, including Unicode input, count tie ordering, and top-N.

Chapter 04 Structs, Methods and Pointers: examples, learner starter, task references, and Inventory Manager passed the full module build/vet/test/race sweep with Go 1.23.12. All five fenced Go snippets match mapped files; examples and a scripted inventory session were run, including a rejected overdrawn stock adjustment and sorted listing.

Chapter 05 Interfaces and Composition: examples, learner starter, task references, and Payment-Method Simulator passed the full module build/vet/test/race sweep with Go 1.23.12. All five fenced Go snippets match mapped files; examples and card/bank/credit CLI scenarios were run. Simulator substitution is tested with a fake PaymentMethod.

Chapter 06 Error Handling: examples, learner starter, task references, and File-Based Expense Tracker passed the full module build/vet/test/race sweep with Go 1.23.12. All five fenced Go snippets match mapped files; examples and add/list/total CLI behavior were run. Tests cover joined validation, wrapped filesystem/parse causes, CSV round-trip, and total overflow.

Chapter 07 Packages, Modules and Project Layout: examples, learner starter, task references, and Shipping Quote library/CLI passed Go 1.23.12 build, vet, test, and race checks. Four chapter snippets match mapped files. The reference CLI produced quote_cents=400 for local service at 800 grams. The module verifies exported API use through an external-package test.

Chapter 08 Generics: five snippets matched mapped files and all example output was run. The collections starter and reference passed Go 1.23.12 build, vet, test, and race checks. Tests cover zero-value set/stack behavior, named comparable keys, mutation independence, and ordering.

Chapter 09 Concurrency Foundations: six snippets matched mapped files and outputs were run. The bounded URL checker starter and reference passed Go 1.23.12 build, vet, test, and race checks. Local httptest coverage verifies order, status, cancellation, malformed URLs, and the worker concurrency ceiling; no public network was required.

Chapter 10 Concurrency Patterns: six snippets matched and all outputs were run. The x/sync v0.12.0 dependency declares Go 1.23.0. The log pipeline starter and reference passed Go 1.23.12 build, vet, test, and race checks. JSONL smoke output matched the documented counts for valid and invalid events.

Chapter 11 Testing: five snippets matched; examples, currency starter, and reference passed Go 1.23.12 build/vet/test/race. The currency reference fuzzed for two seconds and passed, and benchmark output was recorded. Testcontainers v0.38.0 declares Go 1.23.0; its opt-in PostgreSQL 16 integration test ran against Docker 29.10.2 and passed a SQL query. go mod verify passed.

Chapter 12 Standard Library Essentials: six snippets matched; examples, reporter starter, and reference passed Go 1.23.12 build/vet/test/race. All example outputs were run, including strict JSON, the fixed time-zone/monotonic case, structured logging, sorted service names, and embedded text. Both reporter formats matched documented counts and the text golden fixture.

Chapter 13 Building HTTP Services: five snippets matched; examples, notes starter, and reference passed Go 1.23.12 build/vet/test/race. Tests cover CRUD, strict/oversized requests, request IDs, and parallel unique IDs. Example outputs and a local server health/create/fetch smoke flow passed; the server stopped gracefully. OpenAPI route coverage was reviewed.

Chapter 14 Databases: four Go snippets matched. Examples, learner starter, and reference passed Go 1.23.12 build/vet/test/race. Pool, parameter, and transaction outputs matched. Both opt-in PostgreSQL 16 Testcontainers checks passed against Docker 29.10.2, including repository CRUD after applying the migration. Native PostgreSQL via DATABASE_URL remains unverified in this environment because DATABASE_URL is absent and native PostgreSQL tools are unavailable. pgx v5.7.6 and Testcontainers v0.38.0 are pinned in Go 1.23 modules.

Chapter 15 Configuration, Logging and Observability: five Go snippets matched and outputs were checked. Examples, observable-notes starter, and reference passed Go 1.23.12 build/vet/test/race. Tests verify config defaults/validation, request IDs, bounded Prometheus labels, JSON request logs, readiness behavior, and an in-memory exported OpenTelemetry span. External OTLP collector export is unverified because the reference intentionally wires no exporter.

Chapter 16 Security and Authentication: five Go snippets matched and outputs were run. The auth-service starter, examples, and reference passed Go 1.23.12 build/vet/test/race. Tests cover Argon2id credentials, generic login failures, validated JWTs, role denial, strict JSON, 413 request-size handling, refresh-token rotation, and concurrent single-use replay. JWT v5.2.2 and x/crypto v0.37.0 dependencies were checked against the Go 1.23 floor. Persistent sessions, production rate limiting, key-manager integration, and external govulncheck scanning are unverified in this environment / production extensions.

Chapter 17 Architecture: all three modules passed Go 1.23.12 build/vet/test/race. Five examples ran with expected output. Reference tests verify replay, payload conflict, atomic single outbox event, failure retention, and successful acknowledgment. Database-backed delivery is a capstone concern.


Chapter 19 Shipping Go: Go 1.23.12 build/vet/test/race passed for starter, reference, and examples. Snippets and outputs matched. Multi-stage images built, Compose health/version smoke passed; the default host port was occupied, so the final smoke used temporary host ports. Remote CI, lint, and vulnerability services are unverified in this environment.

Chapter 20 Ledgerly: capstone implementation builds and passes Go 1.23.12 build/vet/test/race. Testcontainers PostgreSQL integration passed normally and under race, covering versioned migrations, funding idempotency, customer funding history, 100 parallel transfers with 50 successes and no overdraft, balanced postings, replay, and payload conflict. Domain coverage is 100% and service coverage is 90%. Snippets and outputs matched. Compose built and ran API, worker, PostgreSQL, and NATS; /health, /ready, registration/login, account funding, transfer replay/conflict, balances, and cursor history passed using temporary host ports because 5432 was occupied. Native DATABASE_URL testing, remote CI, golangci-lint, and govulncheck execution are unverified in this environment.

Final audit: scripts/verify.sh and scripts/check-snippets.sh passed across the repository. All Go modules build, vet, test, and race-check successfully under Go 1.23.12. Local chapter links and expected runnable outputs were checked.
