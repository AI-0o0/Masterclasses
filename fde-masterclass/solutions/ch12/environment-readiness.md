# Environment readiness — fictional Ledgerly

## Sandbox evidence (planned, not yet run)

The local course tests establish only that the synthetic validator accepts a correctly signed event and a file whose completion marker, digest, and row count agree. They do not connect to Ledgerly or any provider. Provider sandbox authentication, pagination, rate limits, schema versions, permissions, and retry behavior remain **unknown**.

## Production gate

No production connection is authorized by this packet. Before any approved validation, the customer must identify the data/service owner, approve the identity and least-privilege scope, state environment differences and request limits, assign a change window and operator, and define stop/rollback and acceptance evidence. If approval is pending or denied, continue only with local synthetic fixtures or an approved sanitized artifact.

## Evidence ledger

| Claim | Status | Owner/evidence needed |
|---|---|---|
| Local HMAC and replay checks pass | Verified by local unit tests only | Course verifier output |
| Provider sandbox contract | Unknown | Source owner and current documentation/test result |
| Sandbox-production parity | Unknown | Customer/source owner statement plus approved validation |
| Production permission and limits | Not requested or authorized | Customer security and service owner |
