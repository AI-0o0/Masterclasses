# 01. Estimation and Numbers

## Overview

System estimates turn product descriptions into resource questions. “Many customers use it” becomes requests per second; “keep history” becomes bytes retained over a stated interval; “fast” becomes a latency boundary and percentile. The result is not a prediction. It is a transparent model that lets a reviewer change an assumption and see which design decision moves.

This unit first develops five workload estimates for Relay, a hypothetical event-delivery service, then compares one capacity estimate each for a URL shortener, chat, object storage, and payments. Every workload and number is an explicit teaching assumption, not a real-company benchmark. The arithmetic is reproducible in [`calc/ch01-estimates.json`](../../calc/ch01-estimates.json), [`calc/ch01-systems.json`](../../calc/ch01-systems.json), and the [standard-library lab](../../labs/ch01-estimation/README.md). Numbers from hardware latency tables are historical reference points, not present-day service guarantees.

## Learning Objectives

- Convert daily activity into average and peak [QPS](../../GLOSSARY.md#qps) or throughput with units and explicit peak assumptions.
- Compare workload estimates across five product types without treating one traffic pattern as universal.
- Estimate read/write mix, storage growth, network bandwidth, and work in flight.
- Use powers of two for quick mental bounds while keeping decimal and binary units distinct.
- Read latency reference tables as order-of-magnitude context, then measure the actual workload.
- Identify which assumptions dominate an estimate and what evidence would replace them.

## Concept: Back-of-the-envelope estimation

A useful estimate starts with a workload, not a component. Count user actions or stored objects, translate them into a rate or byte quantity, state how the workload changes over time, and only then compare the result with a system boundary. The basic chain is `product behavior → workload count → rate/size → peak or retention envelope → candidate bottleneck`. “Assume 5× peak” is not a fact; it is a placeholder until traffic measurements or a traffic model are available.

```mermaid
flowchart LR
  P[Product actions] --> C[Count per time window]
  C --> U[Normalize units]
  U --> S[Average and peak shape]
  S --> R[Resource estimate]
  R --> E[Compare with measured capacity]
  E -. new evidence .-> P
```

**Caption:** Start from product activity, make the units comparable, and revise the estimate when measurements replace assumptions. **Legend:** The dotted arrow means feedback to the workload model; it is not a runtime request.

### Numbers and worked example

All five examples below use the same hypothetical service, Relay. The traffic counts and sizes are scenario assumptions, not customer measurements. A 24-hour day has `24 h/day × 60 min/h × 60 s/min = 86,400 s/day`. We use decimal product storage units: `1 GB = 1,000,000,000 bytes` and `1 TB = 1,000,000,000,000 bytes`.

**Worked estimate 1 — accepted-event rate.** Assumptions: (1) Relay accepts 1,200,000 events/day; (2) that daily count is spread uniformly for the average-rate calculation; (3) a provisional peak is 6× average. The peak factor is a scenario choice that should later be replaced by observed minute-level traffic. Average rate is `1,200,000 events/day ÷ 86,400 s/day = 13.8889 events/s`; peak rate is `13.8889 events/s × 6 = 83.3333 events/s`. Do not round until the formula is shown.

<!-- calc: ch01.avg_ingest_qps -->
**Verified result:** average_ingest_qps=13.8889 events/s.

<!-- calc: ch01.peak_ingest_qps -->
**Verified result:** peak_ingest_qps=83.3333 events/s.

**Worked estimate 2 — read/write mix.** Assumptions: (1) clients make 12,000,000 status reads/day; (2) they submit 1,200,000 new events/day; (3) both counts use the same 24-hour window. The request-count ratio is `12,000,000 reads/day ÷ 1,200,000 writes/day = 10 reads/write`. Average status-read traffic is `12,000,000 ÷ 86,400 = 138.8889 reads/s`; the average event-write rate is the result above. This ratio does not tell us bytes per read or write, and it does not prove the database will be read-bound: cache hit rate, query shape, indexes, and write amplification still matter.

<!-- calc: ch01.status_read_write_ratio -->
**Verified result:** status_reads_per_event_write=10 reads/write.

<!-- calc: ch01.average_status_read_qps -->
**Verified result:** average_status_read_qps=138.8889 reads/s.

The complete Relay calculation ledger, including the storage, bandwidth, and concurrency estimates below, is [`calc/ch01-estimates.json`](../../calc/ch01-estimates.json). Martin Kleppmann’s *Designing Data-Intensive Applications* (1st ed., 2017), Chapter 1, “Describing Load” and “Describing Performance,” explains why request rate, read/write ratio, and latency distributions are separate workload descriptions; see [S06](../../SOURCES.md#s06).

#### One estimate each for five product systems

The Relay calculations above answer several capacity questions for one workload. These four additional scenarios show why assumptions must be restated for each product. They are not estimates of real services, and each row isolates one sizing dimension rather than claiming a complete capacity plan.

| System | Explicit scenario assumptions | Derived workload question |
|---|---|---|
| Relay event delivery | 1,200,000 events/day and a provisional 6× peak | 83.33 accepted events/s peak, calculated above |
| URL shortener | 10,000,000 redirects/day; provisional 10× peak | Daily average redirects/s multiplied by the peak factor |
| Chat | 500,000 daily active users, 20 messages/user/day, 8 recipients/message, 6× peak | Peak downstream delivery attempts/s after fan-out |
| Object storage | 100,000 uploads/day, 5 MB/object, 30-day retention; decimal MB/TB | Logical retained object bytes before replicas and metadata |
| Payment API | 2,000,000 transfers/day; provisional 8× peak | Peak transfer operations/s, before retries or internal ledger writes |

For the URL shortener, `10,000,000 redirects/day ÷ 86,400 s/day × 10 = 1,157.4074 redirects/s` at the assumed peak. The average is about 115.74 redirects/s.

<!-- calc: ch01.url_shortener_peak_qps -->
**Verified result:** url_shortener_peak_redirect_qps=1157.4074 redirects/s.

For chat, the assumed daily message count is `500,000 users × 20 messages/user/day = 10,000,000 messages/day`. Peak delivery attempts are `10,000,000 ÷ 86,400 × 6 peak × 8 recipients = 5,555.5556 delivery attempts/s`. The recipient count is a scenario average; it does not model online presence, retries, or hot group chats.

<!-- calc: ch01.chat_peak_delivery_attempts -->
**Verified result:** chat_peak_delivery_attempts=5555.5556 attempts/s.

For object storage, decimal units give `100,000 objects/day × 5,000,000 bytes/object × 30 days ÷ 1,000,000,000,000 bytes/TB = 15 TB` retained logically. Replicas, versions, incomplete uploads, metadata, and deletion lag are excluded.

<!-- calc: ch01.object_storage_30d_logical_tb -->
**Verified result:** object_storage_30d_logical=15 TB.

For payments, the assumed average is `2,000,000 transfers/day ÷ 86,400 s/day = 23.1481 transfers/s`; multiplying by the provisional 8× peak gives about 185.1852 transfers/s. The ledger’s posting count may be several times the API transfer count, so this is not a database write-QPS estimate.

<!-- calc: ch01.payment_peak_transfer_tps -->
**Verified result:** payment_peak_transfer_tps=185.1852 transfers/s.

### Tradeoffs

| Estimation choice | Useful when | Cost of being wrong |
|---|---|---|
| Daily average | Comparing broad usage or retained volume | Bursts and scheduled peaks disappear inside the average |
| Peak multiplier | Early capacity planning has no fine-grained traffic history | An arbitrary multiplier can either waste money or under-size the service |
| Request count | Request handling is the limiting work | Equal request counts hide large payloads and expensive operations |
| Read/write ratio | Comparing access-pattern pressure | It ignores query cost, bytes, indexes, caching, and contention |
| Range instead of a point estimate | Product behavior is uncertain | A wide range can be hard to act on until the dominant uncertainty is narrowed |

> **Rule of Thumb:** State the workload window, unit, and whether a rate is average or peak every time you write a rate. A bare “80 QPS” is ambiguous.

### Failure walkthrough

Suppose a team provisions workers for the average event rate of about 14 events/s and assumes that the queue will absorb any excess. A burst reaches the assumed 83 events/s peak. If worker capacity still tracks only the average, arrivals exceed service for the burst duration and queue age grows. A durable queue prevents immediate loss, but it does not make the backlog disappear: the team must know burst duration, worker service rate, retry volume, and the maximum acceptable delay. Detection is queue depth and oldest-message age; recovery is to add bounded worker capacity or shed/defer noncritical work while protecting the durable acceptance path.

### Lab or verified calculation

From the repository root, run `(cd labs/ch01-estimation && python3 -m unittest discover -s tests -v)` and `python3 labs/ch01-estimation/main.py`. The lab prints all five Relay estimates and tests workload-preserving rate conversion, storage scaling, fan-out, wire overhead, Little’s Law, and an upper power-of-two bound. It omits burst shape, tenant skew, retries, hardware limits, and the statistical distribution of service times; its result is arithmetic evidence, not a capacity benchmark. The chapter ledger can be recomputed with `python3 scripts/check-math.py`.

### Common misconceptions

> **Warning:** An average is not a peak. A low daily average can coexist with a high short burst.

> **Warning:** A request-count ratio is not a resource ratio. One write can be more expensive than many indexed reads, or vice versa.

> **Tip:** Use a range when the input is uncertain, then identify the measurement that would shrink that range. Precision in arithmetic does not improve a weak assumption.

### What breaks at 10x and 100x

At a 10× or 100× workload multiplier, traffic, stored bytes, and egress can grow by the same multiplier only if per-user behavior, payload sizes, retention, and fan-out stay constant. Those are conditional statements, not guaranteed scaling laws. At larger scale, retry amplification, hot tenants, burst duration, and replication/index overhead can grow differently. Re-estimate each dimension independently instead of multiplying one headline QPS number and calling the system sized.

### Interview questions

<details><summary>1. What is the difference between average and peak QPS?</summary>

Average QPS is total eligible requests divided by the full measurement duration. Peak QPS is a maximum over a chosen interval, such as a one-minute window. The peak interval must be stated because a one-second spike and a one-hour plateau need different capacity and queue assumptions.
</details>

<details><summary>2. How do you estimate QPS when only daily active users are known?</summary>

Assume or ask for actions per active user per day, multiply to get requests/day, then divide by 86,400 seconds/day for an average. Apply a separately stated peak factor only as an initial scenario. Validate the action count and peak shape with analytics or sampled traffic.
</details>

<details><summary>3. Why is a read/write ratio not enough to choose a database?</summary>

It counts operations but not their cost. Payload sizes, indexes, query selectivity, cache behavior, transaction shape, write amplification, and latency objectives can reverse the apparent balance. Use the ratio to frame workload, then estimate the operations and bytes that actually matter.
</details>

<details><summary>4. What would you ask before accepting the 6× peak assumption?</summary>

I would ask what interval defines peak, whether retries are included, how traffic varies by hour and tenant, whether a known event creates a burst, and what queue delay is acceptable. I would replace the factor with a measured distribution or a named stress scenario as soon as evidence exists.
</details>

## Mid-chapter exercise: Convert a daily count into a peak rate

**Task:** Estimate an event API’s average and peak ingress from 3,000,000 requests/day. **Requirements:** use a 24-hour day, show the unit conversion, and use an explicitly labeled 8× peak assumption. **A good answer includes:** average requests/s, peak requests/s, and a sentence explaining why the peak factor needs traffic evidence. **Hint:** divide the daily count by `24 × 60 × 60`, then multiply by the assumed factor. **Difficulty:** Easy. Model answer: [exercise 01-01](../../exercises/ch01/01-traffic.md).

## Concept: Powers of two and storage envelopes

Powers of two make binary quantities easy to estimate mentally: doubling the exponent doubles the number of bits in a byte count, and a small table gives useful anchors. They are a shortcut for scale, not a replacement for exact arithmetic. Keep binary capacity units (`KiB`, `MiB`, `GiB`, `TiB`) separate from decimal product units (`KB`, `MB`, `GB`, `TB`). This chapter uses SI decimal bytes for storage estimates and calls out binary values in this table.

```mermaid
flowchart TD
  N[Objects per day] --> B[Bytes per object]
  B --> D[Daily logical bytes]
  D --> T[Retention window]
  T --> R[Replicas and index allowance]
  R --> C[Capacity envelope]
  C --> M[Round for mental scale only]
```

**Caption:** Capacity grows from object count and object size, then retention and physical-copy assumptions turn logical bytes into a planning envelope. **Legend:** The final rounding is a communication aid; it is not a storage allocation command.

### Numbers and worked example

| Binary expression | Exact count | Byte interpretation |
|---:|---:|---|
| `2^0` | 1 | 1 item or byte |
| `2^10` | 1,024 | 1 KiB = 1,024 bytes |
| `2^20` | 1,048,576 | 1 MiB = 1,048,576 bytes |
| `2^30` | 1,073,741,824 | 1 GiB = 2^30 bytes |
| `2^40` | 1,099,511,627,776 | 1 TiB = 2^40 bytes |

Each exact value is `2^n`; the byte interpretation assumes one unit is exactly the stated power of two. For a rough memory check, 10^9 bytes is about 0.93 GiB, while 1 GB is exactly 10^9 bytes by the decimal convention used here. Do not label 2^30 bytes as 1 GB.

**Worked estimate 3 — retained event storage.** Assumptions: (1) Relay accepts 1,200,000 events/day; (2) each stored event averages 25,000 bytes including the modeled metadata; (3) retention is 90 days at a constant event rate; (4) the physical planning envelope uses three full copies; (5) indexes and operational metadata add 20% after replication; (6) displayed storage is decimal. Daily logical growth is `1,200,000 events/day × 25,000 bytes/event = 30,000,000,000 bytes/day = 30 GB/day`. Ninety days is `30 GB/day × 90 days = 2.7 TB` logical. The planning envelope is `2.7 TB × 3 copies × 1.2 = 9.72 TB`. The 20% is an assumption, not a universal database overhead. Backups, temporary compaction space, deletion lag, and free-space headroom are not included.

<!-- calc: ch01.raw_storage_gb_per_day -->
**Verified result:** raw_storage_gb_per_day=30 GB/day.

<!-- calc: ch01.logical_retained_tb_90d -->
**Verified result:** logical_retained_storage_tb=2.7 TB.

<!-- calc: ch01.physical_retained_tb_90d -->
**Verified result:** planning_storage_tb=9.72 TB.

**Worked estimate 4 — delivery bandwidth.** Assumptions: (1) peak event ingress is 83.3333 events/s from Worked estimate 1; (2) each event fans out to six destinations on average, before retries; (3) each delivery body is 25,000 bytes; (4) framing and protocol overhead add an illustrative 15%; (5) network rates are decimal bits/s, so 1 Mbps is 1,000,000 bits/s. Peak deliveries are `83.3333 events/s × 6 destinations/event = 500 delivery attempts/s`. Egress is `500 attempts/s × 25,000 bytes/attempt × 1.15 × 8 bits/byte ÷ 1,000,000 bits/Mbps = 115 Mbps`. This is offered payload plus a coarse overhead factor, not a full packet-level estimate; retries, compression, connection reuse, TLS record sizing, and response bytes are omitted.

<!-- calc: ch01.peak_delivery_qps -->
**Verified result:** peak_delivery_attempts_qps=500 attempts/s.

<!-- calc: ch01.wire_egress_mbps -->
**Verified result:** peak_wire_egress_mbps=115 Mbps.

### Tradeoffs

| Choice | Benefit | Cost or uncertainty |
|---|---|---|
| Round a capacity figure to the next binary power | Makes a mental upper bound quick to communicate | Can overstate requirements substantially; never provision from the rounded value alone |
| Use exact decimal byte arithmetic | Matches common product quotas, bills, and network-rate labels | A binary system may display a different GiB/TiB value |
| Include replicas in capacity | Avoids confusing logical data with physical copies | Replica count does not include backups, snapshots, repair space, or all index behavior |
| Add an explicit overhead factor | Provides an early envelope when schema details are incomplete | The factor must be checked against the chosen storage engine and measured data |
| Estimate bandwidth from payload bytes | Exposes a network bottleneck early | Headers, compression, TLS, retransmits, responses, and burst shape need further modeling |

### Failure walkthrough

The team sizes disk for the logical 90-day event volume and forgets that the service stores multiple copies plus indexes. An import or compaction then consumes the remaining free space, writes slow down, and queue age rises. Alert on free bytes and write latency before exhaustion; compare measured bytes per event and engine overhead with this estimate; reserve repair/compaction headroom and test retention deletion. A replication factor is not a complete disk budget.

### Lab or verified calculation

The lab prints the Relay logical-retention and planning figures, plus a round-up to a binary power of two. The output intentionally labels the binary bound as a mental upper bound, not a provisioning recommendation. To recompute the arithmetic records, run `python3 scripts/check-math.py`; to see how the model behaves when destination count changes, follow the change-the-model exercise in the [lab README](../../labs/ch01-estimation/README.md).

### Common misconceptions

> **Warning:** `GB` and `GiB` are not synonyms. If a storage value is binary, label it.

> **Warning:** Replication multiplies stored bytes; it does not necessarily multiply inbound bandwidth by the same factor. Replica placement and write protocol matter.

> **Tip:** A single “bytes per record” value should state whether it includes metadata, indexes, compression, and tombstones.

### What breaks at 10x and 100x

With 10× or 100× more events, raw storage and payload bandwidth scale linearly only if record size, retention, fan-out, and retry behavior remain fixed. Those assumptions often fail first: larger records change the byte rate, a popular tenant changes fan-out, and longer outage recovery creates retries. At the larger scale, replace generic overhead factors with measurements from the selected database, object store, and network path.

### Interview questions

<details><summary>1. How do you estimate retained storage?</summary>

Multiply records per time window by average stored bytes per record, then by retention duration. State decimal or binary units. Separately account for replicas, indexes, backups, compaction/repair headroom, and deletion delay; avoid hiding all of those in an unexplained multiplier.
</details>

<details><summary>2. Why is a 20% metadata allowance only a planning assumption?</summary>

Index and metadata size depends on schema, key design, engine, compression, tombstones, and access patterns. Measure a representative dataset on the selected system and compare actual physical bytes with logical payload bytes before treating a factor as capacity evidence.
</details>

<details><summary>3. How do you convert payload bytes/s to network bits/s?</summary>

Multiply attempts/s by average body bytes/attempt, apply an explicit overhead factor if the estimate needs one, then multiply by 8 bits/byte. Divide by 1,000,000 for decimal Mbps or by 1,000,000,000 for decimal Gbps. Include responses and retry traffic when they cross the same network boundary.
</details>

## Mid-chapter exercise: Estimate a retained-data envelope

**Task:** Estimate storage for 80,000 records/day at 1,500 bytes/record over 30 days with three full copies. **Requirements:** show daily raw growth, logical retained bytes, physical replicated bytes, and exclusions. **A good answer includes:** decimal units and a warning that indexes, backups, and repair headroom are excluded. **Hint:** multiply count × bytes × days, then multiply by copy count. **Difficulty:** Easy. Model answer: [exercise 01-02](../../exercises/ch01/02-storage.md).

## Concept: Latency, fan-out, and work in flight

Latency is elapsed time across a defined boundary; it is not interchangeable with throughput (completed work per unit time) or bandwidth (bytes or bits moved per unit time). Averages describe central behavior but can hide a slow tail. Report a percentile such as p95 or p99 with the request boundary and time window. Percentiles from independent calls do not simply add: if one user request waits for many downstream calls, its completion can be held by the slowest required branch. Fan-out and hedging therefore change both tail latency and load. A hedge may reduce a waiting tail when the duplicate can run independently, but it consumes additional capacity and can amplify overload.

```mermaid
sequenceDiagram
  participant C as Client request
  participant A as API
  participant Q as Durable queue
  participant W as Delivery workers
  participant D1 as Destination 1
  participant D2 as Destination 2
  C->>A: Submit event
  A->>Q: Persist event and delivery work
  Q-->>A: Durable acknowledgement
  A-->>C: Accepted response
  Q->>W: Schedule delivery attempts
  par Fan-out
    W->>D1: Deliver event
  and
    W->>D2: Deliver event
  end
```

**Caption:** The API response measures durable acceptance while outbound delivery has its own latency and fan-out. **Legend:** `par` means concurrent branches; the sketch does not promise atomic delivery or exactly-once effects.

### Numbers and worked example

The latency table below is a deliberately historical scale reference. Jeff Dean’s “Software Engineering Advice from Building Large-Scale Distributed Systems,” a Stanford CS295 lecture dated April 26, 2007, lists these rows on the “Numbers Everyone Should Know” slide. Values are from that lecture’s hardware and network context. They vary with hardware, software, load, network path, and era, and they are not service-level guarantees or modern benchmark claims. The full slide also lists cache, memory, disk, and network figures; the selected rows are used to compare orders of magnitude.

| Operation in the 2007 lecture | Lecture value | Unit conversion shown here |
|---|---:|---:|
| Main-memory reference | 100 ns | 0.0001 ms (`100 ÷ 1,000,000`) |
| Round trip within the same data center | 500,000 ns | 0.5 ms |
| Disk seek | 10,000,000 ns | 10 ms |
| Read 1 MB sequentially from disk | 30,000,000 ns | 30 ms |
| Packet round trip from California to the Netherlands and back | 150,000,000 ns | 150 ms |

<!-- calc: ch01.dc_rtt_ms -->
**Verified result:** same_datacenter_round_trip=0.5 ms.

<!-- calc: ch01.network_1mb_ms -->
**Verified result:** network_transfer_1mb_time=10 ms.

<!-- calc: ch01.cross_continent_rtt_ms -->
**Verified result:** cross_continent_round_trip=150 ms.

The 10 ms conversion is the lecture’s separate row “Read 1 MB sequentially from network,” shown as 10,000,000 ns; it is not the sequential disk row. This table is for order-of-magnitude reasoning only. A current production design needs measurements for its own hardware, software, payload, concurrency, and network path. The SRE text likewise treats latency as a user-visible measurement problem, not a fixed property of a component; see *Site Reliability Engineering* (Beyer et al., 1st ed., 2016), Chapter 6, “Monitoring Distributed Systems,” [S07](../../SOURCES.md#s07).

**Worked estimate 5 — mean deliveries in flight.** Assumptions: (1) Relay reaches 500 delivery attempts/s at the modeled peak; (2) mean time from worker dispatch to response is 0.3 s; (3) the interval is stable enough for Little’s Law, `L = λW`, to apply. Then `500 attempts/s × 0.3 s = 150 attempts` in flight on average. The 0.3 s is a mean for this estimate, not p95 or p99. If the same 500 attempts/s arrival rate is sustained while mean time rises to 1 s, the mean in-flight work becomes 500; if workers cannot serve arrivals at that rate, the queue grows rather than remaining in steady state. Little’s original proof is John D. C. Little, “A Proof for the Queuing Formula: L = λW” (1961), [S09](../../SOURCES.md#s09).

<!-- calc: ch01.inflight_deliveries -->
**Verified result:** mean_inflight_deliveries=150 requests.

### Tradeoffs

| Technique | Benefit | Cost or condition |
|---|---|---|
| Mean latency | Useful for Little’s Law and total work estimates | Hides slow user-visible tails |
| p95/p99 latency | Makes tail behavior visible | Requires enough samples and correct aggregation boundaries |
| Parallel fan-out | Can reduce elapsed time when independent calls run concurrently | Adds request load; the slowest required branch can dominate completion |
| Hedged request | Can bypass a slow replica after a delay | Duplicates work and may worsen overload; cancel or deduplicate safely |
| Little’s Law | Relates average in-flight work, arrival rate, and time in system | Does not predict burst queues or unstable systems by itself |

### Failure walkthrough

Relay’s average response time looks healthy, but one slow destination increases delivery time for many events. More requests remain in flight, worker connection pools fill, and queued work ages. A naive retry policy sends still more traffic to the slow destination. Detect the shift with p95/p99 delivery latency, connection-pool saturation, retry rate, and oldest queue age. Bound retries with deadlines and backoff, isolate slow destinations, and preserve durable acceptance while delivery catches up. A percentile alone is not a recovery plan; pair it with a failure boundary and a load-control action.

### Lab or verified calculation

The lab applies Little’s Law to the stated mean delivery time and tests that `500 attempts/s × 0.3 s` produces the displayed in-flight estimate. It also prints fan-out and wire load. The model assumes a stable interval and one mean service-time value. It omits queue distributions, concurrency limits, service-time variance, slow-destination correlation, and hedged retries. Those require a queueing model or a load test with an explicit workload.

### Common misconceptions

> **Warning:** A p99 latency of 200 ms does not mean every request finishes within 200 ms. It means the measured 99th percentile is at or below that threshold for the specified population and window.

> **Warning:** Adding downstream p99 values is not a correct general way to calculate an end-to-end p99. Correlation, concurrency, optional branches, and sample populations matter.

> **Tip:** State whether a latency includes queue wait, network transit, retries, and response transmission. A timer without boundaries is hard to compare.

### What breaks at 10x and 100x

At higher arrival rates, any fixed mean service time implies more work in flight by `L = λW`; if service capacity does not grow, queue wait changes the time-in-system term and the queue can become unstable. Fan-out multiplies downstream work, so a small increase in destinations can matter as much as a higher request rate. Hedging can recover a tail at moderate load and make saturation worse when every caller duplicates work. Re-measure the latency distribution and capacity under the increased workload instead of extrapolating a single percentile.

### Interview questions

<details><summary>1. What does Little’s Law tell you in a service design?</summary>

For a stable system, average work in the system `L` equals average arrival rate `λ` times average time in the system `W`. With compatible boundaries and units, it gives an in-flight estimate. It does not tell you the worker count, burst queue size, or whether the system can keep up.
</details>

<details><summary>2. Why can fan-out worsen p99 latency?</summary>

When a response waits for multiple required branches, its completion depends on the slowest branch. More branches create more chances for one slow result, even if each individual dependency has an unchanged distribution. Optional branches, deadlines, caching, partial responses, and independence assumptions affect the result.
</details>

<details><summary>3. When can hedging help, and what does it cost?</summary>

Hedging can help when a small fraction of calls are unusually slow and a duplicate can reach an independent replica. It costs extra work and may worsen load; use a delay, cancellation, deadlines, and idempotent or deduplicated effects. Avoid it when the duplicate shares the same bottleneck or when the service is already saturated.
</details>

<details><summary>4. Why should a latency table never be quoted as an SLO?</summary>

Its figures come from a particular implementation, machine, network, and measurement boundary. Production latency also depends on load, software versions, queueing, variance, and failure behavior. Use a table to form a hypothesis, then measure the actual user-visible operation and define the objective at that boundary.
</details>

## Mid-chapter exercise: Estimate work in flight and diagnose a tail

**Task:** A service sustains 12,000 requests/s and has a 25 ms mean time in system. Estimate average in-flight requests, then explain why p99 latency is not a substitute for the mean in Little’s Law. **Requirements:** convert milliseconds to seconds, state the stability assumption, and name one failure signal beyond average latency. **A good answer includes:** the numeric average in-flight result and a queue-age or saturation signal. **Hint:** `L = λW`; use seconds so units cancel correctly. **Difficulty:** Medium. Model answer: [exercise 01-03](../../exercises/ch01/03-inflight.md).

## Chapter design project

Design Relay, a webhook-style order-event delivery service, using the estimates in this chapter as starting assumptions. Your design must accept an event durably, send it to subscribed destinations asynchronously, and make delivery state inspectable. The design should let an engineer replace assumptions without rewriting the whole estimate.

### Problem and goals

Build a service boundary for accepting order events and delivering them to configured customer endpoints. The goal is a reviewable first design that can explain request load, data growth, egress, concurrency, failure handling, and the conditions that would force a scaling change.

### Functional requirements

1. Accept an event with a customer-scoped idempotency key and return an event identifier only after durable acceptance.
2. Allow customers to configure destination endpoints and event filters.
3. Deliver accepted events asynchronously and record each destination’s attempt state.
4. Retry transient failures with a bounded policy and support inspection of recent delivery state.
5. Prevent one customer’s traffic from consuming all worker capacity.

### Non-functional targets

- Provisional acceptance objective: 99.9% of valid submissions are durably accepted within 200 ms over a 30-day measurement window. This is a product target for the exercise, not a measured result.
- Provisional delivery objective: for a healthy destination, 95% of first attempts begin within 30 seconds of durable acceptance. This is not a promise that an external customer endpoint responds successfully.
- Preserve accepted event bytes for 90 days in the exercise model.
- The API must return a stable result for repeated submissions with the same customer-scoped idempotency key.

### Scale assumptions and derivations

Use Relay’s numbered scenario assumptions from the concept sections: 1,200,000 event submissions/day, 12,000,000 status reads/day, 25,000 stored bytes/event, six destinations/event on average, a six-times event peak, 90-day retention, three modeled copies, and a 20% index/metadata allowance. The five checked estimates are in [`calc/ch01-estimates.json`](../../calc/ch01-estimates.json): average/peak ingress, read/write ratio and average reads, daily and retained storage, fan-out bandwidth, and mean in-flight delivery work. Keep the 15% wire-overhead assumption separate from application payload bytes. State which additional measurements you need before provisioning hardware: burst duration, destination response-time distribution, record-size distribution, retry rate, and storage-engine overhead.

### Exact deliverables

- API sketch for submission, destination configuration, and delivery-state lookup.
- Data model with keys, idempotency boundary, retention, and query paths.
- Capacity worksheet that cites the five calculation IDs and labels every rate as average or peak.
- Mermaid architecture diagram with the durable acceptance boundary and asynchronous delivery path.
- Two deep dives: fan-out/retry control and destination isolation/capacity.
- Failure table with impact, detection, mitigation, and recovery for at least five failures.
- At least three ADRs, each with an alternative, consequence, evidence assumption, and reconsideration trigger.
- Security, observability, operational rollout, and cost model expressed with named variables where prices are unknown.

### Ordered milestones

1. **Scope:** identify the durable-acceptance promise, destination delivery semantics, and exclusions.
2. **Workload:** restate assumptions, check units, and mark the uncertain inputs.
3. **Data and API:** define idempotency, event state, destination state, and access patterns.
4. **Architecture:** draw synchronous and asynchronous boundaries and identify the source of truth.
5. **Deep dives:** calculate fan-out and work in flight; choose bounded retry, backpressure, and per-customer isolation behavior.
6. **Operations:** define SLO measurements, alerts, retention, rollout, and what evidence triggers redesign.
7. **Review:** record rejected alternatives and the conditions that would make them preferable.

### Rubric

| Dimension | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Requirements | Acceptance and delivery are conflated | Main behavior is present, boundaries unclear | Durable acceptance and async delivery are explicit | Targets, exclusions, and customer-visible semantics are measurable |
| Estimation | No units or derivation | Some arithmetic, peak/retention unclear | All five estimates and assumptions reconcile | Sensitivity and measurement plan identify dominant uncertainties |
| Data model | Keys and state are missing | Basic event record only | Idempotency, destination attempts, and retention are covered | Access paths and uniqueness boundaries are justified |
| Scalability | “Add servers” only | One bottleneck named | Fan-out, storage, and queue scaling are addressed | Concrete 10×/100× reconsideration triggers are stated |
| Consistency | Duplicate behavior is unspecified | Idempotency mentioned without scope | Customer-scoped idempotency and delivery semantics are defined | Concurrent duplicate and replay behavior is traced |
| Failures | Happy path only | Failure list without detection | Detection and recovery cover key dependencies | Overload, retries, and partial failures have bounded effects |
| Operations | No SLO or rollout | Metrics named generically | Boundary-specific SLOs and alerts are stated | Drill, rollback, and capacity evidence are included |
| Security | No tenant boundary | Authentication only | Authorization, secrets, and abuse controls are included | Threats are tied to data and operational mitigations |
| Cost | No cost model | One ungrounded estimate | Cost categories and scenario variables are explicit | Sensitivity to egress, retention, and retries is quantified |
| Communication | Diagram or decisions are missing | Choices listed without reasons | Tradeoffs and assumptions are reviewable | Evidence and reconsideration triggers make the design easy to revise |

### Self-review questions

- Does a success response mean the event and delivery work are durably recorded?
- Can a retry after a lost response create a second logical event?
- Which exact assumption dominates storage and egress?
- What happens to accepted work when one destination is slow for an extended period?
- How can a customer inspect delivery status without reading another customer’s state?

### Stretch goals

- Add per-destination ordering and explain the throughput cost.
- Model retry traffic under an outage and show a bounded recovery policy.
- Compare queue-per-customer, shared queue with fair scheduling, and partitioned queue options.

The complete model answer is [Relay design and estimate ledger](../../designs/ch01-relay-design.md).

## Recap

- Start estimates from behavior and count work over a stated time window.
- Convert daily totals to average rates with units; state peak assumptions separately.
- A read/write ratio describes counts, not operation cost.
- Storage follows object count, object size, retention, copies, and indexes.
- Bandwidth needs bytes per operation, operations per second, overhead, and decimal bit-rate units.
- Powers of two are useful mental anchors when their binary units remain labeled.
- Latency numbers are context; user-visible latency needs a boundary, sample population, and percentile.
- Little’s Law estimates mean in-flight work in a stable system; it does not size bursts by itself.
- Fan-out and retries multiply downstream work, while hedging trades extra load for potential tail reduction.
- Keep assumptions in the model so measurement can replace them.

## Self-check quiz

1. Which assumptions are necessary to turn a daily request count into a peak QPS estimate?
2. If the daily Relay counts are the ones used in Worked estimate 2, what is the average status-read rate?
3. Why is `2^30` bytes labeled `GiB`, not decimal `GB`?
4. What does Little’s Law estimate, and what condition limits its use?
5. A destination slows down and retry traffic rises. Name one signal and one control that stop the queue from silently becoming an overload amplifier.

<details><summary>Answers</summary>

1. State the observation window, count of requests, the averaging duration, and the peak interval or multiplier. Daily count divided by seconds/day is average; peak requires measured or assumed workload shape.
2. `12,000,000 reads/day ÷ 86,400 s/day = 138.8889 reads/s average`, as recorded in `ch01.average_status_read_qps`.
3. `GiB` is the binary unit for `2^30` bytes, equal to 1,073,741,824 bytes. Decimal GB is 1,000,000,000 bytes.
4. It estimates average work in the system as arrival rate times mean time in system for a stable interval. It does not size an unstable or bursty queue by itself.
5. Queue age, retry rate, worker saturation, or destination latency can expose the problem. A bounded retry budget, exponential backoff, per-destination bulkhead, or load shedding can limit amplification while accepted work remains durable.
</details>

## Further reading

- [S06 — Martin Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), Chapter 1](../../SOURCES.md#s06), especially “Describing Load” and “Describing Performance.”
- [S07 — Beyer et al., *Site Reliability Engineering*, 1st ed. (2016), Chapter 6](../../SOURCES.md#s07), for user-visible monitoring and latency distributions.
- [S09 — John D. C. Little, “A Proof for the Queuing Formula: L = λW” (1961)](../../SOURCES.md#s09), for the queueing relation used in the in-flight estimate.
- [S37 — Jeff Dean, “Software Engineering Advice from Building Large-Scale Distributed Systems” (Stanford CS295 lecture, 2007)](../../SOURCES.md#s37). Its latency values are dated context, not current service guarantees.
