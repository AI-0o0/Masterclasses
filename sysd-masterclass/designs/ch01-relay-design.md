# Unit 01 Design Project Model Answer: Relay Event Delivery

**Status:** Illustrative model answer; scenario inputs are assumptions, not measurements.

## Problem statement and learning goals

Design the event-acceptance and merchant-delivery path for Relay, a hypothetical order-event service. Merchants subscribe HTTPS destinations to order-state events. The design must accept events durably, deliver asynchronously, expose delivery state, and bound the effect of slow destinations. The goals are to translate workload into capacity envelopes, make idempotency and ordering boundaries explicit, and identify which unknowns need measurement before a production commitment.

## Requirements

### Functional requirements

1. Accept an event with a stable producer-supplied idempotency key, tenant ID, order ID, event type, and payload.
2. Durably record the accepted event and its delivery intents before returning a success response.
3. Deliver to each enabled destination and retain attempt outcomes.
4. Retry transient delivery failures with bounded exponential backoff and jitter.
5. Let an authorized tenant inspect delivery state and request a controlled replay during retention.
6. Sign outbound requests and include the stable event ID so receivers can identify duplicate deliveries.

### Non-functional targets and assumptions

1. Assumed average ingress is 1,200,000 events/day; the provisional peak is 6× the average. These are a scenario, not observed traffic.
2. The workload includes 12,000,000 status reads/day, a 10:1 read-to-event-write request-count ratio.
3. The service stores 25,000 bytes per event including modeled metadata, retains data for 90 days, and models three copies plus a 20% index/metadata allowance.
4. The durable-accept objective is 99.9% of valid requests accepted within 200 ms over a 30-day measurement window, matching the project prompt. At the API boundary this is a p99.9 ≤200 ms target; it includes database commit latency.
5. For healthy destinations, 95% of first delivery attempts begin within 30 seconds of durable acceptance. This measures dispatch start, not successful merchant response.
6. Acceptance should survive one application-process failure after acknowledgment. Database-node and region-loss durability depend on the selected replication policy and are not implied by this target.
7. Delivery is at-least-once. The service does not promise exactly-once network effects. Ordering is per order only if event dispatch is serialized by the order key; global ordering is out of scope.
8. The retained-data estimate excludes backups, compaction headroom, retry-attempt records, and delayed deletion.

## Scale assumptions and derivations

There are 86,400 seconds/day. Average ingestion is `1,200,000 events/day ÷ 86,400 s/day ≈ 13.89 events/s`. At the assumed 6× peak, `13.89 × 6 ≈ 83.33 events/s`. Average status reads are `12,000,000 ÷ 86,400 ≈ 138.89 reads/s`; peak read shape is unspecified, so it must be measured or independently assumed.

At 25,000 bytes/event, logical growth is `1,200,000 × 25,000 = 30,000,000,000 bytes/day = 30 GB/day` decimal. Ninety days is `30 GB/day × 90 = 2.7 TB` logical. The modeled capacity envelope is `2.7 TB × 3 copies × 1.2 = 9.72 TB`. This is a planning envelope, not an allocation: backups, compaction, delivery attempts, outbox data, and free-space reserve remain additional.

Assuming six destinations per event, peak dispatch work is `83.33 events/s × 6 ≈ 500 attempts/s`. At 25,000 bytes per outbound body and a 15% illustrative framing/protocol allowance, egress is `500 × 25,000 × 1.15 × 8 ÷ 1,000,000 = 115 Mbps` decimal, excluding response bodies and retries. Little’s Law estimates mean delivery work in flight as `500 attempts/s × 0.3 s = 150 attempts` if the 0.3-second mean is representative and the system is stable.

At 10× load, holding all behavior constant, average ingress is about 139 events/s, assumed peak is about 833 events/s, dispatch is about 5,000 attempts/s, and raw logical growth is 300 GB/day. At 100× those values are about 1,389 average events/s, 8,333 peak events/s, 50,000 dispatch attempts/s, and 3 TB/day. These linear extrapolations stop being useful if event size, destinations per event, retries, or tenant skew changes.

## Deliverables

