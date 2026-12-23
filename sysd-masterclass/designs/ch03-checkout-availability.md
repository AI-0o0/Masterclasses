# Checkout Availability Design

**Status:** Teaching model answer. **Author:** System Design Masterclass curriculum. **Date:** 2026-12-22.

## Problem and scope

Checkout must preserve inventory and payment correctness through zone loss, dependency delay, and uncertain outcomes. It may return a confirmed, rejected, or pending result. A timeout must never be represented as a successful charge or confirmed reservation. This design covers the customer API, inventory reservation, payment authorization, order state, and reconciliation. It excludes card-data storage, settlement, refunds after fulfillment, and catalog search.

## Assumptions

1. The workload contains 1,000,000 distinct public API requests per day. This is a scenario input; retries and background reconciliation are excluded from the baseline.
2. The request mix is 70% inventory browse or availability reads, 20% new checkout attempts, and 10% order-status reads. The categories are mutually exclusive at the public API boundary.
3. Each checkout attempt makes one inventory reservation request, one payment authorization request, and one durable order-state write. Reconciliation and client retries add load outside the baseline.
4. Peak request rate is modeled as 5 times the daily average. The factor is a scenario assumption to replace with observed traffic.
5. The availability target is 99.95% for eligible checkout attempts over a rolling 28-day window. A success is a correct terminal result, or a correctly recorded pending result returned within the API contract. Invalid and unauthorized requests are excluded from this denominator and reported separately. Dependency failures, timeouts, server errors, and incorrect success responses count as unsuccessful.
6. The p99 response-time target is 1,000 ms for a completed or explicit pending response. When a dependency cannot finish in that time, Checkout returns a pending resource rather than waiting beyond its deadline.
7. Two zones are modeled at 99.9% availability each for the illustrative redundancy calculation. A required identity service is modeled at 99.95%. These are input assumptions, not vendor claims or measured facts.
8. Exercise recovery objectives are detection within 60 s, safe degraded mode within 5 min, and reconciliation of pending orders within 30 min. These are test targets chosen for this scenario, not service guarantees.

## Requirements and SLOs

### Functional requirements

1. Authenticate the caller and authorize access to the account and item.
2. Reserve available inventory before confirming an order.
3. Authorize payment with a stable idempotency identity for the checkout attempt.
4. Persist enough state to reconcile a partial or ambiguous operation.
5. Return confirmed, rejected, or pending; never report success before the required inventory and payment invariants hold.
6. Let a client retrieve the current state after a timeout without creating a second charge.

### Service objectives

The SLI is the number of eligible checkout attempts that return a correct terminal or correctly recorded pending result within the response contract, divided by all eligible checkout attempts in the rolling window. The window is 28 days. Invalid and unauthorized requests are excluded from the SLO denominator but have separate security and product metrics. Any timeout, dependency error, or false success for an eligible attempt is a bad event.

At 1,000,000 distinct public API requests/day and a 20% checkout share, the assumed checkout population is 200,000 attempts/day. Multiplying by the 28-day window gives 5,600,000 eligible checkout attempts. A 99.95% target allows 0.05% unsuccessful attempts, or 2,800 in this scenario. Both the daily volume and mix are assumptions; use the measured denominator for actual error-budget reporting.

<!-- calc: ch03.project_error_budget_requests -->
**Verified result:** project_allowed_unsuccessful_attempts=2800 attempts.

The target does not permit 2,800 consecutive failures, nor does it define acceptable incident duration. Inspect the SLI by region, endpoint, and outcome, and set a release policy that reacts to burn rate as well as the window total.

## Estimates

The average public ingress rate is daily requests divided by 86,400 seconds/day. The assumed peak-to-average factor is 5.

<!-- calc: ch03.project_average_request_rate -->
**Verified result:** project_average_request_rate=11.5741 requests/s.

<!-- calc: ch03.project_peak_request_rate -->
**Verified result:** project_peak_request_rate=57.8704 requests/s.

