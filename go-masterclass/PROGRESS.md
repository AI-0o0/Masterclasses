# Course progress

## Current chapter

Course complete. Chapters 19 and 20 and the final audit are verified; see the checklist and chapter log for environment-limited checks.

## Completed

- Created the full outline and delivery checklist before authoring chapters.
- Confirmed GOPROXY=https://proxy.golang.org go list -m go@1.23.0 succeeds.
- Set Go 1.23 as the compatibility floor.
- Added repository verification and snippet mirror requirements.
- Confirmed Go 1.23.12 can be downloaded and invoked through GOTOOLCHAIN.
- Confirmed Docker daemon is reachable; Docker CLI reports server 29.10.2.
- Confirmed PostgreSQL executables are not on PATH; use Docker/Testcontainers when needed and DATABASE_URL for native service testing.
- Wrote README and Chapter 00; added task/project references and verification scripts.
- Completed Chapter 01, three task references, Unit Converter starter/reference, and six runnable example programs plus the test example.
- Completed Chapter 02, three task references, Configurable Pricing Calculator starter/reference, and five runnable examples. The project uses bounded integer-cent arithmetic and a tiered discount closure.
- Verified every module with Go 1.23.12 build, vet, test, and race checks; ran example programs and checked converter output.
- Ran the Chapter 02 example programs and both documented discount-threshold CLI scenarios. All five chapter Go snippets match mapped sources.
- Completed Chapter 03 with three task references, Word-Frequency CLI starter/reference, and five runnable examples covering slice storage, aliasing, maps, UTF-8, and text parsing.
- Ran all Chapter 03 examples and documented CLI cases. Full Go 1.23.12 build/vet/test/race sweep and snippet mirror check passed.
- Completed Chapter 04 with three task references, Inventory Manager starter/reference, and five runnable examples covering struct tags, receivers, zero-value setup, pointers, and methods.
- Ran all five Chapter 04 examples and a scripted inventory session. Full Go 1.23.12 build/vet/test/race sweep and snippet mirror check passed.
- Completed Chapter 05 with three task references, Payment-Method Simulator starter/reference, and five runnable examples covering implicit interfaces, Reader/Writer, embedding, assertions/type switches, and typed nil.
- Ran all five Chapter 05 examples and card, bank, and credit simulator cases. Full Go 1.23.12 build/vet/test/race sweep and snippet mirror check passed.
- Completed Chapter 06 with three task references, Expense Tracker starter/reference, and five runnable examples covering sentinel/custom errors, joining, wrapping context, and panic recovery boundaries.
- Ran the Chapter 06 examples and add/list/total CLI flow. Full Go 1.23.12 build/vet/test/race sweep and snippet mirror check passed; tests verify errors.Is/errors.As chains, CSV round-trip, and integer overflow rejection.
- Completed Chapter 07 with package/module/version guidance, workspaces/vendoring, three task references, and a shipping library/CLI starter plus reference implementation. Four runnable examples mirror their chapter snippets. Go 1.23.12 build/vet/test/race and snippet checks passed; local 800-gram quote printed quote_cents=400.
- Completed Chapter 08 with type-parameter, constraints, comparable-set, cmp.Ordered, and domain-type examples. The generic collections library starter/reference and three task references are in place. Five snippets mirror exactly; all outputs and module build/vet/test/race checks passed under Go 1.23.12.
- Completed Chapter 09 with goroutine, channel, select, mutex, Once/atomic, cancellation, and leak examples. The bounded URL checker starter/reference and three task references are in place. Six snippets and expected outputs checked; Go 1.23.12 build/vet/test/race passed with local HTTP fixtures and a measured worker limit.
- Completed Chapter 10 with context budgets, errgroup, weighted semaphore, rate limiting, retry, and pipeline examples. Confirmed x/sync v0.12.0 declares Go 1.23.0. The bounded JSONL log pipeline starter/reference and task references pass Go 1.23.12 build/vet/test/race; six snippets and expected output checked.
- Completed Chapter 11 with table tests, fakes/helpers, httptest, fuzzing, benchmarks, coverage, goldens, and Testcontainers. Five snippets matched. Go 1.23.12 build/vet/test/race passed for examples and currency starter/reference; fuzzing found no failure. The opt-in PostgreSQL test passed against Docker using Testcontainers v0.38.0; module checksum verification passed.
- Completed Chapter 12 with io/bufio, strict JSON and custom marshaling, time-zone/monotonic behavior, slog/flag, regexp/sort/slices/maps, and embed. Six examples and the CSV-to-JSON/text reporter starter/reference are in place. Go 1.23.12 build/vet/test/race and snippet checks passed; CLI and example outputs were exercised.
- Completed Chapter 13 with Go 1.22+ routes, strict size-limited JSON, middleware, timeouts/shutdown, httptest, and OpenAPI. Five snippets matched. Go 1.23.12 build/vet/test/race passed for examples and notes starter/reference; CRUD, invalid request, concurrency, and local curl smoke checks passed.
- Completed Chapter 14 with database/sql pool setup, parameterized SQL, N+1 removal, transaction/isolation guidance, migrations, pgx repositories, sqlc, and Testcontainers. Added three task references plus a persistent notes project starter/reference. Four snippets matched; all three modules passed Go 1.23.12 build/vet/test/race. Both explicit PostgreSQL 16 Testcontainers integration tests passed against Docker 29.10.2. Native PostgreSQL with DATABASE_URL is unverified in this environment because DATABASE_URL and native PostgreSQL binaries are absent.
- Completed Chapter 15 on validated configuration, structured slog/request IDs, bounded Prometheus metrics, readiness/liveness, and OpenTelemetry propagation. Five examples match snippets. Starter and reference passed Go 1.23.12 build/vet/test/race. Tests cover config, HTTP readiness, request correlation, bounded labels, logs, and in-memory span export. External collector export is intentionally unverified because no exporter is configured.

