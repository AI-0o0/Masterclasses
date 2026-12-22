# Ledgerly local runbook

## Start and verify

Use only disposable local data. Run make compose-up, then query /health, /ready, and /metrics. /health means the process can answer. /ready checks PostgreSQL and NATS. A failed readiness check removes the instance from service; it does not mean liveness should restart it.

## Local smoke flow

Register an organization admin, log in, create an opening-balance account with an Idempotency-Key, create a second zero-balance account with another key, then transfer integer minor units with a fresh Idempotency-Key. Repeating the same request returns the same transfer. Reusing the key with a changed amount returns conflict. The opening balance uses a tenant/currency internal clearing account and writes a funding transfer with balanced postings.

## If ready is failing

Inspect container health and logs for postgres, nats, api, and worker. Test database reachability and NATS connection. Do not rotate keys as a first response to a dependency outage. Preserve the database volume when restarting services.

## If outbox age grows

Check worker logs, JetStream storage/stream status, NATS connectivity, database locks, and the oldest unpublished event. Transfers remain committed while broker delivery is delayed. Restore worker/broker availability and confirm stable event IDs do not cause consumer-side duplicate effects. Do not delete outbox rows to clear an alert.

## If reconciliation reports a discrepancy

Capture transfer IDs and account IDs from a read-only SQL investigation. Stop automated operational changes to the affected account. Confirm the migration version, inspect immutable postings and projection values, compare backup/replica state, and escalate to ledger owners. Never update or delete ledger rows. If approved, create a compensating transfer through an auditable correction workflow.

## Backups and key rotation

Schedule encrypted PostgreSQL backups and perform a restore drill. Store JWT and webhook encryption keys in a secret manager in deployment, not in Compose or source control. Rotate webhook keys with versioned ciphertext and a re-encryption plan. Rotate JWT verification keys with an overlap window and key IDs before removing old verification keys. The sample currently uses one key and therefore requires an implementation extension for key IDs.

## Shutdown and rollback

Send SIGTERM and allow the configured shutdown window. Check for remaining work and restart the worker if needed; pending outbox rows are durable. Roll back an application image only after checking schema compatibility. Do not run a destructive down migration against real ledger data. Keep the previous immutable image digest and release notes available.
