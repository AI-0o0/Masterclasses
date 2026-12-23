# Ledgerly (NestJS capstone)

Enterprise-style multi-tenant ledger capstone for the JavaScript to NestJS
masterclass. It is the final project of the course: a fintech-style service
with a pure domain core, tenant boundaries, double-entry accounting,
idempotency, an outbox for reliable events, and reconciliation.

**Ledgerly is a learning project. Do not use it to hold or move real funds.**

## What it demonstrates

- A domain layer with no NestJS dependency, so business rules are testable
  in isolation.
- Multi-tenancy enforced at the boundary: the tenant comes from the
  authenticated identity, never from client-supplied input.
- Double-entry transfers that always balance, with idempotency keys so a
  retried request cannot move money twice.
- An outbox pattern for publishing events reliably, plus reconciliation jobs
  that prove the ledger still balances.
- Operational basics: health checks, structured logging, migrations with
  checksums applied under an advisory lock, and a runbook.

## Run it

```bash
make init   # prepare local configuration, then review .env
make up     # start API, PostgreSQL, and NATS JetStream
```

The migration job applies checksummed SQL under an advisory lock before the
API serves traffic.

## Read before operating

- Chapter 29 guide: `../../chapters/part4-nestjs/29-ledgerly-fintech-capstone.md`
- Runbook: `docs/runbook.md`
- Architecture decisions and threat model: `docs/`

## Milestones

Build it in the milestone order given in Chapter 29. Each milestone is a
deliverable you could show a client: a working slice, not just code.
