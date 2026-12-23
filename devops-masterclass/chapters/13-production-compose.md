# Chapter 13 - Production images and Docker Compose

## Objectives and prerequisites

Use Compose for a multi-container stack with health checks, volumes, networks, non-root execution, and config separation. Prerequisite: Chapter 12. Compose is a declarative file describing services, networks, and volumes.

## Problem, analogy, concept, internals

Starting API and database by hand loses ordering and settings. Analogy: Compose is a stage manager with a cast list, wiring diagram, and readiness check. The Compose CLI creates a network, starts services, waits on health conditions, and mounts volumes.

```mermaid
flowchart LR
  Compose --> API[api:8000]
  Compose --> DB[db:5432]
  API --> DB
  DB --> Volume[(persistent data)]
```

Use Compose for local development and small reproducible labs; do not mistake it for a multi-host production orchestrator. Trade-off: fast feedback and simple topology versus no built-in multi-node scheduling.

## Worked example

```bash
docker compose -f app/compose.yaml config
docker compose -f app/compose.yaml up --build
curl --fail http://localhost:8000/health
docker compose -f app/compose.yaml down
```

Expected: config exits 0; services become healthy; curl returns `{"status":"ok"}`; down removes containers but preserves the named volume. Not run here because Docker is unavailable.

### Task 13.1 (10 minutes): health check

Find API and database health checks. Success: you explain what each proves.

<details><summary>Solution</summary>Database health uses `pg_isready`; API health performs an HTTP request and therefore includes database connectivity.</details>

### Task 13.2 (15 minutes): persistence

Create a note, run `down` then `up`, and verify it remains; run `down -v` and verify deletion. Success: destructive command is explicitly marked.

<details><summary>Solution</summary>The named volume persists across ordinary down; `-v` removes it. Production data needs managed backups, not just a volume.</details>

### Task 13.3 (10 minutes): config separation

List which Compose values are code, ordinary config, and secret. Success: database password is not a production file value.

<details><summary>Solution</summary>Image code is immutable; ports and log levels are ordinary config; production credentials belong in a secret manager or protected runtime configuration.</details>

## Break it and fix it

Change API dependency hostname from `db` to `localhost`; observe health failure; restore `db`. Explain container network namespaces.

## Common mistakes, cheat sheet, interview

Do not publish database ports, delete volumes casually, or trust `depends_on` without health conditions. `config` validates; `up` creates; `down` removes containers; named volume persists. Compose is local orchestration, not cluster scheduling.

## Project

Run API and PostgreSQL, create notes, restart, inspect health, and write a local data teardown procedure.

Verification: both services healthy; API is non-root; database has no host port; notes survive ordinary restart.
