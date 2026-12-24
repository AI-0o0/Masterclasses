# Protocol decision — fictional Ledgerly

## Context and provisional choice

Need: make payment updates available for reconciliation. Current facts: none of the source protocol, freshness target, production permissions, or delivery guarantee has been confirmed. Provisional choice: first evaluate the source's approved complete export and control totals for a bounded reconciliation run. This is a discovery direction, not a final architecture or authorization.

## Options and tradeoffs

| Option | Evidence to obtain | Main operational concern |
|---|---|---|
| REST | Auth, cursor pagination, rate limit, version, terminal count | Bounded calls and checkpoint correctness |
| GraphQL | Schema, query-cost controls, auth, version/support process | Selection/query limits and schema change |
| SOAP | WSDL/contract version, namespaces, faults, auth | XML/fault compatibility and owner support |
| Webhook | Signature, stable event ID, retry window, ordering | Duplicate/replay and durable acknowledgment |
| SFTP-style export | Atomic completion marker, digest, row count, control totals | Partial/late file detection and replay identity |
| Queue | Ordering scope, retention, visibility/ack, dead-letter policy | Lag and poison-message ownership |
| CDC | Snapshot, cursor, tombstone, retention, schema evolution | Offset and backfill correctness |

Polling versus push and batch versus stream are choices of timing and delivery shape, not guarantees by themselves. Confirm the source's supported interface and customer's freshness need before selecting.

## Open questions and decision owners

**Assumption to validate:** the nightly business process can accept the source's stated file delivery cadence; no freshness threshold has yet been approved.

- What is the required freshness and who accepts it? Ledger operations owner.
- Which source is authoritative, and who owns its contract? Payment data owner.
- What authentication and environment are approved? Customer security/IT owner.
- What guarantees exist for pagination, duplicates, ordering, deletion, replay, and completion? Source API/integration owner.
- What rate limits, test data, sandbox differences, and support route apply? Source service owner.

## Reversal evidence

A strict freshness requirement plus an approved, replayable webhook/queue or CDC contract could favor push/stream. If the source cannot publish a complete file reliably, the file-first proposal is invalid. If the current API exposes a stable cursor and bounded read-only access, REST may be the better initial slice. No production access or provider behavior is presumed.