This model answer supplies the requested artifacts: an API sketch, data model, capacity derivation, high-level diagram, deep dives into durable handoff and delivery isolation, failure analysis, consistency/idempotency decisions, operational SLOs, cost model, and ADRs. The proposed milestones are: (1) confirm semantics and workload; (2) define event and destination state; (3) calculate storage and dispatch load; (4) design durable acceptance; (5) simulate a slow destination and ambiguous timeout; and (6) review controls and redesign triggers.

## API sketch

```text
POST /internal/v1/events
Idempotency-Key: <tenant-scoped-key>
{ tenant_id, order_id, event_type, occurred_at, payload }
-> 202 { event_id, accepted_at }

POST /v1/tenants/{tenant_id}/destinations
{ url, event_filters, signing_key_ref, enabled }
-> 201 { destination_id }

GET /v1/tenants/{tenant_id}/events/{event_id}/deliveries
-> { event_id, state, attempt_count, next_attempt_at }

POST /v1/tenants/{tenant_id}/events/{event_id}:replay
-> 202 { replay_id }
```

The API validates producer identity and tenant ownership. A repeated key with the same request fingerprint returns the original event ID and acceptance status. Reusing a key with different content returns a conflict. Replay creates a new delivery attempt for the existing logical event, not a new event.

## Data model

- `events(event_id PRIMARY KEY, tenant_id, order_id, producer_key, request_hash, event_type, payload, created_at, expires_at)` with `UNIQUE(tenant_id, producer_key)`.
- `destinations(destination_id PRIMARY KEY, tenant_id, encrypted_url, signing_key_ref, enabled, concurrency_limit)` with tenant-scoped authorization.
- `delivery_state(event_id, destination_id, state, attempt_count, next_attempt_at, lease_token, PRIMARY KEY(event_id, destination_id))`.
- `delivery_attempts(event_id, destination_id, attempt_no, started_at, finished_at, response_class, error_class)` as append-only operational history over the retention window.
- `outbox(outbox_id PRIMARY KEY, event_id, partition_key, created_at, published_at)` committed in the same transaction as event and delivery state.

The unique producer key prevents a retry after an ambiguous API timeout from creating a second logical event. The attempt history and current delivery projection have different access patterns; partition or archive them separately only after measured query and retention pressure justifies it.

## High-level architecture

```mermaid
flowchart LR
  P[Order producer] --> A[Relay API]
  A -->|single database transaction| DB[(PostgreSQL: event, delivery state, outbox)]
  DB --> OP[Outbox publisher]
  OP --> Q[Partitioned durable queue]
  Q --> W[Delivery workers]
  W -->|signed HTTPS| M[Merchant destinations]
  W -->|attempt result| DB
  C[Merchant console] --> API[Delivery status API]
  API --> DB
```

**Caption:** Acceptance and its outbox intent commit together; the publisher hands work to a durable queue and workers perform outbound delivery. **Legend:** The queue and database are separate durability boundaries; arrows do not imply a cross-system atomic commit.

## Deep dives

### Durable acceptance: outbox versus dual write

The naive option writes the event to PostgreSQL and then publishes to a broker. A process crash after the database commit but before publication leaves a durable event with no delivery work. Publishing first can create work for an event whose database transaction later rolls back. Since those systems do not share a local transaction, a direct dual write cannot close both failure windows.

The proposed design commits the event, destination intents, and outbox row in one database transaction. A publisher retries outbox rows until the broker acknowledges. A crash after broker acknowledgment but before marking the row published can duplicate a queue record; consumers therefore use stable event/destination identity and conditional state transitions. This accepts extra database writes, publisher lag, and cleanup complexity to keep the acceptance invariant local to one transactional database. If outbox polling causes primary load or lag, measure that pressure before considering CDC.

### Fan-out, queues, and slow destinations

At the modeled peak, six destinations per event produce about 500 attempts/s from about 83 events/s. A single FIFO worker pool can let a slow tenant occupy all workers. Use bounded per-destination concurrency and fair scheduling; dispatch each attempt with a deadline, then record and defer failures using exponential backoff plus jitter. Do not sleep while holding a worker slot. A shared queue is cheaper to operate than a queue per tenant, while per-tenant quotas and scheduling prevent one tenant from claiming unbounded work.