At peak, 70% inventory browse traffic is 40.5093 reads/s, 20% new checkout attempts are 11.5741 attempts/s, and 10% order-status traffic is 5.7870 reads/s. Each checkout additionally generates one inventory reservation request, one payment authorization, and one order write. Each internal operation therefore has a 11.5741/s baseline rate before retries and reconciliation. The public categories sum to the modeled peak ingress rate; internal calls are additional.

<!-- calc: ch03.project_inventory_read_rate -->
**Verified result:** project_inventory_reads_per_second=40.5093 reads/s.

<!-- calc: ch03.project_checkout_rate -->
**Verified result:** project_checkout_attempts_per_second=11.5741 attempts/s.

<!-- calc: ch03.project_inventory_reservation_rate -->
**Verified result:** project_inventory_reservations_per_second=11.5741 reservations/s.

<!-- calc: ch03.project_order_write_rate -->
**Verified result:** project_order_writes_per_second=11.5741 writes/s.

<!-- calc: ch03.project_status_rate -->
**Verified result:** project_status_reads_per_second=5.7870 reads/s.

<!-- calc: ch03.project_payment_rate -->
**Verified result:** project_payment_authorizations_per_second=11.5741 authorizations/s.

Use these rates as a first capacity envelope, not as a sizing guarantee. Add measured retry and reconciliation multipliers, payload sizes, database amplification, failover headroom, and provider quotas before choosing capacity. A zone-loss test must show the surviving zone can carry the critical write path or that the service safely rejects/pends excess work.

## API design

`POST /v1/checkouts` accepts an account-scoped `Idempotency-Key` and the item, quantity, and payment token reference. It returns `201 Confirmed` only after the reservation, authorization, and durable order transition are confirmed. It returns a documented rejection for a definite business failure. It returns `202 Pending` with an order identifier and status URL when a downstream outcome is ambiguous or exceeds the synchronous deadline.

`GET /v1/checkouts/{order_id}` returns the current state only to an authorized account member. Repeating the `POST` with the same key and same request body returns the stored operation state. Reusing that key with a different request hash returns a conflict. A client must not create a new key merely because a response timed out.

The API does not promise that a timeout means no side effect occurred. A client timeout can happen after Checkout or a provider accepted a request. The durable status resource is the recovery path.

## Data model and storage choice

Use a transactional order-state store as the authoritative record, with uniqueness constraints for `(account_id, idempotency_key)` and `order_id`. The choice is driven by the need to atomically record a local state transition and enforce key uniqueness; no storage product is assumed.

| Record | Important fields | Constraint or purpose |
|---|---|---|
| Checkout attempt | `order_id`, `account_id`, key, request hash, state, version, created/updated time | Unique account/key; state transitions are conditional on version |
| Inventory reservation | reservation ID, order ID, item ID, quantity, expiry, state | Reservation is conditional on available quantity and can be queried or released |
| Payment attempt | provider reference, order ID, same idempotency key, state, amount, last outcome | One logical authorization per order attempt; no raw card data in this service |
| Reconciliation work | order ID, next action, attempt count, lease/owner, last error | Durable retry record; processing is safe to repeat |

The state machine begins at `PENDING`, then records reservation and payment progress, and ends at `CONFIRMED`, `REJECTED`, or still `PENDING` with a next action. State changes use short local transactions. No database transaction is held open across an external network call. Persist the operation identity before calling a dependency.

## Architecture

```mermaid
flowchart LR
  C[Client with stable key] --> G[Gateway and identity]
  G --> API[Checkout API and deadline]
  API --> O[Order state store]
  API --> I[Inventory reservation service]
  API --> P[Payment provider]
  O --> R[Durable reconciler]
  I --> R
  P --> R
  R --> O
  API --> C
```

**Caption:** Checkout writes a durable attempt record, uses stable identities for inventory and payment operations, and reconciles uncertain outcomes. **Legend:** Arrows show calls or state flow; calls to external dependencies may time out after their side effect succeeds.

