# Course build progress

## Environment check

Checked on 2026-12-23 from the Masterclasses workspace. Earlier Docker and container probes from 2026-12-21 are retained for history, but the current daemon check differs as noted below.

| Check | Result | Notes |
|---|---|---|
| Node.js | Host v26.14.0; pinned v26.15.1 runtime available in `/tmp` | Official Linux x64 archive checksum matched the published SHA-256. Runtime reports v26.15.1 and bundled npm v11.21.3. |
| npm | Host v12.2.3; pinned runtime npm v11.21.3 | Chapter and workspace checks were run with the pinned runtime and bundled npm. |
| npm registry | Reachable | `npm ping` returned PONG (634 ms) during this environment check. |
| Docker daemon | Available on 2026-12-23 | Default context, server 29.10.2; Chapter 28 Compose lab passed after daemon startup. |
| PostgreSQL | Not installed or reachable locally | Host `psql`, `postgres`, and `pg_isready` are absent; port 5432 is not reachable. PostgreSQL 18.7 is listed in pacman metadata but was not installed. The earlier temporary-container probe succeeded on 2026-12-21. |
| NATS server | Binary obtainable; service not running | Downloaded the official Linux x64 NATS server v2.15.4 archive to `/tmp`; `nats-server --version` passed. Port 4222 is not reachable. The earlier temporary JetStream-container probe succeeded on 2026-12-21. |
| Selected package metadata | Current registry results | TypeScript 7.1.2 requires Node >=16.20; Express 5.3.0 requires Node >=18; Nest core 12.7.4 requires Node >=20. All include Node 26. |

## Handoff state

- Current chapter: 29 Ledgerly Fintech Capstone. Chapters 00–29 are complete and verified to the extent stated in the checklist.
- Completed: Chapters 00–09, chapter tasks and references, course plan, README/root configuration, and npm lockfile.
- Chapter 09 checks under Node v26.15.1: 16 project/task tests, lint, Prettier, syntax build, CLI output, 16 stored example outputs, 8 chapter-linked snippets, and 3 isolated intentional failures passed.
- Chapter 10 checks under Node v26.15.1: 3 project tests, lint, Prettier, syntax build, CLI output (`accepted=2 malformed=1`), 142 stored example outputs, and 135 linked snippets passed. The streaming NDJSON project was verified with its fixture; external services are not required.
- Chapter 11 checks under Node v26.15.1: 4 project tests, lint, Prettier, syntax build, 100% line/branch/function coverage, 142 stored example outputs, and 135 linked snippets passed. The clear-bucket behavior was added after coverage identified it as untested.
- Chapter 12 checks under Node v26.15.1: strict typecheck, 14 Vitest tests, lint, Prettier, TypeScript build, 142 stored example outputs, and 135 linked snippets passed. A mismatched Markdown fence in the theory section was corrected.
- Chapter 13 checks under Node v26.15.1: strict typecheck, 6 Vitest tests covering all payment states, lint, Prettier, TypeScript build, 143 stored example outputs, and 136 linked snippets passed. Added a runnable structural typing/satisfies example.
- Chapter 14 checks under Node v26.15.1: strict typecheck, 4 Vitest tests, lint, Prettier, TypeScript build, 143 stored example outputs, and 136 linked snippets passed. Added listener-order and compile-time invalid-event contract tests.
- Chapter 15 checks under Node v26.15.1: strict typecheck, 8 Vitest tests, lint, Prettier, TypeScript build, 143 stored example outputs, and 136 linked snippets passed. Result, branded Money, checked arithmetic and bigint serialization are covered.
- Chapter 16 checks under Node v26.15.1: strict typecheck, 10 Vitest tests, lint, Prettier, TypeScript build, 147 stored example outputs, and 140 linked snippets passed. Added runnable declaration-erasure, NodeNext `.js` import, CommonJS `createRequire`, and compiler-erasure experiments; added stepwise output puzzles for module contracts, interop, and project/compiler behavior; added the missing diagnostics task reference. `scripts/check-expected.sh` required execution outside the sandbox because `tsx` creates an IPC socket.
- Full root verification now passes under Node v26.15.1: workspace typecheck, tests, lint, format checks, build, 150 expected outputs, and 143 linked snippets. Ledgerly domain coverage is 96.47% line coverage. A real PostgreSQL integration test passed for concurrent transfers, stable locking, insufficient-funds serialization, idempotent replay, mismatch conflict, and final balances.
- Current environment: host Node v26.14.0/npm v12.2.3; exact course runtime in `/tmp` is Node v26.15.1/npm v11.21.3. npm registry is reachable. Docker works; temporary PostgreSQL 18.7 and NATS 2.15.4 containers were removed after verification.
- Decisions: ESM throughout; npm workspaces; Node 26 LTS baseline pinned to 26.15.1; TypeScript 6.0.3 is pinned because typescript-eslint 8.77.0 accepts TypeScript below 6.1 while registry latest 7.1.2 is outside that peer range. This compatibility deviation is documented. Use tsx for development and tsc for builds; strict flags from the brief; Express 5.3.0; Nest core 12.7.4; Vitest for TypeScript/Express and Jest for Nest; PostgreSQL/pg/Drizzle; jose for JWT; bigint minor units; in-memory adapters where external services are unavailable.
- Open issues: the final theory/template audit and README roadmap review are bookkeeping follow-ups. Root package uses @prometheus-io/client 0.16.1; the previously observed npm audit reported four moderate vulnerabilities, including the Jest tree. Earlier chapter notes retain their stated extension limits: Chapter 19's separate adapter, Chapter 20's collector integration, Chapter 22's Testcontainers path, Chapter 24's Drizzle adapter, and Chapter 25's throttler integration are not part of the verified happy-path checks. Nest Jest runs use Node's experimental VM modules flag and emit Node's experimental warning.
- Verification policy: do not mark a chapter complete until its examples and project checks pass. Do not report skipped or service-blocked checks as passed.

