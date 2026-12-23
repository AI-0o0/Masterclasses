# Chapter 00 Design Project: Merchant Webhook Delivery

## Problem statement and learning goals

Design an order platform’s webhook delivery path. Merchants register HTTPS endpoints and receive order-state events. The design must protect the order API from slow merchant endpoints, support retries, and expose delivery history. Practice translating product language into measurable behavior, deriving capacity, stating delivery semantics, and recording a decision with an ADR.

## Functional requirements

1. Accept a stable, uniquely identified order event from the order service.
2. Durably record the event before confirming acceptance to the producer.
3. Deliver events to configured merchant endpoints with a signed payload and stable event ID.
4. Retry transient delivery failures with a bounded policy and record each attempt.
5. Allow an operator or merchant to inspect and request replay while event metadata is retained.

## Non-functional requirements

- Assumed peak ingress: 2,000 events/s; 100 events/s average (5% of peak assumption).
- Durable-accept SLO: 99.9% of valid events accepted within 500 ms over 30 days.
- Event storage must survive one application-process failure after acknowledgment. The project does not prescribe a database replication guarantee; state the one you choose.
- Delivery is at-least-once. A duplicate request is possible after timeout or crash; receiver deduplication uses the stable event ID.
- Durable-accept latency: p50 under 100 ms and p99 under 500 ms at the assumed peak. Availability target is 99.9% request-based over 30 days. A confirmed event and its outbox intent must survive one process crash; durability across database-node or region loss must be stated as an architecture choice.
- State whether ordering is promised and at what key. For the model answer, it is per order, with no global ordering promise.
- Keep enough metadata for seven days of replay. Explain payload retention and PII minimization.

## Scale assumptions and derivation

1. Peak 2,000 events/s and average 100 events/s.
2. Scenario audience: 50,000 active merchant tenants and 100,000 daily active merchant-operator users. These are planning assumptions, not inputs to the event-volume equation.
3. Average payload 2 KiB (2,048 bytes); metadata adds an assumed 512 bytes/event.
4. The average-rate workload, rather than a peak-sustained upper bound, drives the seven-day capacity estimate below.
5. At an assumed 2,560 bytes combined payload and metadata per event, seven-day average-rate raw storage is 154.83 GB, before indexes, replicas, retries, and compression.
6. Peak ingress payload bandwidth is 4.096 MB/s decimal, before HTTP/TLS overhead.
7. Average read/write ratio for the proposed design is 1 status read per 10 event writes, or 0.1:1, as an explicit workload assumption; worker attempt updates add writes and should be measured separately.
8. Treat the 10× retry multiplier as a stress scenario, not steady state; test how it affects worker capacity and queue age.

## Deliverables

Submit one Markdown design document containing: (1) clarified requirements and assumptions; (2) API sketch; (3) data model and uniqueness boundaries; (4) capacity estimate with formulas and units; (5) high-level Mermaid diagram; (6) deep dive into durable acceptance and retry/idempotency; (7) at least five failure cases with detection and mitigation; (8) SLO and operational metrics; (9) cost drivers; and (10) two ADRs, one for durable event handoff and one for per-order ordering. Include active tenants/users, average and peak QPS, read/write ratio, data growth, latency percentiles, availability and durability targets.

## Step-by-step guide

1. Write the acceptance invariant and define exactly when the producer receives success. Hint: identify the durable commit boundary.
2. Ask three questions about ordering, retry horizon, and endpoint ownership. If unanswered, state assumptions.
3. Calculate average/peak event count, bytes/day and peak bandwidth. Separate payload from metadata and note replica/index overhead.
4. Sketch `POST /internal/order-events`, `GET /merchants/{id}/deliveries/{event_id}`, and a replay operation. Define idempotency and authorization.
5. Compare synchronous delivery, direct publish-after-commit, and transactional outbox. Trace a crash between the database write and message publication.
6. Choose an ordering key and explain how a slow endpoint affects later events for that key.
7. Walk through queue backlog, worker crash, endpoint timeout, duplicate delivery, and database failover.
8. Define acceptance and delivery indicators, alerts, retention, and a rollback or migration path.

## Scoring rubric