## Deep dives

### Zone redundancy and the actual critical path

If two modeled zones each succeed with probability 99.9% and one zone is sufficient, ideal parallel availability is `1 − (1 − 0.999)² = 99.9999%`. If a required identity dependency at 99.95% is independent and in series, the baseline becomes 99.9499%. These calculations exclude the API, payment, inventory, routing, and order store, so they do not prove the end-to-end SLO. The simple independence assumption is particularly weak for shared identity, DNS, network, configuration, and deployment systems.

<!-- calc: ch03.project_two_zone_identity -->
**Verified result:** project_two_zone_with_identity_pct=99.9499%.

### Unknown payment outcome

A provider timeout is ambiguous: the provider may have authorized the payment even though Checkout did not receive the response. Persist `PENDING` and the stable key before the call. On timeout, return the status URL and enqueue reconciliation. The reconciler queries or retries using the provider's documented idempotency mechanism. If authorization is confirmed, it advances the order only after checking the reservation. If authorization is definitively absent, it may retry using the same key. If reservation cannot be retained, it follows a tested void/compensation path and records the final outcome.

### Common causes and repair coverage

An illustrative model assumes a common event disables both zones with probability 0.05% per modeled interval. When that event is absent, each zone independently has a 0.1% local-failure probability; one zone is sufficient. The resulting availability is `(1 − 0.0005) × (1 − 0.001²) = 99.9499%`. These per-interval probabilities are scenario inputs, not measured rates. The result shows why a small shared-failure term can dominate the local double-failure term.

<!-- calc: ch03.project_common_cause_redundancy -->
**Verified result:** project_parallel_with_common_cause_pct=99.9499%.

Repair capability also matters. A standby zone is useful only if data, certificates, versions, routing, and operator access are ready. Measure detection, mitigation, restore, and invariant verification separately.

## Consistency, ordering, and idempotency

The idempotency key is scoped to the authenticated account and identifies one logical checkout. A unique constraint prevents two concurrent requests with the same key from creating separate attempts. The request hash catches accidental key reuse for different item or payment details. A stored result is returned for a repeated request.

Order state transitions are monotonic and conditional on the expected version. The reservation service is authoritative for inventory quantity; Checkout must not infer a reservation from a timed-out call. The payment provider is authoritative for authorization status; Checkout must query or retry with the same provider identity before taking another action. Local state is reconciled against those authorities. There is no assumed atomic transaction across order storage, inventory, and payment.

## Failure analysis

| Failure | Impact | Detection | Mitigation |
|---|---|---|---|
| One zone lost | Reduced capacity or interrupted requests | SLI and capacity split by zone | Route to healthy zone; enforce a tested capacity limit |
| Identity or routing outage | Both healthy zones may be unreachable or authorization may fail | Auth/edge errors and route health | Preserve authorization; fail clearly and restore shared dependency |
| Payment timeout after provider acceptance | Duplicate-charge risk and uncertain order | Timeout count and pending age | Reuse key; query provider; reconcile before retry |
| Inventory reservation conflict | Oversell or rejected checkout | Conditional-write conflicts and invariant audit | Atomic reservation and expiry; never confirm without reservation |
| Order-store write failure | Operation may not be safely recoverable | Write errors and missing durable attempt IDs | Fail before side effects where possible; use durable recovery records |
| Reconciler stops | Pending work accumulates | Oldest pending age and backlog depth | Alert, restart idempotently, and cap per-order retry budget |
| Bad deploy reaches both zones | Correlated user failures | Version-correlated SLI and canary comparison | Stage rollout, halt on SLO signal, rollback compatible version |
| Operator access is unavailable | Restoration is delayed | Access drill and runbook check | Audited, least-privilege break-glass access tested in advance |

## Scaling path

Build a single logical order authority with one active write leader and a tested standby path. Scale stateless API instances horizontally only after measuring CPU, connection, and dependency saturation; application copies do not increase payment-provider or inventory capacity automatically.