Partition by order ID only where per-order sequence is a product requirement. Strict serial processing can stall behind a poison or slow message and hot order keys can be uneven. If merchants can reconstruct state from versioned events, relaxing strict order may improve throughput; record that as a product decision, not an accidental queue behavior.

### Storage and retention

The 9.72 TB figure assumes constant event volume, 25,000 bytes per logical event, three full copies, and 20% additional index/metadata overhead. Those multipliers make physical planning transparent but do not capture backups, compaction, retention-deletion lag, or failed-attempt records. Measure stored bytes per event and index growth on representative data, then recalculate before choosing partitions or archive tiers.

## Consistency, ordering, and idempotency decisions

Acceptance is transactionally consistent inside PostgreSQL: the event and its delivery intent either commit together or neither does. Broker publication and merchant delivery are asynchronous and can repeat. A queue acknowledgment is not proof that a merchant applied an event. Every delivery includes a stable event ID; consumers that need exactly-once effects must deduplicate that ID atomically with their own state change.

The idempotency key is scoped by tenant and retained at least as long as the event can be retried or replayed. After expiry, the API no longer promises that an old key maps to the previous result, so clients must not assume indefinite deduplication. Ordering is not global. If required, events for a given order are dispatched serially and carry an order version; a retry or replay can delay later versions. The system must tell clients the actual ordering scope.

## Failure modes and mitigations

| Failure | Impact | Detection | Mitigation |
|---|---|---|---|
| API process dies after database commit | Client sees ambiguous result and retries | Request timeout and duplicate-key rate | Return same event for same key and fingerprint |
| Database primary unavailable | Durable acceptance fails or slows | Commit latency and failed-request SLI | Fail closed for acceptance; recover/ promote according to documented DB policy |
| Outbox publisher stops | Accepted events wait | Oldest unpublished outbox age | Alert and restart; drain with a rate cap |
| Broker acknowledgment is lost | Duplicate publication | Duplicate event ID in worker telemetry | Idempotent consumer state transition |
| Worker crashes mid-request | Merchant may have received event without recorded success | Attempt timeout and retry count | Retry same event ID; receiver deduplicates |
| Merchant endpoint is slow | Worker and queue occupancy rise | Per-destination latency and oldest queue age | Deadlines, concurrency caps, delayed retry, tenant isolation |
| Poison event always fails | Repeated retries waste capacity | Attempts exceed policy | Quarantine and expose operator replay path |
| Traffic peak is above assumption | Queue lag grows | Ingress, queue age, worker saturation | Admission control, bounded scaling, revise capacity model |
| Signing key is rotated incorrectly | Receivers reject valid deliveries | Signature failures by key version | Overlap old/new key window and provide rollback |

## Scaling path

Start with a modular service, PostgreSQL transaction/outbox, one durable queue, and a worker pool partitioned only where ordering needs it. At 10×, validate primary write capacity, outbox lag, queue partition count, worker connections, tenant fairness, and 10× retry stress. Add indexes, partition large attempt history by retention window, and increase worker concurrency only within endpoint limits. At 100×, revisit the write path and partition key using tenant-size distribution; avoid one global hot queue and ensure a single tenant cannot monopolize a cell. Move cold payloads to cheaper storage only if replay latency and retention semantics permit it.

Do not shard solely because the linear estimate says 1.39k average events/s. The decisive evidence is primary CPU/IO, transaction latency, index/write amplification, queue lag, and recovery throughput under a failure workload.

## Security and abuse considerations

Authenticate producer and operator identities; authorize every event and delivery lookup against tenant ownership. Store endpoint signing keys in a secret manager and encrypt persisted payloads and URLs at rest. Enforce TLS for outbound delivery. Treat merchant-supplied URLs as SSRF input: reject loopback, link-local, private, and metadata-service destinations, revalidate DNS results at connection time, and restrict outbound network routes. Apply request limits and per-tenant quotas to acceptance, status polling, replay, and outbound concurrency. Minimize sensitive fields in payloads and use separate retention for payload and delivery metadata. Record privileged replay and key-rotation actions in an audit log.