| Criterion | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Requirements clarity | Vague “reliable” language | Some behaviors but unclear boundary | Explicit behavior and exclusions | Questions expose design-changing uncertainty and assign owners |
| Estimation correctness | No units or math | One estimate, missing assumptions | Average/peak, storage and bandwidth are derived | Sensitivity and retry amplification are quantified |
| Data model | No keys or constraints | Entities listed without invariants | Stable event ID and attempt state modeled | Uniqueness, retention, replay and tenant boundaries are explicit |
| Scalability | Boxes only | Mentions workers or partitions | Identifies queue/DB/endpoint bottlenecks | Gives a staged 10× path and hot-key/backpressure behavior |
| Consistency reasoning | Says “exactly once” | Mentions duplicates | Defines at-least-once and idempotency boundary | Traces ambiguous outcomes and per-order ordering tradeoffs |
| Failure handling | No walkthrough | Lists failures only | Detection and mitigation for key failures | Includes recovery, backlog drain and operator action |
| Operability | No metrics | Generic monitoring | Defines SLO metrics and queue age | Adds burn behavior, replay controls and safe rollout |
| Security | No threat boundary | Mentions TLS | Covers tenant authorization, signatures and payload minimization | Adds SSRF, secret rotation and abuse controls |
| Cost | No cost drivers | Names database/compute | Calculates dominant storage/egress assumptions | Shows retry/replication sensitivity and buy/build trigger |
| Communication | Tool-first narrative | Some reasoning | Clear diagram and decisions | Concise, assumption-led, with alternatives and revisit triggers |

## Self-review checklist

- What exactly has happened when the API returns success?
- Can a database commit succeed while the client sees a timeout?
- What happens when the cache is cold or a merchant endpoint is slow?
- Can one noisy merchant consume all worker capacity?
- What happens to events for one order during retries?
- Does a retry create another logical event or another attempt for the same event?
- Which data is retained, for how long, and who can replay it?
- What dependency is the single point of failure?
- What changes at 10× traffic or 10× retry volume?
- What evidence would make you choose a different handoff mechanism?

## Stretch goals

1. Increase peak traffic 10× and add one merchant responsible for 20% of events; redesign fairness and partitioning.
2. Add an EU-only residency requirement for event payloads while merchants may be elsewhere.
3. Reduce monthly cost by 30% without weakening the durable-accept SLO or seven-day replay promise.

## Model answer

### Requirements and assumptions

The model follows the prompt above. It assumes accepted events can be delivered asynchronously, at least once; ordering is per order; and payloads contain only the minimum order state needed by the merchant. Durable acceptance means the order event and delivery intent commit atomically in one PostgreSQL transaction. These are explicit product assumptions to confirm.

### API sketch

```text
POST /internal/v1/order-events
Idempotency-Key: <event-id>
{ tenant_id, order_id, event_type, occurred_at, payload }
-> 202 { event_id, accepted_at }

GET /v1/merchants/{merchant_id}/deliveries/{event_id}
-> { state, attempt_count, last_attempt_at, next_attempt_at }

POST /v1/merchants/{merchant_id}/deliveries/{event_id}:replay
-> 202 { event_id, replay_request_id }
```

The internal producer authenticates as a service identity. Merchant APIs authorize ownership before showing delivery metadata or requesting replay. A repeated `event_id` with the same payload returns the original acceptance result; a repeated ID with conflicting payload returns a conflict and emits an audit event.

### Data model

- `events(event_id PRIMARY KEY, tenant_id, order_id, event_type, payload_ref, created_at, expires_at)`
- `delivery_state(tenant_id, event_id, destination_id, state, attempt_count, next_attempt_at, lease_epoch, UNIQUE(event_id, destination_id))`
- `delivery_attempts(event_id, destination_id, attempt_no, started_at, finished_at, status_code, error_class)`
- `outbox(outbox_id PRIMARY KEY, event_id, partition_key=order_id, created_at, published_at)`

The uniqueness key makes acceptance idempotent and prevents a producer retry from creating a second event. Attempt rows are append-only during retention; mutable delivery state is a projection. Payload and metadata retention can differ to reduce sensitive-data exposure.

### Capacity estimate

<!-- calc: ch00.project_seven_day_storage_bytes -->
**Verified result:** project_seven_day_storage_bytes=154828800000 bytes (154.83 GB decimal). Indexes, replicas, outbox state and delivery attempts add overhead.

<!-- calc: ch00.project_storage_envelope_bytes -->
**Verified result:** project_storage_envelope_bytes=309657600000 bytes (309.66 GB decimal) using an assumed 2× raw-storage planning factor.

<!-- calc: ch00.project_peak_ingress_MB_per_second -->
**Verified result:** project_peak_ingress_MB_per_second=4.096 MB/s decimal, before TLS/HTTP overhead.

<!-- calc: ch00.project_retry_egress_KB_per_second -->
**Verified result:** project_retry_egress_KB_per_second=245.76 KB/s decimal if retries average 1.2 deliveries/event. Endpoint skew can create much higher local peaks.

### High-level architecture

