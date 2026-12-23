# 02. Performance Fundamentals

## Overview

Performance describes a workload at a named boundary. A service can complete many small requests per second yet move few bytes, or move large responses while giving an individual user a slow response. This unit separates latency, throughput, and bandwidth; explains percentiles and fan-out tails; derives work in flight with Little’s Law; and uses a narrow queue model to show why delay rises near saturation. These models identify what to measure next; they do not guarantee production behavior. See the [calculation records](../../calc/ch02-performance.json), [queueing lab](../../labs/ch02-queueing/README.md), and [project model answer](../../designs/ch02-performance-review-api.md).

## Learning Objectives

- Define [latency](../../GLOSSARY.md#latency), [throughput](../../GLOSSARY.md#throughput), and [bandwidth](../../GLOSSARY.md#bandwidth) at a specific boundary.
- Interpret [percentile latency](../../GLOSSARY.md#percentile-latency) as a property of a population and observation window.
- Explain required [fan-out](../../GLOSSARY.md#fan-out) tails and the load costs of hedging.
- Apply [Little’s Law](../../GLOSSARY.md#littles-law) with consistent units and a stable-system boundary.
- Explain how arrival rate, service capacity, utilization, queue growth, and [saturation](../../GLOSSARY.md#saturation) relate.
- Identify simplified-model limits and measurements that can replace assumptions.

## Concept: Latency, throughput, and bandwidth

A request is one unit of work crossing a boundary. Latency is elapsed time for a chosen operation; throughput is completed work per unit time; bandwidth is bytes or bits crossing a link per unit time. These measures can be related but do not substitute for each other. A dashboard endpoint may have low mean latency while response payloads saturate a network link.

```mermaid
flowchart LR
  C[Client sends request] -->|request bytes/s| A[API boundary]
  A -->|work units/s| S[Service and dependencies]
  S -->|response bytes/s| C
  C -. elapsed time for one request .-> S
```

**Caption:** Count completed work at a named service boundary, bytes at a named link, and elapsed time from a defined start to completion. **Legend:** The dotted arrow is a latency interval, not a network path.

### Numbers and worked example

Assumptions: (1) the measured boundary serves 200 responses/s; (2) each response body averages 16,000 bytes; (3) headers, TLS framing, retransmissions, and request bytes are excluded; (4) 1 Mbps = 1,000,000 bits/s. Payload rate is 200 responses/s × 16,000 bytes/response × 8 bits/byte = 25,600,000 bits/s = 25.6 Mbps. It is not a link-capacity recommendation.

<!-- calc: ch02.response_bandwidth -->
**Verified result:** payload_bandwidth_mbps=25.6 Mbps.

[Latency](../../GLOSSARY.md#latency), [throughput](../../GLOSSARY.md#throughput), and [bandwidth](../../GLOSSARY.md#bandwidth) have separate definitions because they answer different questions. “API p99” is incomplete unless request population, time window, and measured boundary are named.

### Tradeoffs

| Measure | Question answered | Misleading boundary choice |
|---|---|---|
| Latency | How long did an operation take? | Handler time excludes queue wait or required dependencies |
| Throughput | How much work completed per unit time? | Accepted work is counted as completed work |
| Bandwidth | How many bytes/bits crossed a link per unit time? | Payload estimate is treated as full wire traffic |
| User-visible objective | Did an operation complete fast enough? | Different populations or start/end events are combined |

### Failure walkthrough

The team reports 200 API requests/s in a load test and declares performance adequate. A user view remains slow because the test excludes queue wait and two required reads. Payload bandwidth also omits headers and a burst. Define user-visible start/end events, record stage timings, count completions, and measure directional bytes under representative traffic. Name both boundaries if they answer different questions.

### Lab or verified calculation

Run the [queueing lab](../../labs/ch02-queueing/README.md) and compare its payload-only result with a packet capture or service telemetry. The record in [ch02-performance.json](../../calc/ch02-performance.json) reproduces the decimal bit conversion but does not add omitted wire bytes.

### Common misconceptions

> **Warning:** Maximum measured throughput is not a user-facing latency objective.

> **Warning:** Equal requests/s can produce very different bytes/s.

> **Tip:** Put operation, start/end event, units, and observation window beside every performance number.

### What breaks at 10x and 100x

With fixed response size and request mix, tenfold or hundredfold completed responses imply the same multiplier in payload bandwidth. Response size, compression, cache behavior, and workload mix may change. Throughput also cannot be extrapolated linearly past a saturated resource.

### Interview questions

<details><summary>1. Can high throughput coexist with poor latency?</summary>
Yes. A service can complete many requests per second while individual requests wait in a long queue. Compare latency distributions and completed throughput under the same workload, then inspect queue age and saturation.
</details>

<details><summary>2. How do throughput and bandwidth differ?</summary>
Throughput counts completed work units per time, such as requests/s. Bandwidth counts bytes or bits crossing a link per time. Multiply request throughput by average bytes per request to estimate payload bandwidth.
</details>

<details><summary>3. Why state the latency boundary?</summary>
A handler, an API response, and a loaded user view include different work. Omitting queue wait or a dependency makes the metric narrower than the user experience.
</details>

## Mid-chapter exercise: Translate throughput into payload bandwidth

**Task:** An endpoint completes 75 responses/s at 24,000 bytes/response. Estimate payload Mbps. **Requirements:** show units and one omitted source of wire bytes. **A good answer:** distinguishes throughput from bandwidth and shows conversion. **Hint:** multiply responses/s × bytes/response × 8 bits/byte, then divide by 1,000,000 bits/Mbps. **Difficulty:** Easy. Model answer: [exercise 01](../../exercises/ch02/01-throughput-bandwidth.md).

## Concept: Percentiles and tail latency

A percentile states a threshold within a specified latency population: p99 is the value at or below which 99% of observations in that population fall. It does not mean every request finishes within the threshold or predict the next request. State endpoint or cohort, time window, and treatment of errors/timeouts. Histograms or mergeable distribution summaries are more useful than averaging already-averaged percentiles.

```mermaid
flowchart LR
  R[Request observations] --> H[Latency distribution]
  H --> P50[p50 midpoint]
  H --> P95[p95 slower tail]
  H --> P99[p99 farther tail]
  H --> S[Compare with stated objective]
```

**Caption:** Select quantiles from a distribution and compare using the same population and window. **Legend:** Labels do not claim a particular distribution shape.

### Numbers and worked example

Assumptions: (1) a page waits for all 100 required independent downstream calls; (2) calls have identical latency distributions; (3) each call is at or below its p99 threshold t with probability 0.99; (4) the page exceeds t if any branch exceeds t. Probability all calls are at or below t is 0.99^100. Thus probability at least one exceeds t is 1 − 0.99^100 = 63.3968%. This is not the aggregate request’s p99 value.

<!-- calc: ch02.fanout_p99_100 -->
**Verified result:** chance_at_least_one_slow_branch_pct=63.3968%.

Independence is a teaching simplification. Shared networks, hosts, and regions can correlate calls, changing the distribution. Instrument parent requests and dependencies rather than copying a component percentile onto the parent. See [percentile latency](../../GLOSSARY.md#percentile-latency).

### Tradeoffs

| View | Benefit | Cost or caveat |
|---|---|---|
| p50 | Describes midpoint | Hides slow requests |
| p95/p99 | Exposes tail behavior | Needs enough observations and a named population/window |
| Per-dependency histogram | Helps locate a slow stage | A stage percentile does not compose directly into parent percentile |
| Global percentile | Compact service signal | Can hide a slow endpoint, region, or cohort |

### Failure walkthrough

A short-window endpoint p99 has too few requests to be stable while a global aggregate hides one slow region. The team compares it with a daily service objective and rolls out a risky change. Match the SLO’s eligible population and window, keep endpoint/region diagnosis, and show sample volume. Do not infer a tail threshold from sparse or mismatched populations.

### Lab or verified calculation

The lab evaluates the independent-call complement and tests that the probability increases with fan-out. It omits correlation and the full latency distribution. The [record](../../calc/ch02-performance.json) is probability arithmetic, not an end-to-end latency prediction.

### Common misconceptions

> **Warning:** p99 is not the worst case or a guarantee for all requests.

> **Warning:** Percentiles cannot generally be added or averaged to obtain a parent percentile.

> **Tip:** Compare percentiles only when boundary, eligible population, and time window match.

### What breaks at 10x and 100x

More traffic may stabilize broad-cohort estimates while concealing a smaller slow cohort. More fan-out exposes each parent to more tails even if component distributions do not change. Re-check cohort, correlations, and required versus optional branches.

### Interview questions

<details><summary>1. What does p99 mean?</summary>
For a stated population and window, 99% of measured values are at or below the p99 threshold, subject to estimator and ties. Name the measurement boundary and sample.
</details>

<details><summary>2. Why might p99 look healthy while users report slow pages?</summary>
The metric may exclude a required stage, aggregate fast and slow cohorts, or use another window. Measure the user-visible operation and retain stage-level diagnostic signals.
</details>

<details><summary>3. Why show sample volume with percentiles?</summary>
A tail estimate from few observations is unstable. Volume helps reviewers distinguish an observed tail from a low-confidence summary.
</details>

## Mid-chapter exercise: Interpret a fan-out tail

**Task:** Twenty independent required branches each meet their p99.9 threshold with probability 0.999. Estimate the chance at least one exceeds it. **Requirements:** state assumptions and why the result is not aggregate p99. **A good answer:** uses the complement. **Hint:** subtract the all-branches-meet probability from one. **Difficulty:** Medium. Model answer: [exercise 02](../../exercises/ch02/02-fanout-tail.md).

## Concept: Fan-out and hedged requests

One logical request may start multiple downstream branches. If it needs every branch, its completion waits for the slowest required branch; if it needs one successful replica, it waits for the first acceptable result. “Starts three calls” does not specify “waits for three calls.” Map the dependency contract first. See [fan-out](../../GLOSSARY.md#fan-out).

```mermaid
sequenceDiagram
  participant U as User
  participant A as Aggregator
  participant B1 as Required branch A
  participant B2 as Required branch B
  U->>A: request
  par Required work
    A->>B1: call
  and
    A->>B2: call
  end
  B1-->>A: result
  B2-->>A: last required result
  A-->>U: combined response
```

**Caption:** Both required branches must return before the combined response. **Legend:** Parallel arrows show concurrent calls; displayed completion order is illustrative.

### Numbers and worked example

A hedge is a delayed duplicate of outstanding work, often sent to another replica. It may reduce waiting when one attempt is unusually slow and another has independent capacity, but consumes capacity and may not cancel the original. It differs from a sequential retry after failure. Restrict it to idempotent operations or protect writes with a deduplication contract.

Assumptions: (1) 600 parent requests/s; (2) 1% trigger exactly one hedge; (3) each hedge adds one downstream attempt; (4) there is no further retry. Extra load = 600 requests/s × 0.01 × 1 attempt/hedge = 6 attempts/s. This is added load, not promised latency improvement.

<!-- calc: ch02.hedge_extra_attempts -->
**Verified result:** extra_hedged_attempts_per_second=6 attempts/s.

Dean and Barroso discuss fan-out and hedged requests in “The Tail at Scale” [S38](../../SOURCES.md#s38). These are options, not guaranteed improvements; measure parent tails and extra work, and verify the alternate path has independent capacity.

### Tradeoffs

| Design | Benefit | Cost or limit |
|---|---|---|
| Reduce required fan-out | Removes dependencies from critical path | May weaken freshness or omit required information |
| Parallelize independent calls | Avoids serial waits | Slowest required branch still controls completion |
| Hedge after a threshold | Races a slow attempt against another | Adds load; cancellation may not stop remote work |
| Return partial data | Useful pieces can arrive first | Needs explicit partial-response and client contracts |

### Failure walkthrough

During storage slowdown, many requests cross the hedge threshold together. Duplicates target the same busy pool, increase resource use, and slow original calls, triggering more hedges. Limit hedges with an attempt budget, target independent capacity, measure canceled-but-running work, and disable them if extra load worsens health.

### Lab or verified calculation

The lab computes added attempt rate for a stated parent rate and hedge fraction. It assumes exactly one hedge, with no retry chain, correlated replicas, or cancellation model.

### Common misconceptions

> **Warning:** A timeout does not prove remote work stopped; a duplicate may overlap with it.

> **Warning:** Hedging spends capacity when an attempt is already slow.

> **Tip:** Make required/optional branches explicit and measure attempts as well as parent latency.

### What breaks at 10x and 100x

At 10× or 100× parent rate, a fixed hedge fraction proportionally raises extra attempts only if trigger behavior stays fixed. During correlated overload, the fraction and replica independence may change. Re-check duplicate work and downstream capacity under the larger failure domain.

### Interview questions

<details><summary>1. When does fan-out affect parent latency?</summary>
When the parent waits for branches. If all are required, the slowest required branch controls completion; first-success or optional branch contracts differ.
</details>

<details><summary>2. What is a hedged request?</summary>
A delayed duplicate sent while the original is outstanding. The first acceptable result may serve the parent, while the duplicate consumes capacity and may continue remotely.
</details>

<details><summary>3. When should hedging be disabled?</summary>
When extra attempts worsen overload, replica paths share the bottleneck, or cancellation is ineffective. Track added attempts, saturation, and parent tails.
</details>

## Concept: Little’s Law and work in flight

For a stable system, [Little’s Law](../../GLOSSARY.md#littles-law) relates average work in the boundary to average arrival rate and time in that boundary: L = λW. L is mean items in the system, λ is mean rate, and W is mean time. Choose one boundary, such as queue admission through completion. It does not reveal a distribution, capacity, or safe queue size.

```mermaid
flowchart LR
  I[Arrivals: lambda work/s] --> Q[Queue]
  Q --> S[Service]
  S --> O[Completions]
  L[Mean work L] -. L = lambda W .-> W[Mean time W]
```

**Caption:** The boundary includes queued and processing work, whose averages relate to rate and time. **Legend:** The dotted link is an equation, not a runtime message.

### Numbers and worked example

Assumptions: (1) stable workers accept 120 requests/s on average; (2) acceptance-through-completion averages 0.25 s; (3) rate and time use the same boundary and interval. L = 120 requests/s × 0.25 s = 30 requests on average. That is not a worker count or queue limit.

<!-- calc: ch02.littles_law_inflight -->
**Verified result:** mean_requests_in_system=30 requests.

Little’s result is [S09](../../SOURCES.md#s09). Units check: requests/s × s/request = requests. If arrivals persistently exceed capacity, stability fails.

### Tradeoffs

| Use | Benefit | Limit |
|---|---|---|
| Estimate mean in-flight work | Helps reason about requests/connections | No maximum or tail value |
| Compare averages | Relates changes in rate/time to population | Averages hide bursts and skew |
| Inspect queue growth | Connects backlog, throughput, and time | Boundary and stable interval must match |

### Failure walkthrough

An operator divides queue depth by handler-only time, although the queue depth includes waiting and the timer starts after dequeue. The result omits the delay under investigation. Measure admission-through-completion time for the same workload cohort. During overload, report backlog and oldest age directly instead of claiming steady-state estimates.

### Lab or verified calculation

The lab calculates average in-flight work from rate and time and tests the product. It does not model a worker pool or concurrency limit. Compare its result with measured in-flight requests under a stable interval.

### Common misconceptions

> **Warning:** Little’s Law does not size a worker pool; capacity and service-time variation matter.

> **Warning:** Peak arrival rate × p99 response time is not a mean in-flight estimate.

> **Tip:** Draw the boundaries of L, λ, and W together.

### What breaks at 10x and 100x

If stable and mean time stays constant, mean in-flight population scales with arrival rate. In reality contention and queue wait can increase time, so re-measure both rate and end-to-end duration.

### Interview questions

<details><summary>1. What does Little’s Law calculate?</summary>
For a stable system, it relates mean items, arrival rate, and time: L = λW. It does not specify a queueing distribution or maximum concurrency.
</details>

<details><summary>2. What must be true about the units?</summary>
For requests/s, time is seconds/request, so the product is requests. Rate and time use the same boundary and compatible interval.
</details>

<details><summary>3. Why can it mislead during an outage?</summary>
Overload can make backlog grow rather than settle. Partial handler time may omit queue wait. Show backlog and oldest age until behavior stabilizes.
</details>

## Mid-chapter exercise: Estimate work in flight

**Task:** A stable image service accepts 4,000 jobs/s; mean admission-through-completion time is 80 ms. Estimate average jobs in the system. **Requirements:** convert ms to seconds and say why it is not a worker-pool recommendation. **A good answer:** uses one boundary. **Hint:** L = λW. **Difficulty:** Easy. Model answer: [exercise 03](../../exercises/ch02/03-inflight.md).

## Concept: Queueing and saturation

Queueing begins when work cannot immediately receive service. [Queue utilization](../../GLOSSARY.md#queue-utilization) is arrival rate divided by service rate under the chosen model. Near capacity, little spare service remains to absorb variability, so waiting can rise sharply. If sustained arrival meets or exceeds capacity, backlog cannot remain bounded without admission control, rejection, or more capacity. A queue moves waiting through time; it does not create throughput.

```mermaid
flowchart LR
  A[Offered arrivals: lambda] --> Q{Admission and bounded queue}
  Q -->|accepted| S[Service capacity: mu]
  Q -->|full or shed| R[Reject defer or degrade]
  S --> C[Completed work]
  S -. overload signals .-> O[Queue age and resource use]
```

**Caption:** A bounded queue absorbs variation while admission behavior makes overload visible. **Legend:** λ is offered arrival rate; μ is modeled service capacity.

### Numbers and worked example

For a narrow M/M/1 model, assume Poisson arrivals, independent exponential service times, one work-conserving server, FCFS service, and λ < μ. Mean time in system is W = 1/(μ − λ). Real systems may have multiple servers, non-exponential service, batching, priorities, and correlated traffic.

Assumptions: (1) one server averages μ = 100 requests/s; (2) λ = 80 requests/s in case A and 95 requests/s in case B; (3) the model is stable. Case A: W = 1/(100 − 80) s = 0.05 s = 50 ms. Case B: W = 1/(100 − 95) s = 0.2 s = 200 ms. In this model, moving utilization from 80% to 95% multiplies mean time by four; this is not a real API prediction.

<!-- calc: ch02.mm1_80_mean_time -->
**Verified result:** mm1_mean_system_time_80_per_second=0.05 s.

<!-- calc: ch02.mm1_95_mean_time -->
**Verified result:** mm1_mean_system_time_95_per_second=0.2 s.

### Tradeoffs

| Control | Useful effect | Cost or limit |
|---|---|---|
| Add capacity | Raises potential completion rate | Bottleneck may move downstream |
| Bound queue | Caps waiting/memory | Requires reject, defer, or degrade policy |
| Shed low-priority work | Protects critical capacity | Some work loses service |
| Backpressure | Slows producers | Requires protocol support and moves delay upstream |
| Monitor queue age | Exposes user-relevant delay | Timestamp and alert window must be defined |

### Failure walkthrough

Arrivals exceed service rate, an unbounded queue grows, and clients time out then retry while originals remain queued. Memory and age rise until broad failure. Bound admission, align deadlines with queue age, apply backpressure or deliberate rejection, and cap retries. Watch oldest age, arrival/completion rates, saturation, and rejected work.

### Lab or verified calculation

The [lab](../../labs/ch02-queueing/README.md) compares two M/M/1 means and simulates a fixed burst against a finite queue. The formula has explicit stochastic assumptions; the discrete-tick simulation does not predict a production tail. Use controlled load tests and telemetry.

### Common misconceptions

> **Warning:** High utilization is not proof of efficiency; near capacity small bursts can create large waits.

> **Warning:** A queue cannot make an overloaded consumer faster.

> **Tip:** Pair queue depth with oldest age and arrival/completion rates.

### What breaks at 10x and 100x

With unchanged capacity, a 10× or 100× arrival increase quickly leaves the stable range. More servers help only if dependencies scale too. Revisit queue bounds, arrival shape, admission behavior, and bottlenecks at each scale.

### Interview questions

<details><summary>1. Why does latency rise near saturation?</summary>
Little spare capacity remains for variability. Work waits behind other work, raising in-flight load and resource use. Models illustrate behavior; real workloads need measurement.
</details>

<details><summary>2. What if arrival rate stays above service capacity?</summary>
Backlog grows unless work is rejected, shed, deferred, or controlled. A queue can absorb a finite burst, not a persistent rate deficit.
</details>

<details><summary>3. Why is queue age useful?</summary>
Depth has no direct time meaning without service and scheduling information. Oldest age measures at least one wait and can be compared with deadlines.
</details>

## Chapter design project

Design the Workspace Overview API. It returns account summary, recent alerts, and usage. Deliver a reviewable design and test plan, not a benchmark claim.

### Problem and goals

Keep the response useful under peak workload, preserve the user-visible target, and degrade intentionally when a nonessential dependency is slow. Identify measurements needed before claiming capacity.

### Functional requirements

1. Return workspace summary and freshness timestamp.
2. Include alert and usage sections when dependencies meet the deadline.
3. Mark stale or omitted sections; never label missing data current.
4. Enforce authentication and workspace isolation.

### Non-functional targets and assumptions

1. User-visible target is p95 ≤ 250 ms and p99 ≤ 500 ms for a named rolling window.
2. Scenario traffic is 90,000 requests/hour uniformly averaged within that hour; use a 4× peak-to-average scenario.
3. Average response body is assumed 12,000 bytes; payload bandwidth excludes wire overhead.
4. There are three downstream calls. Candidate mean admission-through-completion time is 0.20 s, not a p95 target.
5. Alerts are optional; summary is required. Specify behavior on timeout.

### Deliverables

- Scope and latency population/boundary assumptions.
- Response schema distinguishing complete, stale, and partial sections.
- Derivations for average/peak QPS, downstream attempts, payload bandwidth, and mean in-flight work.
- Mermaid request-flow diagram marking critical and optional branches.
- Deep dives on percentile measurement, fan-out, queue bounds, and slow alerts.
- Failure table covering slow dependencies, queue growth, retries, and metric gaps.
- Two ADRs and a workload-test plan.

### Milestones

1. Define API start/end and eligible request population. Which responses count?
2. Derive average and scenario peak rates. What evidence replaces the multiplier?
3. Mark required and optional calls and define slow-dependency behavior.
4. Specify deadline and stage telemetry. Why can component p99s not simply be added?
5. Bound queue/retries and name reject/degrade/backpressure behavior.
6. Write ADRs for aggregation and partial response. What evidence could change them?
7. Design a realistic load test and state what it cannot prove.

### Rubric

| Criterion | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Requirements | No measurable boundary | Target lacks population/window | User target and partial behavior explicit | Objective, exclusions, evidence align |
| Estimation | Bare rate | Units/assumptions missing | Rate, attempts, bytes, concurrency derived | Sensitivity and measurement replacement stated |
| Data model | No status semantics | Partial/stale ambiguous | Current/stale/omitted distinguished | Client behavior is testable |
| Scalability | One capacity number | Peak unexplained | Bottleneck and headroom test named | Dependencies and tenant fairness addressed |
| Consistency | Freshness ignored | Timestamp without semantics | Freshness contract defined | Cross-section limits clear |
| Failures | Generic retries | Detection only | Timeouts, bounds, partial response specified | Mitigations avoid amplification |
| Operations | No telemetry | Latency only | Parent/stage distributions and queue age | Alerts align with objectives |
| Security | No isolation | Auth only | Workspace authorization checked | Telemetry avoids tenant leakage |
| Cost | No bandwidth estimate | One estimate | Payload/dependency load caveated | Cost-sensitive options compared |
| Communication | Unstructured | Diagram or decisions missing | Assumptions and ADRs clear | Review is concise and testable |

### Self-review

- Does measured latency include queue wait and required dependencies?
- Can a client distinguish current, omitted, and stale optional data?
- What prevents retries from multiplying load?
- Which graph detects a moved bottleneck?
- What evidence changes the traffic, response-size, or dependency assumptions?

### Stretch goals

- Compare inline alerts with a separate endpoint.
- Propose a hedge with an attempt budget and disable condition.
- Add tenant fairness without unbounded metric cardinality.

### Model answer

See [Workspace Overview performance design](../../designs/ch02-performance-review-api.md).

## Recap

- Latency, throughput, and bandwidth are different measures at named boundaries.
- Payload bandwidth follows from completed rate and bytes per response, with wire omissions stated.
- Percentiles belong to a population/window and are not worst-case guarantees.
- Required fan-out waits for the slowest required branch; hedging adds work.
- Little’s Law relates averages in stable systems; it does not size a worker pool.
- Near saturation, queue wait can rise quickly; queues need bounded overload behavior.
- Models expose assumptions; measurements and representative tests replace them.

## Self-check quiz

1. Give units for throughput and bandwidth and explain their difference.
2. What is missing from a p99 with no window or endpoint population?
3. What does a 63.3968% chance of one slow branch describe, and not calculate?
4. At 120 requests/s and mean boundary time 0.25 s, what is average work in system?
5. A retrying queue grows. Name a signal and two controls.

<details><summary>Answers</summary>
1. Throughput is work/time such as requests/s; bandwidth is bytes or bits/time.
2. Eligible population, start/end boundary, window, and error/timeout treatment.
3. Chance at least one of 100 required independent calls exceeds its individual p99 threshold; it is not aggregate p99 latency.
4. L = λW = 120 × 0.25 = 30 requests, if the same stable boundary applies.
5. Oldest age; bound admission and shed/defer work or apply backpressure, while capping retries.
</details>

## Further reading

- Martin Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), Chapter 1, “Describing Load” and “Describing Performance,” [S06](../../SOURCES.md#s06).
- John D. C. Little, “A Proof for the Queuing Formula: L = λW,” *Operations Research* 9(3), 1961, pp. 383–387, [S09](../../SOURCES.md#s09).
- Jeffrey Dean and Luiz André Barroso, “The Tail at Scale,” *Communications of the ACM* 56(2), 2013, pp. 74–80, [S38](../../SOURCES.md#s38).
