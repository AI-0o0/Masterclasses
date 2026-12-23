# Chapter 28 project: shipping a Node service (specification)

Build this yourself first. The reference implementation is in `../../solutions/ch28/project/`; use it only to check your work.


## Overview and learning goals

Build a small health-probed Node API and worker, then package them with a multi-stage Dockerfile and run the system through Compose. Learn reproducible installs, non-root runtime, CI gates, and health-driven shutdown/deployment.

## Functional requirements

1. GET /health returns 200 and {"status":"ok"}.
2. GET /ready returns 200 only when configured PostgreSQL is reachable.
3. The worker responds to SIGTERM and drains its current loop.
4. Compose defines API, worker, PostgreSQL, and NATS.
5. CI runs typecheck, tests, lint, formatting, build, and npm audit.

## Non-functional requirements

Use the project’s checked-in `package-lock.json` for standalone image builds and the repository’s root lockfile for workspace verification. Run the full local check suite from the course checkout, which provides the shared ESLint configuration and lint/format tooling. Keep credentials out of images, run as `node`, and use an explicit health check. The worker demonstrates signal handling with an idle loop; NATS is provisioned by Compose but the worker does not consume messages.

## File structure

```text
ch28-shipping-service/
├── .dockerignore
├── .github/workflows/ci.yml
├── Dockerfile
├── Makefile
├── README.md
├── docker-compose.yml
├── package.json
├── package-lock.json
├── tsconfig.json
├── src/
│   ├── api.ts
│   ├── server.ts
│   └── worker.ts
└── test/
    └── api.test.js
```

## File-by-file description

| File                     | Responsibility and signatures                           | Must not contain                                      |
| ------------------------ | ------------------------------------------------------- | ----------------------------------------------------- |
| package.json             | workspace scripts and runtime dependency                | secrets or lockfile substitutions                     |
| package-lock.json        | standalone lock used by the Docker build                | hand-edited dependency versions                       |
| tsconfig.json            | strict NodeNext compiler options                        | generated files                                       |
| README.md                | project contract and milestones                         | credentials                                           |
| Dockerfile               | build/runtime stages, non-root runtime                  | embedded production secrets                           |
| .dockerignore            | excludes local and generated files                      | source required by the build                          |
| docker-compose.yml       | API, worker, Postgres, NATS, volumes and probes         | production passwords                                  |
| Makefile                 | verify/config/up/down/log shortcuts                     | hidden deployment state                               |
| .github/workflows/ci.yml | repeatable verification gate                            | publish credentials                                   |
| src/api.ts               | config, PostgreSQL pool, bootstrap, graceful shutdown   | request business logic                                |
| src/server.ts            | createHealthServer(checkDatabase) without process start | process startup side effects                          |
| src/worker.ts            | abortable background loop and drain signal              | unbounded work claims                                 |
| test/api.test.js         | basic route-contract assertions                         | service-dependent tests marked passed without running |

## Step-by-step build guide

1. Validate PORT and DATABASE_URL at startup rather than coercing malformed values.
2. Keep createHealthServer isolated so tests can bind an ephemeral port.
3. Implement health and readiness as separate handlers.
4. Add connection-pool cleanup to server close and make shutdown idempotent.
5. Add a bounded worker queue and stop claiming work after SIGTERM.
6. Build a non-root runtime stage and check the image user.
7. Validate the Compose document, then start services and poll readiness.
8. Add CI with a fixed Node version and commit the generated lockfile.
9. Promote one immutable image digest through staging and production.

## Acceptance criteria

Run npm run typecheck, npm test, npm run lint, npm run format:check, and npm run build. Run docker compose config. With Docker, run docker compose up --build and verify GET /health and GET /ready return 200 before shutdown. In this environment, image build and service integration are only marked verified after those commands complete successfully.

## Stretch goals

- Add a database migration service and readiness check for NATS JetStream.
- Use a distroless or minimal base after validating native dependencies.
- Add deployment rollback and migration compatibility checks to CI.