## Observability and SLOs

Measure valid durable-accept requests, p50/p95/p99 commit-boundary latency, outbox age, queue age, worker attempts, destination response classes, retry rate, deduplicated publication count, and per-tenant throttling. Alert on user-visible SLO burn and oldest-message age. Use bounded metric labels; do not put event IDs, URLs, or arbitrary tenant IDs in high-cardinality metric labels. Keep sampled traces across API, outbox publisher, queue, and worker with event IDs redacted or access-controlled in logs. Drill publisher recovery and queue-drain behavior before increasing the delivery SLO.

## Cost sketch

No provider prices are assumed. Use an explicitly dated regional quote before turning this model into a budget. Monthly cost can be represented as:

`storage_GB_month × quoted_storage_price + database_compute_hours × quoted_compute_price + queue_units × quoted_queue_price + outbound_GB × quoted_egress_price + observability_GB × quoted_log_price`.

At the scenario’s 83.33 peak events/s, six destinations and 25,000-byte bodies imply about 115 Mbps before retry and response traffic. Average event growth is 30 GB/day, so 90-day logical storage is 2.7 TB and the modeled copy/index envelope is 9.72 TB. Cost sensitivity is dominated by retention, copy count, destination fan-out, retry amplification, and egress pricing. To cut cost, first measure whether payload retention can be shortened or old payloads archived; preserve metadata needed for audit and replay guarantees.

## Migration and operations

Deploy schema additions using expand/contract: create nullable/new tables and indexes first, write compatible event/outbox data, backfill in bounded batches, then switch readers and remove obsolete fields only after old versions are gone. Roll out workers behind a feature flag with a low concurrency limit. Keep rollback available by pausing new dispatch while preserving the durable outbox; never delete accepted work as a rollback shortcut. Test a cold queue, a full retry backlog, and a publisher outage.

## Rejected alternatives and ADRs

**ADR-001 — PostgreSQL transaction plus outbox for accepted work.** Context: an acknowledged event must retain its delivery intent across application crashes. Decision: write event, state, and outbox in one transaction. Alternative: direct dual write to database and broker. Benefits: one atomic local commit; costs: extra writes and outbox operations. Reconsider if measured outbox lag or database pressure violates the SLO and an audited CDC path is available.

**ADR-002 — At-least-once external delivery with stable IDs.** Context: timeout cannot distinguish a lost request from a lost response. Decision: retry with the same event ID and require consumer deduplication for exactly-once effects. Alternative: stop after one attempt, which risks loss. Cost: duplicates and more state. Reconsider only if a destination protocol offers an idempotent transaction boundary.

**ADR-003 — Per-order ordering only when required.** Context: global order is unnecessary and would create a throughput bottleneck. Decision: no global sequence; if product requirements confirm ordering, use order ID as a serialization key. Cost: hot-order blocking. Reconsider if merchant behavior shows versioned unordered events suffice.

**ADR-004 — Shared queue with fair scheduling and destination limits.** Context: one queue per tenant has operational overhead, while one unconstrained worker pool enables noisy-neighbor effects. Decision: shared partitions plus per-destination concurrency and rate limits. Cost: scheduler complexity and possible shared backlog. Reconsider if tenant isolation needs dedicated cells.

Synchronous merchant delivery was rejected because it makes the order path depend on external latency and availability. A cache is not used for acceptance or delivery truth; add one only for measured status-read pressure with an invalidation/freshness contract. A NoSQL store or sharded database is not selected from scale labels alone; revisit after measured access patterns show the relational design is the bottleneck.

## Open questions

- Does the product require per-order ordering, or can consumers use event versions?
- Are the target peak factor, six destinations/event, 25,000-byte event size, and 90-day retention representative?
- What database failover durability and recovery objective are required?
- May payload retention be shorter than delivery metadata retention?
- What destination replay and rate-limit behavior should operators expose?

## Scoring rubric application

