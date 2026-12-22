# Go Masterclass

A written course for programmers who know basic programming but are new to Go, with runnable examples, exercises, project specifications, and reference implementations.

**Status:** educational course and reference projects; not a production framework. Ledgerly must not be used to hold or move real funds.

## Prerequisites

- Basic programming concepts: variables, loops, functions, and command-line use.
- Go 1.23 or later. Modules declare Go 1.23; the audit toolchain is Go 1.23.12. Go 1.23 is now outside upstream security support, so use a currently supported Go release for maintained deployments.
- Git and a terminal. Docker is useful for integration and capstone work. PostgreSQL can alternatively be installed natively and tested through DATABASE_URL.
- Python 3 for the snippet and link check scripts.
- govulncheck for the full vulnerability gate; install it with make install-tools.

## Quick start

Install Go 1.23.12 or later and Python 3. From the repository root, run a reference CLI:

~~~bash
cd solutions/ch01/project
go test ./...
go run . c-to-f 20
~~~

The stable output line is:

~~~text
20 C = 68 F
~~~

The Go test summary varies by Go version and cache state. To check every module and course snippet, return to the course root and run make check after installing govulncheck.

## How to study

Read chapters in order. Type examples and predict output before running them. Complete each mid-chapter task before moving on; solutions are under solutions/. Build each chapter project using its file tree and milestones, then compare with the reference. Do not read solutions first: practice decomposition and debugging.

From a module directory, use gofmt, go test, go vet, and go build. Run go test -race for concurrent programs. At the course root, make check runs format, build, vet, test, race, vulnerability, link, and snippet checks across modules. Integration tests are opt-in and need Docker or a configured native PostgreSQL service; exact commands are in VERIFY_LOCALLY.md.

## Roadmap and estimated time

| Chapter | Subject | Estimated hours |
|---|---|---:|
| 00 | Setup and tooling | 4–6 |
| 01 | Language basics | 6–8 |
| 02 | Functions | 6–8 |
| 03 | Collections and text | 8–10 |
| 04 | Structs, methods, pointers | 6–8 |
| 05 | Interfaces and composition | 8–10 |
| 06 | Error handling | 6–8 |
| 07 | Packages, modules, layout | 6–8 |
| 08 | Generics | 6–8 |
| 09 | Concurrency foundations | 10–14 |
| 10 | Concurrency patterns | 10–14 |
| 11 | Testing | 10–14 |
| 12 | Standard library essentials | 10–14 |
| 13 | HTTP services | 12–16 |
| 14 | Databases | 12–16 |
| 15 | Configuration and observability | 8–12 |
| 16 | Security and authentication | 12–16 |
| 17 | Architecture and patterns | 10–14 |
| 18 | Performance and debugging | 10–14 |
| 19 | Shipping Go | 8–12 |
| 20 | Ledgerly fintech capstone | 80–120 |

Expected total: roughly 240–300 focused hours, depending on prior experience and stretch goals.

## After the course, you should be able to

- Read Go packages and documentation, understand module/version boundaries, and write formatted idiomatic code.
- Model domain data with structs, methods, interfaces, generics where appropriate, and explicit error behavior.
- Write tests using tables, fakes, HTTP test servers, fuzzing, benchmarks, and race detection.
- Build bounded concurrent programs with cancellation and clear ownership.
- Implement JSON HTTP services with validation, middleware, timeouts, and graceful shutdown.
- Use PostgreSQL safely with parameterized SQL, transactions, migrations, and concurrency controls.
- Apply tenant authorization, credential handling, observability, and operational limits.
- Diagnose performance using benchmarks, profiles, traces, and a debugger before optimizing.
- Build containers and CI workflows and explain deployment, release, and rollback concerns.
- Design and verify a double-entry ledger service with integer money, idempotency, audit trails, and reconciliation.

## Repository map

- COURSE_PLAN.md: curriculum and delivery checklist.
- PROGRESS.md: chapter verification and environment issues.
- chapters/: written lessons.
- projects/: learner project workspaces/specifications.
- solutions/: runnable examples, task references, and project implementations.
- capstone/ledgerly/: fintech capstone reference service.
- scripts/: repository-wide verification and snippet/link checks.

## Learner starters and roadmap

Files in projects/ are learner workspaces. Some compile while intentionally omitting the chapter's behavior; their README and matching chapter explain the exercise. These are course exercises, not production components:

- **EDU-01 — Implement chapter 02–06 starters:** pricing, word frequency, inventory, payment strategies, and expense persistence/CLI.
- **EDU-02 — Implement chapter 08–10 starters:** generic collections, bounded URL checker, and streaming log pipeline.
- **EDU-03 — Implement chapter 11–16 starters:** currency arithmetic, CSV reporter, notes HTTP API, PostgreSQL notes API, observability, and authentication service.

The specifications and complete reference implementations are under chapters/ and solutions/. The starter code is deliberately not marked as complete software.

## Run tests

~~~bash
make install-tools
make check
~~~

Integration checks that create disposable Docker containers:

~~~bash
cd solutions/ch11/examples && RUN_TESTCONTAINERS=1 go test ./...
cd solutions/ch14/examples && RUN_TESTCONTAINERS=1 go test ./...
cd solutions/ch14/project && RUN_TESTCONTAINERS=1 go test ./...
cd solutions/ch15/project && RUN_TESTCONTAINERS=1 go test ./...
cd capstone/ledgerly && go test -tags=integration ./tests/integration
~~~

Each command is run from the course root; each line changes into its module before testing. The sequence leaves the shell in the last module. Native PostgreSQL alternatives and cleanup notes are in VERIFY_LOCALLY.md.

## Configuration

Ledgerly reads DATABASE_URL, JWT_SECRET, and WEBHOOK_ENCRYPTION_KEY; see its README for Compose defaults and required lengths. Compose values are local-development credentials and must not be reused in a deployed environment. Other projects document their own flags and environment variables in their project README.

## Known limitations and unverified items

- Go 1.23 is the declared compatibility floor but is no longer upstream-supported. The compatibility build was tested with Go 1.23.12; choose a supported Go release for deployment.
- Native PostgreSQL through DATABASE_URL has not been tested because this environment has no configured DATABASE_URL; disposable PostgreSQL integration tests use Testcontainers.
- GitHub-hosted Actions, Windows/macOS execution, and external OTLP collector export are not verified by local execution.
- The chapter projects are educational starters. Ledgerly is a learning reference, not a system approved for real funds.
- Exact check results and environment commands are recorded in AUDIT_REPORT.md and VERIFY_LOCALLY.md.

## Contributing and license

See CONTRIBUTING.md for the verified quality gate and LICENSE for the course license. The full curriculum and progress record are in COURSE_PLAN.md and PROGRESS.md.
