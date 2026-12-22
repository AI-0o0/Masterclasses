# ADR 0001 — PostgreSQL as the ledger authority

Status: accepted for the capstone.

## Context

Transfers need atomic account locking, posting persistence, idempotency, audit, and outbox writes. A memory store cannot provide durable transactions or useful multi-process concurrency behavior.

## Decision

Use PostgreSQL through pgx without an ORM. Store money as integer minor units. Lock source and destination rows in stable UUID order. Store two positive debit/credit postings and make ledger rows immutable. Maintain a checked current-balance projection in the same transaction. Reconciliation compares projections to ledger nets.

## Consequences

The database is a critical dependency and needs backups, restore drills, pool sizing, migration review, and monitoring. Row locks serialize conflicting account updates. Ledger corrections are compensating entries. A funding integration must be independently authorized and idempotent.