At 10× modeled traffic, repeat peak and zone-loss capacity tests, recheck connection pools and payment quotas, and ensure retry traffic is bounded. At 100×, evaluate partitioning order state by account or order key, separating read-heavy status traffic, and isolating cells so one overload does not consume global capacity. These are conditional changes: measure the bottleneck before adopting them. Preserve the idempotency key and state machine across any partitioning change.

## Security and privacy

Authenticate each request and authorize account ownership on both create and status paths. Scope idempotency records to the account so one tenant cannot observe or reuse another tenant's operation. Keep payment data to provider tokens and references; do not log credentials, payment tokens, or sensitive request bodies. Apply rate limits to checkout creation and status polling, audit operator actions, encrypt stored records and connections, and use expiring least-privilege service credentials. Recovery procedures must never bypass account authorization or turn unknown payment state into a fresh charge.

## Observability and SLOs

Measure eligible checkout attempts and correct outcomes at the API boundary, with the denominator and exclusions attached to the metric definition. Break down failures by region, zone, dependency, response state, and deployment version. Track p50/p95/p99 latency, timeout rate, idempotency replay/conflict rate, reservation conflicts, payment outcome uncertainty, pending count and oldest age, reconciliation throughput, and surviving-zone capacity.

Alert on user-facing SLO burn and on conditions that threaten invariants: rising pending age, provider uncertainty, reservation mismatch, or a stuck reconciler. A process health check is diagnostic evidence, not the checkout SLI. Recovery is complete only after correct user outcomes and inventory/payment/order invariants are verified.

## Cost sketch

No provider, region, date-specific price, or quote is specified, so this is a variable model rather than a price claim. Let `Z` be one zone's monthly compute and storage cost, `G` gateway cost/month, `I` identity cost/month, `D` order/inventory data and replication cost/month, `R` reconciliation compute/month, and `f` payment-provider cost per authorization. Under the two-zone layout and 5,600,000 eligible checkout attempts per 28-day scenario window, modeled monthly cost is `2Z + G + I + D + R + 5,600,000f`, in the chosen currency/month. Cost per eligible attempt is that total divided by 5,600,000 attempts. Obtain current region-specific quotes and actual payment fee terms before using the expression for a budget.

The standby zone is a direct availability cost. Compare always-on readiness with warm/cold promotion only after pricing promotion time, data loss, and operator risk against the SLO and recovery objectives.

## Migration and operations

Add the idempotency table and state transitions in a backward-compatible schema change. Deploy code that can read old and new records, then enable key enforcement for a small cohort. Exercise duplicate submissions and provider timeouts before gradually routing traffic. Keep a rollback path that does not delete pending state. During an incident, stop harmful rollouts, cap retries, preserve uncertain outcomes, fail over only after fencing the old writer, then reconcile and verify invariants.

## Rejected alternatives

| Alternative | Reason not selected now | Evidence that could change the choice |
|---|---|---|
| Active-active inventory writes in both zones | Requires a proven cross-zone conflict protocol and careful partition behavior | A load and partition test demonstrates safe reservation serialization |
| Hold the HTTP request until all dependencies finish | A slow dependency can exceed the user deadline and trigger duplicate client work | Measured dependency latency and client behavior show bounded synchronous completion |
| Treat timeout as failure and issue a new charge | The prior request may have succeeded | Provider documentation and tests establish safe same-key resolution; a fresh key remains unsafe |
| Claim availability from zone percentages alone | Shared dependencies and end-to-end correctness are omitted | Measured operation SLI and fault drills validate the complete path |

## Open questions

- What are the real regional request mix, peak factor, retry rate, and provider quota?
- Does the chosen payment provider guarantee idempotent authorization or provide a queryable operation status, and for how long?
- What inventory reservation expiry and compensation policy meets the product's user contract?
- Can the surviving zone carry the measured critical-path load during a regional event?
- Which cohorts or business outcomes need a separate SLO?

## Architecture decision records

