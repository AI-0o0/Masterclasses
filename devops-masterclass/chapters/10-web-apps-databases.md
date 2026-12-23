# Chapter 10 - Web apps and databases: APIs, configuration, migrations, backups

## Objectives and prerequisites

Explain API, schema, migration, configuration, backup, restore, and health check; evolve the Notes API safely. Prerequisite: Chapters 0-9.

## Problem, analogy, concept, internals

Changing a database while requests continue is a coordination problem. Analogy: renovate a busy shop by adding the new counter before removing the old one. An API is a contract between software; a schema describes database structure; a migration changes schema; configuration is runtime input separated from code; a backup is a stored copy; restore proves a backup is usable.

```mermaid
flowchart LR
  Client --> API[HTTP API]
  API --> Config[environment config]
  API --> Pool[connection pool]
  Pool --> DB[(PostgreSQL schema)]
  Backup --> DB
```

Use expand/contract migrations for rolling deployments: add compatible structure, deploy code, backfill, then remove old structure later. Avoid destructive one-step changes. Trade-off: more releases and temporary duplication, but rollback remains possible.

## Worked example

```sql
CREATE TABLE notes (id BIGSERIAL PRIMARY KEY, text TEXT NOT NULL);
ALTER TABLE notes ADD COLUMN created_at TIMESTAMPTZ;
UPDATE notes SET created_at = now() WHERE created_at IS NULL;
ALTER TABLE notes ALTER COLUMN created_at SET NOT NULL;
```

Expected: each statement succeeds in order. The migration was not run here because PostgreSQL is unavailable.

### Task 10.1 (15 minutes): contract

Write request/response examples for POST `/notes` and GET `/health`. Success: status, headers, and body are specified.

<details><summary>Solution</summary>POST returns 201 and JSON `{id,text}`; empty text returns 422; health returns 200 `{status:ok}` or 503 when database is unavailable.</details>

### Task 10.2 (15 minutes): backup plan

Define backup frequency, retention, encryption, and restore test. Success: it names a restore verification query.

<details><summary>Solution</summary>Daily encrypted backups, seven-day retention for the lab, monthly restore test, and `SELECT count(*) FROM notes` plus a representative API request after restore.</details>

### Task 10.3 (10 minutes): config classification

Classify database URL, log level, feature flag, and Python code. Success: secrets are not in source.

<details><summary>Solution</summary>Database URL with password is secret config; log level and flag are ordinary config; code is image content. Inject config at runtime.</details>

## Break it and fix it

Remove the `DATABASE_URL` environment variable in a disposable run. Observe startup failure; restore the variable and add a clear configuration error.

## Common mistakes, cheat sheet, interview

Do not confuse backup with restore, put passwords in images, or perform destructive migrations first. API is contract; schema is structure; migration changes structure; health checks dependencies. Expand/contract supports mixed versions.

## Project

Add a migration note, backup/restore runbook, API contract, and config inventory to the repository.

Verification: all runtime values are classified; restore has an observable check; migration is backward-compatible.
