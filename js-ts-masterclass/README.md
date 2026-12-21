# JavaScript → TypeScript → Express → NestJS Masterclass

A hands-on backend course that starts with the JavaScript runtime and ends with an enterprise-style, multi-tenant fintech service. The learning order matters. JavaScript behavior comes first, then static types, then HTTP with Express, then NestJS structure and dependency injection.

## Prerequisites and setup

You should know variables, loops, functions, and basic problem solving. No JavaScript experience is required. Install Node.js 26.15.1 LTS and use npm 11.21.3 shipped with it. The original host had Node v26.14.0 and npm 12.2.3. A temporary official Node 26.15.1 distribution was used to verify the course projects and reported npm 11.21.3. Registry metadata verified Express 5.3.0 and Nest core 12.7.4 with Node engine ranges that include Node 26. The TypeScript compiler is 6.0.3 because current typescript-eslint rejects registry-latest TypeScript 7.1.2 by peer range. The course pins Node 26.15.1 in .nvmrc and package engines.

From this directory, install dependencies with npm ci once the lockfile exists. Run the complete local checks with npm run verify. PostgreSQL 18 Alpine and NATS 2 Alpine images were pulled successfully during environment setup. Docker daemon access works with the approved environment. The local host does not have psql or nats-server installed. Service integration checks should use the repository's compose setup and must report service-dependent tests accurately.

## Roadmap

Follow chapters in order. A chapter's study hours do not include its project. Projects accumulate skills, so use the task and quiz before moving on. The capstone is deliberately substantial and should be treated as an engineering project rather than a final reading assignment.

| Chapter | Topic | Study hours |
|---:|---|---:|
| 00 | Setup and Tooling | 5 |
| 01 | Values, Types and Operators | 10 |
| 02 | Variables, Scope, Hoisting and the TDZ | 13 |
| 03 | Functions, Closures and this | 12 |
| 04 | Objects, Prototypes and Classes | 12 |
| 05 | Arrays, Collections, Iteration and Text | 13 |
| 06 | Modules and Packages | 9 |
| 07 | Error Handling and Debugging | 8 |
| 08 | The Event Loop and Asynchronous JavaScript | 18 |
| 09 | Promises, async/await and Concurrency Patterns | 14 |
| 10 | Node.js Essentials | 14 |
| 11 | Testing and Quality Tooling for JavaScript | 10 |
| 12 | From JavaScript to TypeScript | 12 |
| 13 | The Core Type System | 16 |
| 14 | Functions, Objects, Classes and Enums in TypeScript | 13 |
| 15 | Generics and Type-Level Programming | 18 |
| 16 | TypeScript in the Real World | 16 |
| 17 | HTTP and Node Servers from Scratch | 16 |
| 18 | Express in Depth | 16 |
| 19 | Databases with Express | 20 |
| 20 | Configuration, Logging and Observability | 12 |
| 21 | Security and Authentication | 18 |
| 22 | Testing and Architecture of Express Services | 18 |
| 23 | NestJS Foundations and Theory | 18 |
| 24 | Nest: Data, Validation and Configuration | 16 |
| 25 | Nest: Authentication and Authorization | 15 |
| 26 | Nest: Advanced Topics | 18 |
| 27 | Performance and Debugging Node Services | 14 |
| 28 | Shipping Node/TypeScript | 12 |
| 29 | Ledgerly Fintech Capstone | 50 |

Plan for about 360 hours of reading and exercises, then 100–160 hours for project implementation, reviews, and capstone verification.

## Parts and projects

Part I teaches JavaScript and Node.js through a toolcheck CLI, converter, pricing calculator, event/middleware library, inventory system, text analytics, plugin loader, resilient file processor, event-loop visualizer, API client, stream processor, and tested library.

Part II teaches TypeScript through a JavaScript migration, typed order workflow, event bus and repositories, generic Result/collection library, and runtime-validated configuration.

Part III builds Express notes APIs, adds PostgreSQL, observability and authentication, then refactors to tested hexagonal architecture.

Part IV builds a Nest notes service, adds persistence/validation/auth/jobs, profiles a service, ships it in a container, and completes the Ledgerly fintech capstone.

## Skills checklist

At the end, you should be able to build a small API, explain its runtime behavior, test its boundaries, and reason about operational failure. Assess each skill by explaining the mechanism and demonstrating it in code.

- [ ] Can explain execution contexts, creation versus execution, and how a call stack overflows.
- [ ] Can explain lexical environments, scope chains, shadowing, strict mode, hoisting, and the TDZ.
- [ ] Can explain why closures retain bindings and how stale closures and listener leaks happen.
- [ ] Can derive this from default, implicit, explicit, new, and arrow-function rules.
- [ ] Can trace prototype lookup, descriptors, property shadowing, and class/private-field behavior.
- [ ] Can explain ToPrimitive, coercion, equality, IEEE-754 rounding, safe integers, and why money uses integer minor units.
- [ ] Can distinguish UTF-16 code units, Unicode code points, and grapheme clusters.
- [ ] Can implement and consume iterator, generator, and async-iterator protocols.
- [ ] Can describe garbage collection and recognize references that keep objects alive.
- [ ] Can trace Node event-loop phases, promise microtasks, nextTick, timers, and setImmediate for a concrete program.
- [ ] Can explain libuv I/O and worker-pool work versus JavaScript on the main thread, and can measure event-loop lag.
- [ ] Can explain promise resolution, thenables, error propagation, cancellation, and bounded concurrency.
- [ ] Can explain ESM live bindings, CommonJS caching, module evaluation order, and interop limits.
- [ ] Can explain static versus dynamic typing, structural versus nominal typing, type erasure, and TypeScript's unsound escape hatches.
- [ ] Can use inference, narrowing, discriminated unions, never, generics, conditional/mapped types, and variance deliberately.
- [ ] Can explain declaration files and why NodeNext module resolution follows runtime package rules.
- [ ] Can explain HTTP safety/idempotency, caching, CORS preflight, cookies, TLS, and HTTP connection reuse.
- [ ] Can trace middleware and Nest request lifecycle order, including where errors and pipes run.
- [ ] Can explain stream backpressure and avoid buffering an unbounded request or file.
- [ ] Can explain decorators, metadata, DI scopes, and what a Nest container resolves.
- [ ] Can implement tenant-aware PostgreSQL transactions, parameterized SQL, stable lock ordering, and idempotent transfer handling.
- [ ] Can keep money as checked bigint minor units and expose it safely in JSON.
- [ ] Can test with unit, integration, and HTTP tests, then report blocked service checks honestly.
- [ ] Can describe outbox delivery as at-least-once and design consumer deduplication.
- [ ] Can use logs, metrics, traces, readiness checks, and graceful shutdown to investigate a service incident.

## Repository map

- chapters/ contains one Markdown file per chapter.
- projects/ contains learner-facing project specifications and starter layouts.
- solutions/ contains runnable examples, task solutions, and project references.
- capstone/ledgerly/ contains the integrated fintech project and its docs.
- scripts/ contains output, snippet, and workspace verification.
- COURSE_PLAN.md contains the full curriculum and capstone specification.
- PROGRESS.md records environment state and the next resumable task.

## Learning and verification rules

Runnable output is stored beside its example and compared by the expected-output checker. Examples that are meant to fail live in clearly marked fail files and are checked for the intended failure. Chapter source snippets must match their solution files. Docker, PostgreSQL, or NATS checks are called passed only after they run. The course uses npm workspaces, ESM, ESLint flat config, typescript-eslint, and Prettier. Chapter pages name their relevant documentation and show how to use the specification when that helps explain the engine.
