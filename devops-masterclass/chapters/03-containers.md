# Chapter 3 — Containers with Docker Compose

## Learning objectives and prerequisites

Build a reproducible image, explain layers and volumes, run API plus PostgreSQL, and use health checks. Prerequisite: Chapters 0–2.

## Problem first

“It works on my laptop” usually means the laptop has an unrecorded Python version, package, or database. A **container image** is an immutable package containing an application and its runtime. A **container** is a running instance of that image. **Docker Compose** defines related containers as one application.

```mermaid
flowchart LR
  Compose --> API[api container]
  Compose --> DB[postgres container]
  API -->|network name db:5432| DB
  DB --> Volume[(named volume)]
```

## Concepts and patterns

The Dockerfile in `app/` pins Python and dependencies, runs as UID 10001, and exposes only the API process. **Immutable infrastructure** replaces an instance with a newly built version instead of modifying it in place. Use it for predictable deployments; avoid rebuilding manually on production hosts. Trade-off: repeatability improves, while image build and registry discipline become essential.

**Config separated from code** means environment-specific values enter through environment variables or a secret store. Use it for URLs and credentials; do not use it for behavior that must be reviewed with code. Trade-off: one image serves several environments, but missing configuration fails at runtime.

## Worked example

```sh
docker compose -f app/compose.yaml up --build
docker compose -f app/compose.yaml ps
curl http://localhost:8000/health
curl -X POST http://localhost:8000/notes -H 'content-type: application/json' -d '{"text":"containerized"}'
curl http://localhost:8000/notes
```

Expected when Docker is installed: API and database are healthy; health returns `{"status":"ok"}`; the final response contains a note with text `containerized`. This has not been run in the current environment because Docker is unavailable.

### Task 3.1 (10 minutes): inspect the image contract

Read `app/Dockerfile` and list its base image, exposed port, user, and process. Success check: you can explain why the process binds `0.0.0.0`.

<details><summary>Solution</summary>The base is Python 3.12.8 slim, port 8000 is exposed, UID 10001 runs the process, and `0.0.0.0` accepts connections from the container network. Binding only to localhost would make the service unreachable through the published port.</details>

### Task 3.2 (15 minutes): prove persistence

Create a note, stop with `docker compose ... down`, start again, and query notes. Success check: the note remains. Then use `down -v` and verify it is gone. This is not locally runnable here because Docker is unavailable.

<details><summary>Solution</summary>The named `notes-data` volume persists across `down`; `down -v` removes it. Production data needs managed backups and a tested restore procedure, not an ad-hoc volume.</details>

## Common mistakes and debugging

- API starts before PostgreSQL: Compose's health-gated dependency handles startup; inspect `docker compose ... logs db`.
- Database data disappears: check whether `-v` was used.
- Container exits: run `docker compose ... logs api`; check required `DATABASE_URL`.
- Image runs as root: verify the Dockerfile `USER` instruction.

## Project

Run the stack, create two notes, restart it, and record `ps`, health, and list output.

Verification: both services become healthy; `/health` returns 200; notes survive ordinary `down`/`up`; `down -v` is documented as destructive.

## References

[Compose Specification](https://docs.docker.com/compose/compose-file/), [Dockerfile best practices](https://docs.docker.com/build/building/best-practices/).
