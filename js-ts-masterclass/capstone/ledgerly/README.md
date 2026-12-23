# Ledgerly

Enterprise-style multi-tenant ledger capstone. Run `make init`, review `.env`, then `make up`. The API uses PostgreSQL and NATS JetStream; the migration job applies checksummed SQL under an advisory lock. See the Chapter 29 guide and `docs/runbook.md` before operating the stack.