| ADR | Decision |
|---|---|
| [ADR-001](#adr-001-idempotency-key-is-the-payment-attempt-identity) | The account-scoped idempotency key identifies one checkout/payment attempt |
| [ADR-002](#adr-002-zone-failover-is-activepassive-for-inventory-writes) | Inventory writes use an active zone with fenced promotion |
| [ADR-003](#adr-003-unknown-downstream-outcomes-become-pending) | Unknown downstream outcomes are persisted as pending and reconciled |

### ADR-001: Idempotency key is the payment attempt identity

**Status:** Accepted for the teaching design. **Date:** 2026-12-22.

**Context and constraints:** A client can retry after a timeout, and a payment provider can accept an authorization without returning a response. A second logical charge is unacceptable.

**Decision:** Require an account-scoped key, store it with a request hash and order state before external calls, and reuse it for all provider queries or retries.

**Alternatives considered:** A new key for every HTTP attempt is rejected because it can create a second authorization. A provider reference alone is insufficient before the first response is received.

**Consequences:** Replays can return the current result, while key retention and request-hash conflicts need explicit policy. Provider semantics remain an open integration requirement.

**Evidence and assumptions:** The design assumes one key identifies one logical attempt. Provider behavior must be verified against its current official API documentation and integration tests.

**Reconsider when:** Provider guarantees, retention windows, or product retry behavior make the key scope insufficient.

### ADR-002: Zone failover is active/passive for inventory writes

**Status:** Accepted for the teaching design. **Date:** 2026-12-22.

**Context and constraints:** Concurrent reservations must make one authoritative decision. Two writable zones do not preserve inventory invariants by themselves.

**Decision:** Route inventory writes to one active authority and promote the standby only after fencing the former writer. Keep the standby warm with compatible data and versions.

**Alternatives considered:** Active-active is deferred until a tested cross-zone reservation protocol exists. Single-zone deployment is rejected because a zone event removes the entire write path.

**Consequences:** Promotion can pause writes and needs a tested fencing operation. Standby capacity and replication cost money and must be exercised.

**Evidence and assumptions:** This choice prioritizes a clear invariant boundary over uninterrupted writes. The zone model is illustrative and must be validated with workload tests.

**Reconsider when:** A measured active-active protocol preserves reservation correctness through partitions and improves the user SLI enough to justify added coordination.

### ADR-003: Unknown downstream outcomes become pending

**Status:** Accepted for the teaching design. **Date:** 2026-12-22.

**Context and constraints:** A timeout does not prove that payment authorization or inventory reservation failed. Immediate retries with a new identity can duplicate side effects.

**Decision:** Persist the attempt, return a pending status on ambiguous outcomes, and let a durable idempotent reconciler query the dependencies and advance or compensate the state.

**Alternatives considered:** Claiming success is rejected because invariants may be false. Treating all timeouts as definite failure is rejected because a side effect may already have happened. Blocking the client past the deadline is rejected because it hides the status and amplifies retries.

**Consequences:** The product must expose pending state, and operations must monitor age and reconciliation backlog. Compensation is explicit and may itself need reconciliation.

**Evidence and assumptions:** The design assumes dependency outcomes can eventually be queried or resolved using a stable operation identity. Confirm this in the provider integration contract.

**Reconsider when:** Provider semantics or user requirements support a different safe completion protocol.

## References

- Betsy Beyer, Chris Jones, Jennifer Petoff, and Niall Richard Murphy, eds., *Site Reliability Engineering: How Google Runs Production Systems* (2016), Chapter 4, “Service Level Objectives,” [S07](../SOURCES.md#s07).
- Betsy Beyer, Niall Richard Murphy, David K. Rensin, Kent Kawahara, and Stephen Thorne, eds., *The Site Reliability Workbook: Practical Ways to Implement SRE* (2018), Chapter 2, “Implementing SLOs,” [S03](../SOURCES.md#s03).
- Heather Adkins et al., *Building Secure and Reliable Systems* (2020), [S36](../SOURCES.md#s36).
