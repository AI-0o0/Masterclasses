# Go Masterclass

A written course for programmers who know basic programming but are new to Go. It teaches the language and engineering habits needed to build and maintain backend services. Chapters explain concepts, show runnable examples, assign practice tasks, and give project specifications with reference solutions.

## Prerequisites

- Basic programming concepts: variables, loops, functions, and command-line use.
- Go 1.23 or later. Go 1.23 is the compatibility floor; dependencies may require higher, which will be documented before adoption.
- Git and a terminal. Docker is useful for integration and capstone work. PostgreSQL can alternatively be installed natively and tested through DATABASE_URL.

## How to study

Read chapters in order. Type examples and predict output before running them. Complete each mid-chapter task before moving on; solutions are under solutions/. Build the chapter project using its file tree and milestones, then compare with the reference. Do not read solutions first: practice decomposition and debugging.

From a module directory, use gofmt -w ., go test ./..., go vet ./..., and go build ./.... Run go test -race ./... for concurrent programs. From this repository, scripts/verify.sh checks every Go module; scripts/check-snippets.sh checks that chapter Go examples have files under solutions examples directories.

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
- Apply tenant authorization, secure credential handling, observability, and operational limits.
- Diagnose performance using benchmarks, profiles, traces, and a debugger before optimizing.
- Build containers and CI workflows and explain deployment, release, and rollback concerns.
- Design and verify a double-entry ledger service with integer money, idempotency, audit trails, and reconciliation.

## Repository map

- COURSE_PLAN.md: curriculum and delivery checklist.
- PROGRESS.md: active chapter, decisions, and environment issues.
- chapters/: written lessons.
- projects/: learner project workspaces/specifications.
- solutions/: runnable examples, task references, and project implementations.
- capstone/ledgerly/: fintech capstone specification and reference service.
- scripts/: repository-wide verification and snippet checks.

## Tool and environment status

Minimum Go version is 1.23. The Go module proxy check succeeded. Docker is installed but its daemon is not reachable in the authoring environment; Docker/Testcontainers checks are therefore unverified until a daemon is available. PostgreSQL binaries were not present on PATH at initial inspection. Native PostgreSQL tests use DATABASE_URL when a server is available.

Read COURSE_PLAN.md for complete chapter scope and completion criteria. PROGRESS.md records current work. The capstone is last because it combines language, architecture, security, data integrity, concurrency, and operations.