## Chapter checklist

- [x] 00 Setup and Tooling — checks passed under Node 26.15.1.
- [x] 01 Values, Types and Operators — checks passed under Node 26.15.1.
- [x] 02 Variables, Scope, Hoisting and the TDZ — checks and isolated failures passed.
- [x] 03 Functions, Closures and this — checks passed.
- [x] 04 Objects, Prototypes and Classes — checks passed.
- [x] 05 Arrays, Collections, Iteration and Text — checks passed.
- [x] 06 Modules and Packages — checks passed.
- [x] 07 Error Handling and Debugging — checks passed.
- [x] 08 The Event Loop and Asynchronous JavaScript — checks passed; 15 output puzzles verified.
- [x] 09 Promises, async/await and Concurrency Patterns — 16 project/task tests, lint, format, build, CLI output, 16 expected outputs, 8 linked snippets and 3 intentional failures passed under Node 26.15.1. Root verify is blocked by unrelated Ledgerly type errors.
- [x] 10 Node.js Essentials — 3 project tests, lint, format, build, CLI fixture, 142 stored outputs and 135 linked snippets passed under Node 26.15.1.
- [x] 11 Testing and Quality Tooling for JavaScript — 4 project tests, lint, format, build, 100% line/branch/function coverage, 142 stored outputs and 135 linked snippets passed under Node 26.15.1.
- [x] 12 From JavaScript to TypeScript — strict typecheck, 14 Vitest tests, lint, format, build, 142 stored outputs and 135 linked snippets passed under Node 26.15.1.
- [x] 13 The Core Type System — strict typecheck, 6 Vitest tests, lint, format, build, 143 stored outputs and 136 linked snippets passed under Node 26.15.1.
- [x] 14 Functions, Objects, Classes and Enums in TypeScript — strict typecheck, 4 Vitest tests, lint, format, build, 143 stored outputs and 136 linked snippets passed under Node 26.15.1.
- [x] 15 Generics and Type-Level Programming — strict typecheck, 8 Vitest tests, lint, format, build, 143 stored outputs and 136 linked snippets passed under Node 26.15.1.
- [x] 16 TypeScript in the Real World — strict typecheck, 10 tests, lint, format, build, 147 expected outputs and 140 snippets verified under Node 26.15.1.
- [x] 17 HTTP and Node Servers from Scratch — typecheck, 3 tests, lint, format, build, expected outputs and snippets passed.
- [x] 18 Express in Depth — typecheck, 4 tests, lint, format, build, expected output and snippets passed.
- [x] 19 Databases with Express — typecheck, 4 tests, lint, format, build, expected output and snippets passed; database integration is explicitly unverified.
- [x] 20 Configuration, Logging and Observability — typecheck, 5 tests, lint, format, build, expected output and snippets passed.
- [x] 21 Security and Authentication — typecheck, 5 tests, lint, format, build, expected output and snippets passed.
- [x] 22 Testing and Architecture of Express Services — typecheck, 4 tests, lint, format, build, expected output and snippets passed; integration extensions explicitly unverified.
- [x] 23 NestJS Foundations and Theory — typecheck, Jest test, lint, format, build, expected output and snippets passed.
- [x] 24 Nest: Data, Validation and Configuration — typecheck, Jest test, lint, format, build, expected outputs and snippets passed; database integration explicitly unverified.
- [x] 25 Nest: Authentication and Authorization — typecheck, 2 Jest HTTP tests, lint, format, build, expected output and snippets passed; throttler integration explicitly unverified under Jest ESM.
- [x] 26 Nest: Advanced Topics — chapter reviewed; strict typecheck, 7 Jest tests, lint, Prettier, build, 150 stored expected outputs, and 143 linked snippets pass under Node 26.15.1. NATS/Redis/PostgreSQL integration is written, unverified in this environment.
- [x] 27 Performance and Debugging Node Services — typecheck, lint, Prettier, build, 3 Jest tests, and CLI output passed; all 150 stored outputs and 143 linked snippets verified under Node 26.15.1.
- [x] 28 Shipping Node/TypeScript — Node 26.15.1: typecheck, 2 node:test tests, lint, Prettier, build, Compose config, 150 stored outputs and 143 linked snippets passed. Corrected PostgreSQL 18 mount and bounded readiness queries. Docker build and startup passed; both processes ran as UID 1000, health stayed 200 while readiness went 200 → 503 → 200 across a database restart, and both exited 0. JetStream started; the stub worker does not consume messages.
- [x] 29 Ledgerly Fintech Capstone — guide, project specification, canonical solution reference, migrations, roles, domain invariants, API/worker, generated OpenAPI, Docker/Compose, NATS startup, domain/application tests, auth refresh-rotation test, reconciliation test, and real PostgreSQL concurrent transfer/idempotency integration passed. Docker image rebuild, migration, API/worker readiness, and clean shutdown passed on 2026-12-23.