- Completed Chapter 19 with container, Compose, Makefile, CI, release metadata, and Kubernetes guidance. Go 1.23.12 repository verification passed; Docker images built and a Compose health/version smoke passed using temporary host ports.
- Completed Chapter 20 Ledgerly with versioned migrations, tenant auth/RBAC, integer Money, idempotent funding/transfers, immutable double-entry postings, JetStream outbox, encrypted webhook secrets, reconciliation ticker, API/worker shutdown, OpenAPI, deployment docs, and integration tests. Testcontainers passed normally and under race; 100 parallel transfers produced exactly 50 successes and balanced postings. Compose/API smoke passed with temporary ports.
- Final repository audit passed scripts/verify.sh and scripts/check-snippets.sh under Go 1.23.12.

## Decisions

- Chapter 16 uses an in-memory authentication reference to isolate protocol behavior. Persistent sessions and production key management are explicit limitations. All associated Go 1.23.12 build/vet/test/race checks, five snippet mirrors/outputs, RBAC, strict decoding, and concurrent refresh replay tests passed.

- Modules declare Go 1.23 unless an approved dependency requires newer; inspect dependency go directives first.
- PostgreSQL integration may use Docker/Testcontainers because Docker is reachable; native PostgreSQL integration reads DATABASE_URL. Mark unavailable service checks unverified.
- Ledgerly uses NATS JetStream; webhook secrets are encrypted at rest; cmd/worker schedules reconciliation with a ticker.
- Chapters are written sequentially and verified before the next begins.
- Verification sets -buildvcs=false because this workspace does not contain usable Git metadata; Go 1.23.12 remains the checked compatibility floor.

## Open issues

- Docker Compose and Testcontainers are verified. The default Ledgerly host port 5432 was occupied, so Compose smoke used temporary host ports; the configured defaults remain documented. Native DATABASE_URL testing remains unverified in this environment.
- PostgreSQL binaries are not on PATH; integration is unverified until DATABASE_URL points to a reachable instance.
- The system Go is 1.27.5, but GOTOOLCHAIN downloaded and ran Go 1.23.12 for verified compatibility checks. A separately installed system Go 1.23 binary is not required for current verification.

## Chapter log

