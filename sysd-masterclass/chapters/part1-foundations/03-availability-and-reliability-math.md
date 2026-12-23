# 03. Availability and Reliability Math

## Overview

Availability is meaningful only after the service boundary, success criterion, eligible population, and measurement window are explicit. “Three nines” is incomplete until the team says what counts as unavailable and how restoration is measured. This unit distinguishes reliability from availability, converts an SLO to an error budget, composes serial and parallel dependencies, and relates MTBF and MTTR to steady-state availability. It also shows why common-cause failures invalidate naïve redundancy arithmetic.

All figures are explicit scenarios, not production promises. Recompute them with the [calculation records](../../calc/ch03-availability.json), run the [availability lab](../../labs/ch03-availability/README.md), and compare the model answer in [designs/ch03-checkout-availability.md](../../designs/ch03-checkout-availability.md).

## Learning Objectives

- Define availability and reliability at a measurable boundary.
- Convert an availability target into an error budget over a stated window.
- Compose serial dependencies and parallel redundant paths with explicit independence assumptions.
- Explain MTBF, MTTR, repair coverage, and common-cause failures.
- Diagnose why redundancy may not improve user-visible availability.
- Design telemetry and recovery tests that can replace assumptions with evidence.

## Concept: Availability, reliability, and nines

[Availability](../../GLOSSARY.md#availability) asks whether a service meets its success criterion over a time window or request population. [Reliability](../../GLOSSARY.md#reliability) asks whether it performs without failure for an interval under stated conditions. A repairable service can fail and still have high availability if restoration is fast. Define the boundary and success predicate before doing arithmetic.

```mermaid
flowchart LR
  U[Eligible user operation] --> B[Measured service boundary]
  B -->|criterion met| S[Successful observation]
  B -->|timeout error or bad result| F[Unsuccessful observation]
  S --> M[Availability over named window]
  F --> M
  M --> E[Allowed unsuccessful observations]
```

**Caption:** Availability is computed from observations at a defined boundary and compared with an SLO-derived budget. **Legend:** The success criterion and eligible population must be documented.

### Numbers and worked example

Assumptions: (1) Checkout has a monthly availability target of 99.9%; (2) the example month is 30 days; (3) the month therefore contains 30 × 24 × 60 = 43,200 minutes; (4) every minute is equally weighted for this time-budget illustration. Allowed unavailable time is (1 − 0.999) × 43,200 minutes = 43.2 minutes. This is not a claim that one continuous outage is acceptable; a request-based SLO has a different denominator.

<!-- calc: ch03.monthly_error_budget_minutes -->
**Verified result:** monthly_error_budget_minutes=43.2 minutes.

The target leaves 0.1% of eligible observations outside the success criterion. State whether deploys, dependency failures, and partial responses count. An [error budget](../../GLOSSARY.md#error-budget) is a planning signal, not permission to treat failures as harmless.

### Tradeoffs

| Definition | Benefit | Risk if implicit |
|---|---|---|
| Time-based availability | Simple for continuously served systems | Can hide an important request cohort |
| Request-based availability | Matches user operations | Requires a precise eligible population and success predicate |
| One monthly target | Easy to communicate | Can hide concentrated outages and recovery shape |
| Endpoint-specific targets | Exposes critical paths | More objectives need consistent ownership and telemetry |

### Failure walkthrough

The team reports 99.99% host uptime while Checkout returns authorization errors for one region. The host metric counts a process as up even when the user operation fails. Review the SLI definition, compare eligible requests with successful requests, and split results by region and endpoint. A green infrastructure signal cannot override a failed user-level criterion.

### Lab or verified calculation

The lab converts a target to a time budget and simulates a deterministic set of minute outcomes. It uses a simplified time-weighted model and does not decide request eligibility or model correlated incidents. Replace its assumptions with the production SLI definition and incident record.

### Common misconceptions

> **Warning:** A process responding to a health check is not necessarily available for the user operation.

> **Warning:** A monthly budget does not say how many incidents users can tolerate.

> **Tip:** Write the numerator, denominator, boundary, and window beside every availability figure.

### What breaks at 10x and 100x

At higher request volume, a request-based SLO can expose a small regional or tenant failure that time-based uptime hides. At greater service complexity, aggregation can hide cohorts. Keep the success predicate stable and inspect whether retries, sampling, or synthetic checks distort the denominator.

### Interview questions

<details><summary>1. What does 99.9% availability mean in a 30-day month?</summary>
For a time-weighted interpretation, it allows 0.1% of 43,200 minutes, or 43.2 minutes, outside the criterion. A request-based target uses its eligible-request denominator instead.
</details>

<details><summary>2. Why is a health check not automatically an availability SLI?</summary>
It may test only process liveness. A user operation can fail through authorization, a dependency, bad data, or routing while the process remains alive.
</details>

<details><summary>3. What should an error budget change?</summary>
It should inform release risk, reliability work, and response according to an agreed policy. It is derived from a target, not a guarantee or permission to spend failures arbitrarily.
</details>

## Mid-chapter exercise: Convert a request target to a budget

**Task:** A request-based SLO is 99.95% over seven days with 8,000,000 eligible requests. Estimate allowed unsuccessful requests. **Requirements:** show the complement, denominator, and why this differs from a time budget. **What a good answer includes:** `8,000,000 requests × (1 − 0.9995) = 4,000 unsuccessful requests`, with the seven-day request window stated. **Hint:** eligible requests × (1 − SLO). **Difficulty:** Easy. Model answer: [exercise 01](../../exercises/ch03/01-error-budget.md).

## Concept: Serial dependency composition

If an operation requires every dependency in a serial critical path, its success probability is the product of dependency success probabilities under explicit independence or conditional-probability assumptions. Each additional required dependency can lower parent availability. Real failures can be correlated, so the product is a baseline, not an incident forecast.

```mermaid
flowchart LR
  C[Checkout request] --> A[API: required]
  A --> P[Pricing: required]
  P --> I[Inventory: required]
  I --> Pay[Payment authorization: required]
  Pay --> R[Response]
```

**Caption:** Every required stage must succeed for the modeled Checkout operation to succeed. **Legend:** Required means a failure at that stage fails this operation; the calls need not occur serially in time.

### Numbers and worked example

Assumptions: (1) API success is 99.99%; (2) Pricing is 99.98%; (3) Inventory is 99.95%; (4) Payment authorization is 99.90%; (5) the four are modeled as independent. Parent availability is 0.9999 × 0.9998 × 0.9995 × 0.9990 × 100 = 99.8201%. All four must succeed, so the product is below each individual value.

<!-- calc: ch03.serial_checkout_availability -->
**Verified result:** serial_checkout_availability_pct=99.8201%.

The model leaves about 0.1799% outside the parent criterion. Decide which errors are retriable and whether a documented partial response counts as success.

### Tradeoffs

| Choice | Benefit | Availability cost or uncertainty |
|---|---|---|
| Keep a dependency required | Preserves a correctness invariant | Its failures enter the parent critical path |
| Make data optional or stale-tolerant | Preserves useful response during failure | Users may see stale or incomplete data |
| Add a local fallback | Reduces remote dependency | Freshness, correctness, and repair become local responsibilities |
| Retry transient errors | May recover a short blip | Consumes deadline and can amplify overload |

### Failure walkthrough

Checkout retries each timed-out call twice. A regional database slowdown makes calls slow; retries consume the deadline and add load, so parent failure exceeds the independent product. Bound the deadline, classify errors, and measure attempts. Consider fallback only if it preserves payment and inventory invariants.

### Lab or verified calculation

The lab multiplies a fixed serial list. It does not model real outage independence. Use dependency success SLIs and fault injection to measure parent behavior.

### Common misconceptions

> **Warning:** Multiplication assumes a model; shared regions, identity, DNS, and deploys correlate failure.

> **Warning:** Retries trade deadline and load for a chance of recovery; they are not free availability.

> **Tip:** Separate required correctness dependencies from optional enrichment first.

### What breaks at 10x and 100x

More required dependencies and traffic expose more tail failures and retry load. Shared failure domains make the independent product less informative. Repartition the critical path and model common dependencies explicitly.

### Interview questions

<details><summary>1. When may dependency availabilities be multiplied?</summary>
When all stages are required and independence or conditional-probability assumptions are explicit. Shared failure domains need separate modeling.
</details>

<details><summary>2. Why can retry make a parent less available?</summary>
It consumes deadline and dependency capacity. Under overload, additional attempts increase queues and missed deadlines.
</details>

<details><summary>3. How can a dependency become optional?</summary>
Only by changing product and correctness semantics, such as returning clearly stale data. The response must expose degradation rather than pretend completeness.
</details>

## Mid-chapter exercise: Find a serial bottleneck

**Task:** Required services have 99.99%, 99.90%, and 99.95% availability. Compute the independent serial baseline and identify the largest individual unavailability contribution. **Requirements:** show the product, each complement, and the independence assumption. **What a good answer includes:** `0.9999 × 0.9990 × 0.9995 × 100 = 99.8401%`, with the 99.90% service identified as the largest individual unavailability contribution. **Hint:** convert every percentage to a fraction before multiplying. **Difficulty:** Medium. Model answer: [exercise 02](../../exercises/ch03/02-serial-composition.md).

## Concept: Parallel redundancy and repair coverage

Parallel redundancy can succeed when at least one of two alternatives remains available. Under independent path success probabilities, system success is 1 − (1 − A1)(1 − A2). The gain requires one path to be sufficient, routing to find a healthy path, and failover to be covered. Copies in one rack, region, identity provider, or deployment pipeline can share a common-cause failure.

```mermaid
flowchart TD
  C[Request] --> R{Router and health decision}
  R --> P1[Path A: zone 1]
  R --> P2[Path B: zone 2]
  P1 --> O[One usable path is sufficient]
  P2 --> O
  R -. shared dependency .-> D[DNS identity or control plane]
```

**Caption:** Redundant paths help only if routing and shared dependencies remain usable. **Legend:** The dotted edge is a possible common-cause dependency that can defeat both paths.

### Numbers and worked example

Assumptions: (1) two zones independently serve the operation at 99.9% each; (2) router and control plane are excluded initially; (3) one zone is sufficient. Ideal path availability is 1 − (1 − 0.999)^2 = 99.9999%. If a router with 99.95% availability is then required in series, modeled user-path availability is 0.999999 × 0.9995 × 100 = 99.9499%.

<!-- calc: ch03.parallel_two_zone_availability -->
**Verified result:** two_zone_parallel_availability_pct=99.9999%.

<!-- calc: ch03.parallel_with_router_availability -->
**Verified result:** redundant_path_with_router_pct=99.9499%.

The router can dominate the apparent gain. Independence also fails during shared network events or common deploys.

### Tradeoffs

| Choice | Benefit | Cost or failure mode |
|---|---|---|
| Two zones | Limits a single-zone failure | Cross-zone network and shared control plane remain risks |
| Active/passive | Simpler writes and conflict policy | Standby may be untested or cold |
| Active/active | Uses capacity and can speed failover | Routing, consistency, and deploy coordination grow harder |
| Health routing | Avoids known-bad path | False/stale health can misroute; control-plane outage may block routing |

### Failure walkthrough

An active/passive design claims four nines from two zones, but standby certificates and schema differ. When active fails, the router cannot authenticate to standby. Rehearse promotion, keep versions compatible, and include routing, identity, replication, and operator actions in the boundary.

### Lab or verified calculation

The lab computes ideal parallel availability, adds a router in series, and injects a deterministic common-cause event. It is not a regional-failure probability estimate.

### Common misconceptions

> **Warning:** Two copies are not independent if they share a failure domain.

> **Warning:** An unpromoted standby is an untested hypothesis, not demonstrated availability.

> **Tip:** Draw router, identity, DNS, replication, and operator paths around the replicas.

### What breaks at 10x and 100x

Shared control planes, routing tables, certificate distribution, and repair queues can become bottlenecks. More replicas add cost and coordination, not guaranteed user availability. Test shared dependencies and failover at target fleet size.

### Interview questions

<details><summary>1. What is the two-path formula?</summary>
The system succeeds unless both fail: 1 − (1 − A1)(1 − A2). It assumes one path is sufficient and modeled path failures are independent.
</details>

<details><summary>2. Why can a router erase the redundancy gain?</summary>
Users need it to select a path. Failure or stale health can make both otherwise healthy paths unreachable.
</details>

<details><summary>3. What proves failover works?</summary>
Rehearsals with measured detection/promotion time, compatible versions and data, and evidence clients can route and authenticate after promotion.
</details>

## Mid-chapter exercise: Include a shared dependency

**Task:** Two zones each have 99.9% availability, while a required shared identity service is 99.95%. Compute the independent baseline with identity in series, then name a correlated failure the formula misses. **Requirements:** show the parallel-zone complement, multiply by identity availability, and state what shared dependency or event can affect both zones. **What a good answer includes:** `99.9999% × 99.95% = 99.9499%` under independence, plus a credible common-cause example such as shared identity, DNS, network, or deployment control. **Hint:** compute the probability that both zones fail before applying the required identity service. **Difficulty:** Medium. Model answer: [exercise 03](../../exercises/ch03/03-common-cause.md).

## Concept: MTBF, MTTR, and correlated failures

[MTBF](../../GLOSSARY.md#mtbf-mean-time-between-failures) and [MTTR](../../GLOSSARY.md#mttr-mean-time-to-repair) describe operating and restoration intervals under a stated method. A common steady-state approximation is availability = MTBF / (MTBF + MTTR), assuming a simple repair cycle without overlapping or correlated faults. It supports sensitivity analysis, but it is not a request SLI. Correlated failures and incomplete repair coverage need explicit states.

```mermaid
stateDiagram-v2
  [*] --> Healthy
  Healthy --> Failed: fault
  Failed --> Detecting: alert or probe
  Detecting --> Repairing: diagnosis and action
  Repairing --> Healthy: restored and verified
  Failed --> Failed: shared dependency remains down
```

**Caption:** MTTR includes the chosen detection, diagnosis, repair, and verification boundary; a shared fault can outlast local repair. **Legend:** The self-loop represents a wider fault local action cannot remove.

### Numbers and worked example

For a discrete reliability example, assume (1) each one-hour interval independently has a 0.1% failure probability; (2) the mission is 100 successive one-hour intervals; (3) no repair occurs during the mission. The chance of no failure is 0.999¹⁰⁰ = 90.4792%. This is an interval model, not a continuous failure-rate law.

<!-- calc: ch03.mission_reliability -->
**Verified result:** modeled_100_hour_reliability_pct=90.4792%.

For repair-cycle availability, assume (1) modeled MTBF is 720 hours; (2) modeled MTTR is 6 hours; (3) failures and repair form a simple cycle without overlap. Availability is 720 / (720 + 6) × 100 = 99.1736%. If MTTR falls to 1 hour with MTBF unchanged, availability is 720 / (720 + 1) × 100 = 99.8613%.

<!-- calc: ch03.mtbf_mttr_availability -->
**Verified result:** modeled_component_availability_pct=99.1736%.

<!-- calc: ch03.faster_repair_availability -->
**Verified result:** modeled_one_hour_mttr_availability_pct=99.8613%.

The approximation excludes correlated incidents, planned maintenance, partial capacity, and user success criteria. Compare it with incident duration and request outcomes.

If a common event disables both redundant paths with probability 0.05% per interval, while each path has an independent local failure probability of 0.1% when the common event is absent, availability is (1 − 0.0005) × (1 − 0.001²) = 99.9499%. The common event dominates the local double-failure probability. These are scenario assumptions, not measured incident rates.

<!-- calc: ch03.common_cause_redundancy -->
**Verified result:** parallel_with_common_cause_pct=99.9499%.

### Tradeoffs

| Investment | Benefit | Cost or limit |
|---|---|---|
| Reduce MTTR | Improves availability without more replicas | Needs detection, runbooks, access, and safe automation |
| Increase MTBF | Fewer faults to repair | May require testing, redundancy, or slower change |
| Add spare capacity | Absorbs some component loss | Does not remove common dependencies or repair work |
| Improve detection | Shortens time before repair | False positives can trigger harmful failovers |

### Failure walkthrough

The team cites high MTBF from lab tests but needs six hours to restore service because alerts lack ownership and backups are untested. Measure detect, acknowledge, mitigate, restore, and verify separately; rehearse the path and include operator access in the failure domain.

### Lab or verified calculation

The lab calculates the repair-cycle approximation and simulates deterministic failure/repair intervals. It omits overlapping and common-cause faults. Use incident timelines and controlled drills to measure restoration.

### Common misconceptions

> **Warning:** MTBF does not promise evenly spaced or independent failures.

> **Warning:** MTTR may include detection, access, recovery, and verification, not just code repair.

> **Tip:** Track failure frequency and restoration duration; improving one may not meet the SLO.

### What breaks at 10x and 100x

Larger fleets see more aggregate component faults and overlapping repair work. A single service MTBF is meaningless unless the failure unit and population are specified. Use fleet-level incidents, blast-radius analysis, and recovery drills.

### Interview questions

<details><summary>1. What is the MTBF/MTTR approximation?</summary>
For a simple repairable cycle, MTBF divided by MTBF plus MTTR. It assumes a defined process and omits correlated or overlapping faults.
</details>

<details><summary>2. Is doubling MTBF or halving MTTR better?</summary>
Compute both on the same baseline and compare cost. The result depends on starting values; neither metric alone proves user-facing availability.
</details>

<details><summary>3. Why separate detect, mitigate, restore, and verify?</summary>
They identify distinct controls: alerting, safe failover, data repair, and validation reduce different parts of an outage.
</details>

## Chapter design project

Design an availability plan for Checkout, which validates inventory, authorizes payment, and records an order. Deliver a measurable failure/recovery design, not a cloud uptime promise.

### Problem and goals

Preserve payment and inventory invariants during zone failure, dependency slowdown, and operator error. Define success and the evidence required to claim the target.

### Functional requirements

1. Verify the caller may purchase an item.
2. Reserve inventory before confirming an order.
3. Authorize payment without duplicate charges on retry.
4. Persist an order state that can be reconciled after partial failure.
5. Return clear success or explicit pending state; never claim success without required invariants.

### Non-functional targets and assumptions

1. The scenario has 1,000,000 distinct public API requests/day, averaged over a 86,400-second day; retries and background reconciliation are excluded. A 5× peak-to-average factor is an explicit capacity assumption, not a universal multiplier.
2. The request mix is 70% inventory browse/availability reads, 20% new checkout attempts, and 10% order-status reads. Each new checkout attempt causes one inventory reservation, one payment authorization, and one durable order-state write.
3. Request availability target is 99.95% of eligible checkout attempts over a rolling 28-day window. The eligible denominator is derived from the assumed request volume and 20% checkout share.
4. User-visible p99 target is 1,000 ms for completed or explicit pending responses.
5. One zone may fail; shared identity and routing remain explicit dependencies.
6. Exercise recovery targets: detect within 60 s, safe degraded mode within 5 min, reconcile pending orders within 30 min.

### Deliverables

- SLI/SLO/error-budget definition with numerator, denominator, boundary, and window.
- API contract and data model for order, reservation, payment attempt, and pending-state reconciliation.
- Average and peak ingress rates, per-operation rates, and a capacity/headroom plan.
- Dependency diagram showing required/optional stages and common causes.
- Baseline, redundant-path, and correlated-failure calculations.
- Failure table for zone loss, identity outage, payment timeout, inventory conflict, deploy error, and recovery.
- Runbook outline for detection, mitigation, restore, verification, and rollback.
- A variable-based cost sketch and rejected alternatives with decision triggers.
- Three ADRs and a fault-injection/recovery test plan.

### Milestones

1. Define success predicate and pending-state semantics.
2. Draw required/optional dependencies and shared failure domains.
3. Derive independent baseline and identify weak assumptions.
4. Define failover routing, data state, fencing/idempotency, and operator access.
5. Measure detection, mitigation, restore, and verification.
6. Design drills and state what evidence could change the design.

### Rubric

| Criterion | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Requirements | No user outcome or scope | Goals named without testable behavior | Functional and availability boundaries explicit | Exclusions, cohorts, and correctness predicates are reviewable |
| Estimation | No derivation | Rates or budget omit assumptions | Average, peak, denominator, and dependency model shown | Sensitivity and correlated-failure limits are quantified |
| Data model | No durable state | Entities listed without transitions | Idempotency and pending transitions defined | Constraints and reconciliation invariants are testable |
| Scalability | Capacity ignored | Peak named without headroom or bottleneck | Peak operations and zone-loss capacity considered | Fleet growth, retry load, and repair limits modeled |
| Consistency | Duplicate/partial outcomes ignored | Risks named without policy | Payment and inventory outcomes are explicit | Fencing, ordering, and reconciliation tests are specified |
| Failures | Generic retries | One failure has a mitigation | Impact, detection, and response cover major faults | Common causes and fault drills are included |
| Operations | No runbook | Detection or restore omitted | Detect, mitigate, restore, and verify have owners | Rollback and recovery evidence are exercised |
| Security | Auth and access omitted | Identity is named | Tenant scope and least privilege are defined | Recovery paths preserve authorization and auditability |
| Cost | No capacity/cost discussion | Components named without units | Cost variables and workload denominator are explicit | Cost per eligible checkout and standby tradeoff are compared |
| Communication | Hard to review | Diagram without decisions | Assumptions, alternatives, and ADRs are clear | Open questions have evidence and change triggers |

### Self-review

- What exact observation counts as successful checkout?
- Does pending state preserve payment and inventory invariants?
- Which shared dependency can defeat both zones?
- What proves standby usability before an incident?
- What evidence changes the SLO, failover, or repair target?

### Stretch goals

- Model asynchronous payment authorization callbacks.
- Add regional failover with explicit recovery-point and reconciliation policy.
- Compare active/passive and active/active inventory reservation.

### Model answer

See the complete [Checkout availability design](../../designs/ch03-checkout-availability.md).

## Recap

- Availability needs boundary, success predicate, population, and window.
- Reliability without repair and availability with repair differ.
- Error budget is the SLO complement over a named denominator.
- Required serial dependencies multiply only under explicit assumptions.
- Parallel redundancy requires one-path sufficiency and independent failure domains.
- Routers, identity, DNS, replication, and operators can defeat redundancy.
- MTTR includes the defined restoration process; faster repair can improve availability.
- Correlated and overlapping failures need explicit scenarios and drills.

## Self-check quiz

1. What is the time budget for 99.9% over 43,200 minutes?
2. Why does a 99.9% dependency not automatically preserve a 99.9% parent SLO?
3. Compute ideal success probability for two independent 99.9% parallel paths.
4. What assumptions are hidden in MTBF/(MTBF+MTTR)?
5. Name two signals that distinguish user outage from process health-check failure.

<details><summary>Answers</summary>
1. 43.2 minutes outside the criterion under the time-weighted scenario.
2. Required serial dependencies multiply; other stages and shared failures reduce the parent result.
3. 1 − 0.001² = 99.9999%, assuming independent failures and one path is enough.
4. Simple repair cycle, defined failure unit, no overlapping/correlated failures, and consistent boundary.
5. User-operation success rate and timeout/error rate by endpoint/region; process liveness alone is insufficient.
</details>

## Further reading

- Chris Jones, John Wilkes, and Niall Murphy with Cody Smith, “Service Level Objectives,” Chapter 4 of *Site Reliability Engineering: How Google Runs Production Systems* (2016), [S07](../../SOURCES.md#s07).
- Steven Thurgood and David Ferguson with Alex Hidalgo and Betsy Beyer, “Implementing SLOs,” Chapter 2 of *The Site Reliability Workbook: Practical Ways to Implement SRE* (2018), [S03](../../SOURCES.md#s03).
- Heather Adkins et al., *Building Secure and Reliable Systems*, [S36](../../SOURCES.md#s36).