```mermaid
flowchart LR
  O[Order service] -->|transaction| DB[(PostgreSQL events + outbox)]
  DB --> P[Outbox publisher]
  P --> Q[Partitioned delivery queue]
  Q --> W[Delivery workers]
  W -->|signed HTTPS| M[Merchant endpoint]
  W --> DB
  UI[Merchant console] --> API[Delivery status API]
  API --> DB
```

**Caption:** The order state and outbox row commit together; workers deliver asynchronously and record outcomes. **Legend:** The queue is a durable handoff in this model; database arrows do not imply a cross-system atomic transaction.

### Deep dive: durable acceptance

Naive design: commit order state, then publish to a broker. Crash between these operations loses the notification. Reversing the order permits a notification for an order update that later rolls back. Use a database outbox row in the same local transaction as the state change; a publisher retries until the broker acknowledges. The publisher may publish twice if it crashes after broker acknowledgment but before marking the row published, so consumers and deliveries use event IDs for deduplication. The cost is extra writes, outbox cleanup, publisher monitoring, and a lag objective. If outbox scanning overloads the primary, evaluate CDC or a separate event pipeline based on observed write and lag measurements.

### Deep dive: per-order ordering and endpoint isolation

Partition queue work by `order_id` so one order’s events share a partition and consumer sequence. This offers local order if one active consumer processes that partition serially, but it can make one hot order or blocked endpoint limit throughput. Do not promise global order. A merchant-specific concurrency limit and retry schedule isolate a slow endpoint; after bounded inline attempts, the event waits in a delayed retry path rather than sleeping while holding a worker. Poison destinations are quarantined with operator-visible state.

### Failure analysis

| Failure | Impact | Detection | Mitigation |
|---|---|---|---|
| Order DB commits but publisher is down | Delivery delay, no lost intent | Oldest outbox age | Restart publisher; alert on lag; rate-limited drain |
| Broker accepts publish, publisher crashes before marking row | Duplicate queue record | Duplicate event ID metric | Idempotent delivery state and unique constraints |
| Merchant times out after receiving request | Outcome ambiguous; possible duplicate | Attempt timeout and repeated event ID | At-least-once contract, stable event ID, merchant dedup guidance |
| One endpoint is slow | Worker occupancy and queue age rise | Per-tenant latency and queue age | Per-destination concurrency, deadlines, delayed retry |
| Signing secret rotation is incomplete | Merchant rejects deliveries | Signature failure ratio by key version | Overlap key versions, staged rotation and rollback |

### SLOs and operations

Measure durable acceptance success/latency at the producer-facing boundary, outbox age, queue age, delivery success by attempt class, retry volume, and per-tenant throttling. Alert on user-impacting burn and queue age, not just worker CPU. Keep replay explicit, authenticated, rate-limited, and auditable.

### Cost sketch

The primary cost drivers are seven-day event/attempt storage, database indexes and replicas, broker retention, worker CPU/TLS connections, and outbound egress. With the assumptions above, raw event plus metadata storage is about 154.8 GB per seven days; using the stated 2× planning envelope gives about 310 GB before broker copies and backups. Monthly cost should be modeled as `storage_GB × regional_price_per_GB_month + compute_hours × price_per_hour + egress_GB × price_per_GB + database/broker fixed charges`. Populate prices from the deployment region and date before using this as a budget; no vendor price is assumed here. A 10× retry stress case increases worker work and outbound traffic but should not multiply retained logical events if attempts are modeled separately.

### ADRs

**ADR-001 — Transactional outbox for durable handoff.** Context: producer acknowledgment must not lose delivery intent. Decision: commit order state and outbox row in one database transaction, publish asynchronously, and make publication/consumption idempotent. Alternatives: synchronous merchant call (couples user path to external latency) and publish-after-commit (dual-write gap). Consequences: extra database writes, lag monitoring and cleanup. Reconsider if measured database write capacity or outbox lag fails the objective.

**ADR-002 — Per-order ordering only.** Context: merchants need a coherent sequence for an order, but no global order. Decision: partition by order ID and serialize processing within a partition. Alternatives: global order (throughput bottleneck) and no ordering (simpler, but merchants must reconstruct state). Consequences: hot-order stalls and partition skew. Reconsider if consumer evidence shows ordering is unused or insufficient.

### Rejected alternatives

Synchronous webhook calls were rejected because a merchant’s latency becomes order-path latency. A direct database-to-broker dual write was rejected because no atomic commit spans both systems. Global ordering was rejected because it introduces a shared bottleneck without a stated user need. A cache is not part of the source-of-truth path; status reads may use a cache later if measured load warrants it.