| Chapter | State | Verification |
|---|---|---|
| 00 Setup and Tooling | Complete | Go 1.23.12 build/vet/test/race passed; snippet mappings and CLI behavior checked. |
| 01 Language Basics | Complete | Go 1.23.12 build/vet/test/race passed; seven snippets matched mapped files; runnable examples and converter output checked. |
| 02 Functions | Complete | Go 1.23.12 build/vet/test/race passed across all modules; five snippets matched; examples and pricing CLI output checked. |
| 03 Collections and Text | Complete | Go 1.23.12 build/vet/test/race passed across all modules; five snippets matched; examples and Unicode/count/top-N CLI outputs checked. |
| 04 Structs, Methods and Pointers | Complete | Go 1.23.12 build/vet/test/race passed across all modules; five snippets matched; examples and stock adjustment/list behavior checked. |
| 05 Interfaces and Composition | Complete | Go 1.23.12 build/vet/test/race passed across all modules; five snippets matched; examples, all payment strategies, and fake interface substitution checked. |
| 06 Error Handling | Complete | Go 1.23.12 build/vet/test/race passed across all modules; five snippets matched; examples, file persistence, wrapped causes, validation joins, and overflow behavior checked. |
| 07 Packages, Modules and Project Layout | Complete | Go 1.23.12 build/vet/test/race passed across all modules; four snippets matched; public API test and quote CLI output checked. |
| 08 Generics | Complete | Go 1.23.12 build/vet/test/race passed for examples, starter, and reference; five snippets and outputs checked. |
| 09 Concurrency Foundations | Complete | Go 1.23.12 build/vet/test/race passed; six snippets/outputs checked; URL checker tests use local fixtures and verify the worker bound. |
| 10 Concurrency Patterns | Complete | Go 1.23.12 build/vet/test/race passed; x/sync v0.12.0 Go floor inspected; six snippets/output and JSONL counts checked. |
| 11 Testing | Complete | Go 1.23.12 build/vet/test/race passed; five snippets checked, currency fuzz/benchmark run, and Testcontainers PostgreSQL integration passed. |
| 12 Standard Library Essentials | Complete | Go 1.23.12 build/vet/test/race passed; six snippets/output checked, report JSON/text CLI and golden fixture passed. |
| 13 Building HTTP Services | Complete | Go 1.23.12 build/vet/test/race passed; five snippets, API tests, and local health/create/fetch smoke flow checked. |
| 14 Databases | Complete | Go 1.23.12 build/vet/test/race passed; four snippets matched; two PostgreSQL 16 Testcontainers integrations passed. DATABASE_URL/native PostgreSQL path unverified in this environment. |
| 15 Configuration, Logging and Observability | Complete | Go 1.23.12 build/vet/test/race passed; five snippets and outputs checked; readiness, bounded metrics, structured request log, ID, and in-memory trace export tests passed. External collector export unverified. |
| 16 Security and Authentication | Complete | Go 1.23.12 build/vet/test/race passed; five snippets and outputs checked; validated JWT claims, strict 413 limit, role denial, refresh rotation, and parallel replay behavior verified. |

| 17 Architecture | Complete | Go 1.23.12 build/vet/test/race for all modules; five snippets/outputs; idempotency and outbox failure retention/acknowledgment verified. |
| 18 Performance and Debugging | Complete | Go 1.23.12 build/vet/test/race passed for starter/reference; five snippets and outputs checked. Three-sample benchmark showed linear 43.8–46.0 ms/op vs map 2.16–3.03 ms/op; map used about 243 KB/op vs 89.8 KB/op. |
| 19 Shipping Go | Complete | Go 1.23.12 build/vet/test/race, snippets, examples, image build, and alternate-port Compose health/version smoke passed. Remote CI/lint/vulnerability services unverified. |
| 20 Ledgerly Capstone | Complete | Go 1.23.12 build/vet/test/race; Testcontainers integration passed normally and under race; domain/service coverage 100%/90%; API/worker/Postgres/NATS Compose and API idempotency/balance/history smoke passed with temporary host ports. Native DATABASE_URL and remote scans unverified. |
| Final audit | Complete | scripts/verify.sh and scripts/check-snippets.sh passed across all Go modules and snippets; local links and runnable outputs checked. |