| Criterion | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Requirements clarity | No acceptance boundary | Features listed without target | Durable acceptance and async delivery are separate | Assumptions and owners are explicit, with measurable request boundary |
| Estimation correctness | No units or arithmetic | Some rates, no retention or fan-out | Average, peak, storage and bandwidth derived | Sensitivity and missing evidence are explicit |
| Data model | No identity or keys | Event table only | Tenant-scoped idempotency and attempts modeled | Unique keys, access paths, retention and replay behavior align |
| Scalability | “Add servers” only | One scaling concern named | Queue, fan-out, DB and 10× path covered | 10×/100× limits and skew triggers are measurable |
| Consistency reasoning | Claims exactly once | Duplicates acknowledged without boundary | At-least-once, transaction boundary and ordering scope stated | Ambiguous outcomes and consumer-side dedup are traced |
| Failure handling | Happy path only | Failure list lacks detection | Detection and mitigation for primary failures | Recovery/drain and overload controls bound the blast radius |
| Operability | No signals | Generic monitoring | SLI, queue age, retry and tenant metrics named | Burn response and drills test recovery behavior |
| Security | No tenant controls | Authentication only | Tenant authorization, URL validation and signing keys covered | SSRF, secret rotation, abuse and audit paths are actionable |
| Cost | No drivers | Vendor names without inputs | Formula and dominant variables listed | Sensitivity to retention, copies, fan-out and retries is explained |
| Communication | No diagram or decisions | Choices listed | Diagram, alternatives and assumptions are reviewable | Reconsideration triggers make the design easy to revise |

This answer is **solid** for the scope: it provides derived capacity, a durable boundary, alternatives, failures, security, and operations. It is not excellent for real deployment until measured tenant skew, burst duration, engine overhead, regional durability requirements, and dated provider prices replace the scenario assumptions.

## Self-review checklist

- **What is the single point of failure?** The PostgreSQL availability and recovery path is the acceptance dependency. Its replication, backup, and failover behavior must be selected and tested; application replicas do not remove this dependency.
- **What if the outbox publisher stops?** Events remain accepted in PostgreSQL, outbox age rises, and a rate-capped publisher can drain after recovery. The delivery SLO is at risk even while the acceptance SLO may hold.
- **What if the broker acknowledges and then the publisher crashes?** A duplicate publish can occur. Stable event/destination identifiers and idempotent state updates prevent a second logical delivery state.
- **What if the cache is cold?** No cache is required for correctness. Status reads hit PostgreSQL and may add load; add a cache only after measuring the read path and defining freshness/invalidation.
- **What if an endpoint is 10× slower?** Worker occupancy grows under the same arrival rate; per-destination concurrency, deadline, retry delay, and queue-age alerts bound one destination's effect.
- **What if traffic is 10× higher?** Recompute the values in the scale section and measure database write/commit limits, queue partition capacity, and worker/egress headroom before changing architecture.
- **Can retry create another event?** No when the same tenant-scoped key and request fingerprint remain within retention; a different payload with the same key is a conflict.
- **How can one tenant read another tenant's state?** Queries and mutations require tenant ownership checks at the API and storage-access boundary; tests should exercise cross-tenant identifiers.
- **What evidence changes this design?** Measured outbox lag/primary pressure, an ordering requirement, region-loss durability objectives, or highly skewed tenant workloads may change the handoff, partitioning, or cell boundaries.

## Stretch-goal responses

1. **10× peak and one tenant owns 20% of events:** plan about 833 assumed peak events/s and 5,000 attempts/s at six destinations/event. Add per-tenant admission quotas and fair scheduling; consider dedicated cells only if the shared pool cannot meet tenant-isolation SLOs.
2. **EU-only payload residency:** place event payload and its backups in an EU-resident cell, keep keys region-bound, and avoid copying payloads into global logs or traces. Confirm the residency requirement's exact data categories and cross-region support before selecting a topology.
3. **Reduce cost by 30%:** first measure retention and payload read frequency. Shorten or tier cold payload retention only if the replay contract permits it; retain compact event IDs, state, and audit metadata. Compare the measured saving with restore/egress cost and verify the acceptance and delivery SLOs after the change.
