# Course build progress

## Environment check

Checked on 2026-12-21 from the Masterclasses workspace.

| Check | Result | Notes |
|---|---|---|
| Node.js | Installed v26.14.0; course baseline v26.15.1 | Official Node release information lists v26.15.1 in the LTS line. The installed runtime is one patch behind. Package engine checks below include Node 26. |
| npm | Host v12.2.3; pinned Node bundles v11.21.3 | Both npm versions were observed. Workspace install and npm ci succeeded with bundled npm 11.21.3. |
| npm registry | Reachable with approved network escalation | npm ping returned PONG in 540 ms. |
| Docker daemon | Working with approved daemon access | Docker client 29.10.1 and server 29.10.2. Initial sandbox query lacked socket permission, approved query succeeded. |
| PostgreSQL | Verified through temporary container | PostgreSQL 18 Alpine image pulled. A temporary server started and pg_isready reported accepting connections. Host psql/pg_isready remain absent. A later psql probe raced with container shutdown and is not counted as a successful query. |
| NATS server | Verified through temporary container | NATS 2 Alpine image pulled. Server 2.15.4 started with JetStream and logged Server is ready. Host nats-server remains absent. |
| Node 26.15.1 exact runtime | Verified through official binary | Downloaded and ran the official Linux x64 Node v26.15.1 distribution in /tmp. Its bundled npm reported 11.21.3. Docker's Node image pull failed because credential decryption timed out, so verification used the official tarball. |
| Selected package metadata | Current registry results | TypeScript 7.1.2 requires Node >=16.20; Express 5.3.0 requires Node >=18; Nest core 12.7.4 requires Node >=20. All include Node 26. |

## Handoff state

- Current chapter: 09 Promises, async/await and Concurrency Patterns.
- Completed: environment probes, course plan, README/root configuration, Chapters 00–08, task material, reference projects and committed npm lockfile.
- Full root verification under Node v26.15.1 passed through Chapter 08: eight workspaces, 26 tests, lint, Prettier, syntax builds, 90 expected-output examples, 89 source-linked snippets, and two isolated intentional JavaScript failures. Chapter 08 contributes 15 event-loop puzzles and three visualizer tests.
- Environment: host Node v26.14.0/npm v12.2.3; exact course runtime installed temporarily from the official Node v26.15.1 distribution, bundling npm v11.21.3. Registry, Docker daemon, PostgreSQL 18 container and NATS 2.15.4 JetStream container were probed. Details and limitations are above.
- Decisions: ESM throughout; npm workspaces; Node 26 LTS baseline pinned to 26.15.1; TypeScript 6.0.3 is pinned because typescript-eslint 8.77.0 accepts TypeScript below 6.1 while registry latest 7.1.2 is outside that peer range. This compatibility deviation is documented. Use tsx for development and tsc for builds; strict flags from the brief; Express 5.3.0; Nest core 12.7.4; Vitest for TypeScript/Express and Jest for Nest; PostgreSQL/pg/Drizzle; jose for JWT; bigint minor units; in-memory adapters where external services are unavailable.
- Open issues: Chapters 09–29 remain unwritten. The finished-course theory and template audit is pending. Root formatting checks project source/config files but do not format-check all Markdown. External service integration and Docker workflows have not yet been implemented as course workspaces.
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
- [ ] 09 Promises, async/await and Concurrency Patterns
- [ ] 10 Node.js Essentials
- [ ] 11 Testing and Quality Tooling for JavaScript
- [ ] 12 From JavaScript to TypeScript
- [ ] 13 The Core Type System
- [ ] 14 Functions, Objects, Classes and Enums in TypeScript
- [ ] 15 Generics and Type-Level Programming
- [ ] 16 TypeScript in the Real World
- [ ] 17 HTTP and Node Servers from Scratch
- [ ] 18 Express in Depth
- [ ] 19 Databases with Express
- [ ] 20 Configuration, Logging and Observability
- [ ] 21 Security and Authentication
- [ ] 22 Testing and Architecture of Express Services
- [ ] 23 NestJS Foundations and Theory
- [ ] 24 Nest: Data, Validation and Configuration
- [ ] 25 Nest: Authentication and Authorization
- [ ] 26 Nest: Advanced Topics
- [ ] 27 Performance and Debugging Node Services
- [ ] 28 Shipping Node/TypeScript
- [ ] 29 Ledgerly Fintech Capstone
