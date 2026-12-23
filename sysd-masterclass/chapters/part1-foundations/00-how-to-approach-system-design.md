# 00. How to Approach System Design

## Overview

System design is a way to make and communicate choices under constraints. The first useful move is not selecting Kafka, Redis, or a microservice. It is finding out what users need, what must remain true when components fail, and how much traffic and data the design must carry. Then we can select the smallest design that meets those constraints and explain where it stops working.

This chapter gives you a repeatable path from an ambiguous prompt to a reviewable design. We use a fictional merchant webhook service throughout: a payment platform must notify merchants when a payment changes state. All scale and target values in this chapter are teaching assumptions, not claims about a real company or product.

## Learning Objectives

- Turn an ambiguous request into explicit functional and non-functional requirements.
- Ask questions that reduce architectural uncertainty and control scope.
- Define an SLI, SLO, SLA, and error budget without confusing their purposes.
- Estimate a simple availability budget and check the result with the supplied script.
- Communicate a design in an ordered sequence and distinguish facts, assumptions, and decisions.
- Write a concise design document and an ADR that preserves why a choice was made.

## Concept: Requirements, clarifying questions, and scope control

The naive response to “design merchant webhooks” is to draw a queue, workers, and a database. That picture may be technically plausible and still solve the wrong problem. Does “notify” mean the merchant receives every event at least once, or does the merchant endpoint have to respond successfully before a payment is considered complete? Can events arrive late or duplicated? Is customer data allowed in the payload? How long should an endpoint be retried? Until these are answered, choosing components is premature.

Separate [functional requirements](../../GLOSSARY.md#functional-requirement) (what the system does) from [non-functional requirements](../../GLOSSARY.md#non-functional-requirement) (how well it does it under stated conditions). Then separate both from constraints and assumptions. “Send payment status events to configured merchant URLs” is functional. “99.9% of accepted events are durably queued within 500 ms at peak” is a measurable target. “Use our existing PostgreSQL cluster” is a constraint. “Peak is 2,000 new events/s” is an assumption until validated. A system design should label these categories so an assumption is not mistaken for a contractual promise.

Clarifying questions should remove uncertainty that changes the design. Ask about event volume and burstiness, delivery semantics, ordering scope, freshness, retry duration, payload size, tenant fairness, data residency, endpoint trust, retention, availability target, and who owns failures at the receiver. Avoid a long questionnaire about details that do not affect the current decision. State a provisional assumption when a stakeholder cannot answer, and show what design choice depends on it.

Scope control means naming what the design does not solve. For a first pass, we might include durable acceptance, per-merchant delivery, retries, signatures, and delivery history. We might exclude endpoint onboarding UI, arbitrary user-authored transformations, and global active-active writes. “Out of scope” is not dismissal: it prevents hidden requirements from silently entering the critical path and gives reviewers a place to challenge boundaries.

```mermaid
flowchart LR
  P[Prompt] --> Q[Clarify user behavior]
  Q --> F[Functional requirements]
  Q --> N[Quality targets]
  Q --> C[Constraints and assumptions]
  F --> S[In-scope boundary]
  N --> S
  C --> S
  S --> D[Design choices]
```

**Caption:** Requirements flow from the user-visible behavior to an explicit scope before component selection. **Legend:** Solid arrows show the order of reasoning, not runtime calls.

### Numbers and worked example

Assumptions for the fictional webhook service: (1) it accepts 2,000 events/s at peak; (2) the average serialized event is 2 KiB; (3) the accepted-event durability target is 99.9% over a 30-day window; (4) the first design only promises durable queue acceptance, while merchant delivery is a separate objective.

<!-- calc: ch00.peak_ingress_bytes_per_second -->
**Verified result:** peak_ingress_bytes_per_second=4096000 bytes/s (about 4.1 MB/s decimal, before protocol overhead).

<!-- calc: ch00.peak_monthly_event_upper_bound -->
**Verified result:** peak_monthly_event_upper_bound=5184000000 events/month if peak is sustained continuously; this is an upper bound, not a forecast.

<!-- calc: ch00.average_monthly_event_count -->
**Verified result:** average_monthly_event_count=259200000 events/month at the assumed 100 events/s average.

<!-- calc: ch00.peak_to_average_factor -->
**Verified result:** peak_to_average_factor=20×; sustaining peak instead of average changes monthly volume by this factor. This chapter’s script separately verifies the SLO budget below.

### Tradeoffs

| Choice | Pick it when | Cost of being wrong |
|---|---|---|
| Ask before assuming | The answer changes durability, ordering, tenancy, or regional architecture | A meeting can stall if every small detail becomes a blocker |
| State a numbered assumption | The answer is unavailable and a provisional design is useful | Wrong assumptions create rework or conceal an unmet contract |
| Narrow the first scope | A prompt contains several products or unrelated workflows | A boundary set too tightly can omit a real user journey |
| Include an edge case in the first pass | It changes the core invariant, such as duplicate payment events | Too many edge cases can obscure the central system |

### Failure walkthrough

Suppose the team assumes webhooks are best-effort and sends them synchronously from the payment request. A merchant endpoint slows from 50 ms to 8 seconds. Payment API threads now wait on an external party; concurrency rises, timeouts trigger client retries, and the same payment request may be submitted again. If payment state was committed but the response timed out, the caller cannot infer whether the payment happened. The unstated delivery requirement has coupled merchant availability to money movement. A clarified requirement—accept the payment event durably, then deliver asynchronously with a stable event ID—changes the boundary and makes receiver slowness a queue/backpressure problem rather than a payment-path dependency.

### Lab or verified calculation

Use the chapter’s calculation record, [`calc/ch00-slo-budget.py`](../../calc/ch00-slo-budget.py), and run `python3 calc/ch00-slo-budget.py`. Its output gives the 30-day request and time budgets used below. The calculation is deliberately simple: it validates arithmetic, not whether the chosen objective matches user value.

### Common misconceptions

> **Warning:** “The prompt says high scale, so we need microservices” is not a requirement. Ask for request rate, data size, latency, availability, and growth assumptions before deciding how to deploy code.

> **Warning:** A list of features is not a complete specification. Two systems can support the same API and differ radically in durability, ordering, isolation, and recovery.

> **Warning:** “Out of scope” does not mean “unimportant.” It means the current design does not provide that capability; record the boundary and its consequence.

### What breaks at 10x and 100x

At 10× load, peak is 20,000 events/s and average is 1,000 events/s under the same ratio.

<!-- calc: ch00.ten_x_average_events_per_second -->
**Verified result:** ten_x_average_events_per_second=1000 events/s.

<!-- calc: ch00.ten_x_peak_ingress_mbps -->
**Verified result:** ten_x_peak_ingress_MB_per_second=40.96 MB/s decimal.

<!-- calc: ch00.ten_x_average_monthly_events -->
**Verified result:** ten_x_average_monthly_events=2592000000 events/month.

Requirements that were vague at 2,000/s—burst length, queue retention, merchant fairness, and retry traffic—now control capacity. At 100×, synchronous delivery or a single unbounded retry queue can dominate the system even when the normal event path appears fast. Revisit the workload shape and failure semantics before scaling the component count.

### Interview questions

<details><summary>1. What do you clarify before drawing a webhook architecture?</summary>

First ask what event must be delivered, what success means, whether delivery is at-most-once or retrying/at-least-once, what ordering is required, and whether duplicates are acceptable when identified by a stable ID. Then ask peak and burst traffic, payload size, retention, latency and availability objectives, tenant fairness, security/residency constraints, and retry horizon. State remaining unknowns as assumptions and show which decisions depend on them.
</details>

<details><summary>2. How do you keep an interview prompt from expanding without limit?</summary>

Write an in-scope list around the primary user journey and a short out-of-scope list. Include only adjacent requirements that affect the critical invariant or an explicit target. Invite correction, then proceed with numbered assumptions. The boundary is a reviewable decision, not a claim that excluded features are irrelevant.
</details>

<details><summary>3. Why separate functional requirements, targets, constraints, and assumptions?</summary>

They have different owners and evidence. Product behavior describes what is built; targets measure quality; constraints restrict options; assumptions fill missing facts temporarily. Mixing them can turn an unverified belief into a promise or cause a design to optimize a non-requirement.
</details>

## Mid-chapter exercise: Turn a vague prompt into requirements

**Description:** A product manager says, “We need reliable notifications for every order.” Rewrite this as a scoped specification for order-status webhooks. **Requirements:** include at least four functional requirements, four non-functional targets or explicitly labeled provisional assumptions, three clarifying questions, and two out-of-scope items. **A good answer contains:** observable success conditions, a definition of duplicate/order behavior, and one assumption whose change would alter the architecture. **Hint:** distinguish “accepted by our system” from “delivered to the merchant.” **Difficulty:** Easy. Model answer: [exercise 00-01](../../exercises/ch00/01-requirements.md).

## Concept: SLIs, SLOs, SLAs, and error budgets

An [SLI](../../GLOSSARY.md#service-level-indicator-sli) is the measurement, an [SLO](../../GLOSSARY.md#service-level-objective-slo) is the target for that measurement over a window, and an [SLA](../../GLOSSARY.md#service-level-agreement-sla) is an external agreement with consequences if terms are missed. Teams sometimes use the words differently, so define them in the document. A good availability SLI might be “valid event-accept requests durably committed within 500 ms divided by all valid event-accept requests,” measured at the client-facing boundary. “Pod uptime” is usually a poor substitute: a running process can still fail requests. A delivery-latency SLI might measure time from durable acceptance to the first successful merchant response, with explicit handling for endpoints that remain unavailable.

The SLO is not a claim that every request meets the target. It is a target over a defined population and window. The [error budget](../../GLOSSARY.md#error-budget) is the amount of measured badness consistent with the objective. It creates a concrete conversation between feature delivery and reliability work: if the budget is being consumed unusually fast, the team can slow risky releases or spend time reducing the dominant failure mode. It is not a bucket that must be exhausted. An SLA may attach credits or other remedies and should not be casually equated with an internal SLO.

```mermaid
flowchart TD
  R[User-visible behavior] --> I[SLI: defined measurement]
  I --> O[SLO: target over window]
  O --> B[Error budget: allowed misses]
  O --> A[SLA: external promise and remedy, if applicable]
  B --> X[Operational response]
```

**Caption:** A measurable user behavior supports an indicator and an objective; an SLA can formalize an external promise. **Legend:** The diagram is conceptual. An SLA is not required for an SLO to be useful.

### Numbers and worked example

Assumptions: (1) objective is 99.9% successful durable acceptance; (2) measurement window is 30 days; (3) there are exactly 100 million valid requests in the window; (4) every request has equal weight in the request-based SLI. Allowed bad requests are `100,000,000 × (1 − 0.999) = 100,000`. The time equivalent is `30 days × 24 h/day × 3,600 s/h × 0.001 = 2,592 s = 43.2 minutes`, but this conversion only matches a time-based availability SLI. It is wrong to treat the 43.2 minutes as interchangeable with 100,000 failed requests when traffic varies.

<!-- calc: ch00.request_error_budget -->
**Verified result:** allowed_bad_requests=100000 bad requests.

<!-- calc: ch00.slo_time_budget_seconds -->
**Verified result:** time_budget_seconds=2592 seconds.

<!-- calc: ch00.slo_time_budget_minutes -->
**Verified result:** time_budget_minutes=43.2 minutes.

The result is recomputed by `python3 calc/ch00-slo-budget.py`. A useful operational alert asks how quickly the budget is being consumed, not only whether the month-end total has crossed the target. Chapter 23 develops burn-rate alerts.

### Tradeoffs

| Measurement choice | Pick it when | Cost of being wrong |
|---|---|---|
| Request-based availability | Users issue requests and a failed request is the natural unit | A high-volume noisy tenant can dominate the aggregate |
| Time-based availability | The service is meaningfully usable or unusable in intervals | Partial degradation may be hidden as “up” |
| Percentile latency SLI | Slow requests matter even while requests succeed | Sampling or aggregation errors can produce misleading tails |
| Internal SLO stricter than external SLA | The team needs operating margin before contractual harm | Excess margin can be expensive if it drives low-value complexity |

### Failure walkthrough

Assume the dashboard measures only worker process uptime. A worker pool remains “up” all month, but a queue permission change causes accepted events to remain undelivered for hours. The apparent SLI stays at 100%, while the merchant-visible service has failed. The correction is to measure behavior at the appropriate boundary: durable acceptance for the API SLO, and event delivery delay/success for the delivery SLO. One broad “availability” number would hide that the two promises have different failure causes and recovery paths.

### Lab or verified calculation

Run the calculation in [`calc/ch00-slo-budget.py`](../../calc/ch00-slo-budget.py). It prints request error budget and equivalent time budget. Change the objective or request count in the record and recompute; explain why the two budgets do not describe the same population if traffic is bursty.

### Common misconceptions

> **Warning:** 99.9% is not “three minutes of downtime” without a measurement window and a time-based definition. Over 30 days it is 43.2 minutes; a request-based objective instead budgets bad requests.

> **Warning:** A service can meet an internal availability SLO while violating a latency SLO. Define separate indicators when the user impact differs.

> **Tip:** An SLO should create a decision. If missing it changes no alert, prioritization, rollout, or reliability work, ask why the objective exists.

### What breaks at 10x and 100x

If request volume becomes 10× or 100×, a fixed percentage budget permits 10× or 100× more bad requests. That may be acceptable for a broad service SLO and unacceptable for a small set of high-value payment events. Consider per-tenant and per-operation views alongside a global objective, while avoiding an unbounded matrix of tiny SLOs that nobody can operate.

### Interview questions

<details><summary>1. Explain the difference between an SLI, SLO, SLA, and error budget.</summary>

The SLI is a defined measurement of user-visible service; the SLO is its target over a window; an SLA is an external agreement and may specify remedies; the error budget is the allowed measured miss implied by the SLO. They are connected but not synonyms.
</details>

<details><summary>2. A 99.9% SLO has a 30-day window. How many minutes are allowed in a time-based definition?</summary>

There are 30 × 24 × 60 = 43,200 minutes. One tenth of one percent is 0.001, so 43,200 × 0.001 = 43.2 minutes. State that this assumes a time-based SLI.
</details>

<details><summary>3. Why can a request-based error budget differ from an equivalent downtime budget?</summary>

Request budgets weight each request equally; time budgets weight every second equally. A 10-minute outage during a quiet hour and one during a peak hour consume the same time budget but very different request budgets.
</details>

<details><summary>4. When might you measure delivery latency separately from API availability?</summary>

When the service first durably accepts work and completes it asynchronously. API acceptance and eventual delivery have distinct boundaries, user impacts, dependencies, and recovery actions, so a single indicator would conceal which promise failed.
</details>

## Mid-chapter exercise: Compute and interpret a budget

**Description:** An order-event API has a 99.95% request success objective over 28 days and receives 40 million valid requests. Compute its request budget and equivalent time budget, then explain why one does not replace the other. **Requirements:** show units, formula, and one operational action after rapid budget consumption. **A good answer contains:** `20,000` allowed bad requests and `20.16 minutes` under the time-based interpretation. **Hint:** multiply the request count by `1 − 0.9995`; multiply seconds in the window by the same fraction. **Difficulty:** Easy. Model answer: [exercise 00-02](../../exercises/ch00/02-error-budget.md).

## Concept: The design flow and how to communicate tradeoffs

Use a stable sequence so the conversation is inspectable: (1) clarify requirements and scope; (2) estimate load and data; (3) sketch APIs and key access patterns; (4) choose a data model and consistency boundaries; (5) draw the high-level architecture; (6) deep-dive into the hardest constraints; (7) walk through failures; and (8) describe an evolution path. This order is not a ceremony. Each step constrains the next. For an illustrative physical bound, assume two sites are separated by a 6,000 km fiber route and signal propagation in fiber is about 200,000 km/s. The one-way propagation time is `6,000 km ÷ 200,000 km/s = 0.03 s = 30 ms`; a request and response need at least two traversals.

<!-- calc: ch00.intercontinental_propagation_round_trip_ms -->
**Verified result:** illustrative_propagation_round_trip=60 ms before routing, queueing, switching, serialization, or processing time. This teaching assumption is not a measurement of any particular pair of regions. A 10 ms end-to-end objective cannot include a synchronous intercontinental round trip under these assumptions.

Communication should make uncertainty visible. Say “Assumption: 500 events/s average, 5× peak; I will revise capacity if either number changes” instead of presenting a guessed estimate as measured traffic. When choosing a component, state options and costs: “A relational database is the simplest source of truth for delivery configuration and event state because we need transactions and operational familiarity; the cost is that very high write volume may eventually require partitioning or a separate log.” This helps the reviewer disagree with one premise without losing the reasoning chain.

At an interview whiteboard, narrate the invariant before the box. “A payment event must not disappear after the API returns success” is more useful than “we’ll use a queue.” Then specify what “success” means, where it becomes durable, and how retries avoid making one logical event appear as multiple independent events.

```mermaid
flowchart LR
  C[Clarify] --> E[Estimate]
  E --> A[API and access patterns]
  A --> D[Data model and invariants]
  D --> H[High-level design]
  H --> X[Deep dives]
  X --> F[Failure analysis]
  F --> V[Evolve and communicate]
  V -. new evidence .-> C
```

**Caption:** The design sequence is iterative: new evidence can send the designer back to requirements. **Legend:** The dotted arrow means revisit an earlier step; it is not a runtime event.

### Numbers and worked example

Assumptions: (1) a design review is 45 minutes; (2) requirements and scale assumptions can be stated in 8 minutes; (3) the interviewer reserves 10 minutes for deep dives and 5 minutes for failure analysis; (4) the remainder is shared across API/data/overview and questions.

<!-- calc: ch00.review_minutes_for_middle -->
**Verified result:** review_minutes_for_middle=22 minutes remain for API, model, architecture, and transitions. This is a planning aid rather than a universal interview rubric. If the candidate spends 30 minutes on a perfect requirements list, later choices will be rushed.

The schedule can be verified arithmetically: 8 + 22 + 10 + 5 = 45 minutes. The priority is to preserve time for failure analysis and tradeoffs, not to hit exact minute marks.

### Tradeoffs

| Communication choice | Pick it when | Cost of being wrong |
|---|---|---|
| Draw a high-level diagram early | Requirements and major entities are already clear | Premature boxes anchor discussion around an unvalidated solution |
| Estimate before diagramming | Capacity may change topology or storage choice | False precision can consume time; use ranges and explicit assumptions |
| Deep-dive on 2–4 risks | A few constraints dominate correctness or capacity | Missing a less obvious but critical risk can invalidate the design |
| State a decision and trigger | Reviewers need to understand why an option was selected | An undocumented trigger lets an assumption become permanent |

### Failure walkthrough

A candidate designs the webhook service, spends most of the review detailing worker autoscaling, and never explains what happens if the database commits an event but the API response is lost. The interviewer asks whether the client can retry without creating duplicates. The design has no idempotency key or uniqueness constraint, so it cannot answer. The process failed because it selected mechanisms before stating the core request invariant. Recover by stating the invariant, tracing the commit/timeout boundary, and revising the data model before adding more components.

### Lab or verified calculation

No simulation is needed to verify a timeline. For practice, take any system-design prompt and allocate a 45-minute agenda; use a timer and leave at least one failure path to explain. Record which assumption changed the design. The arithmetic above is the worked calculation for this concept.

### Common misconceptions

> **Tip:** A diagram is a compression tool for reasoning. It is not evidence that the design is correct.

> **Warning:** “We’ll scale horizontally” is not a failure analysis. State what state each replica owns, where requests go during a failure, and what happens to in-flight work.

> **Rule of Thumb:** Keep a decision ledger while talking: requirement → constraint → option chosen → cost accepted → revisit trigger.

### What breaks at 10x and 100x

At 10×, an omitted burst or retry assumption may invalidate capacity. At 100×, a vague phrase such as “partition the database later” hides key decisions: shard key, cross-shard transactions, rebalancing, and global uniqueness. The design flow should expose these as a scaling path, not pretend the future is one line of configuration.

### Interview questions

<details><summary>1. What is the purpose of the design sequence?</summary>

It makes dependencies visible: requirements constrain estimates, estimates constrain data and topology, and failure analysis tests whether the proposed guarantees survive partial failure. The sequence is iterative, so new evidence can send the designer back to an earlier step.
</details>

<details><summary>2. How do you communicate an assumption without presenting it as fact?</summary>

Label it, include units and a reason, state what decision depends on it, and name the trigger for revisiting it. For example: “Assume 100 events/s average and 5× peak until traffic data is available; this sets initial queue and storage capacity.”
</details>

<details><summary>3. What should you do when the interviewer asks for a component before requirements are clear?</summary>

Acknowledge the option, then tie it to a constraint: “That could work; first I need to know whether success means durable acceptance or merchant receipt, because that changes whether the dependency is on the critical path.” Proceed with a stated assumption if the answer is unavailable.
</details>

<details><summary>4. Why state an invariant before drawing a queue or database?</summary>

The invariant defines what must remain true across crashes and retries. Components are mechanisms for preserving it. Saying “an acknowledged event cannot disappear” lets the reviewer test the commit boundary and duplicate behavior rather than accepting a box diagram at face value.
</details>

## Mid-chapter exercise: Repair a rushed design review

**Description:** A teammate proposes “API gateway, Redis, Kafka, Kubernetes, and microservices” for 100,000 daily order events, but gives no requirements or failure behavior. Write a short review response that redirects the discussion constructively. **Requirements:** ask three decision-changing questions, give one transparent estimate, name one invariant, and identify one risk to deep-dive. **A good answer contains:** a useful estimate (`100,000/day ≈ 1.16/s average`, then an explicitly chosen peak factor) and a clear next step. **Hint:** do not reject the tools; ask what constraint each would satisfy. **Difficulty:** Medium. Model answer: [exercise 00-03](../../exercises/ch00/03-review-communication.md).

## Concept: Design documents and Architecture Decision Records

A design document makes the problem, constraints, proposed behavior, failure modes, and unresolved questions available to reviewers before implementation. It should be long enough to support a decision and short enough to keep current. Use headings so reviewers can find requirements, estimates, APIs, data, architecture, deep dives, failure analysis, operations, cost, migration, and open questions. A diagram without these surrounding arguments leaves critical assumptions implicit.

An [Architecture Decision Record (ADR)](../../GLOSSARY.md#architecture-decision-record-adr) is a small record for one significant choice. It captures context, decision, status, consequences, alternatives, evidence, and a trigger for reconsideration. An ADR is not a design proposal by itself: it does not replace requirements, capacity planning, or failure analysis. Keep superseded records so future engineers can understand the transition. Use monotonically increasing identifiers and avoid rewriting history as if the old decision never existed.

For example, an ADR might decide that a webhook event is written to a relational outbox in the same transaction as payment state. The context says the API must not acknowledge a payment state change while losing its event. The alternative is a post-commit publish to a broker, which creates a dual-write gap. The accepted cost is polling or CDC operational work and additional database writes. Revisit if write amplification or event throughput violates measured SLOs.

```mermaid
flowchart TD
  R[Requirements and assumptions] --> DD[Design document]
  DD --> RV[Review and open questions]
  RV --> AD[Decision needed]
  AD --> ADR[ADR: context, choice, consequences]
  ADR --> IM[Implementation and measurement]
  IM -->|new evidence or changed constraint| ADR
```

**Caption:** The design document supports a review; an ADR preserves the reasoning for a consequential decision and can be revisited when evidence changes. **Legend:** The feedback arrow indicates a new ADR may supersede an earlier one; the original remains part of the history.

### Numbers and worked example

Assumptions: (1) a reviewer has 30 minutes to read before a 45-minute meeting; (2) a team has 12 consequential choices to preserve; (3) each ADR takes 10 minutes to draft and review initially.

<!-- calc: ch00.initial_adr_work_minutes -->
**Verified result:** initial_adr_work_minutes=120 minutes, or 2 team-hours. That is small compared with losing the rationale during a later migration, but ADRs become waste if every naming choice gets a record. The number 12 is an exercise assumption, not a recommended count for ordinary projects.

### Tradeoffs

| Documentation choice | Pick it when | Cost of being wrong |
|---|---|---|
| One large design document | The proposal needs a coherent end-to-end review | It can become stale and hard to navigate |
| Modular docs plus an index | The system has independently changing domains or teams | Context may fragment unless the index links decisions and interfaces |
| ADR per significant decision | A choice affects correctness, operations, dependencies, or future change | Too many ADRs create paperwork and make important choices hard to find |
| Record only a final choice | The decision is low-risk and reversible | A later engineer may repeat a rejected experiment or miss a hidden constraint |

### Failure walkthrough

One year after launch, a team replaces the event database with a broker-backed log. The original design document said “events are durable,” but did not state whether broker acknowledgment happened before or after payment commit. No ADR records the choice. During migration, a consumer republishes records and a duplicate payment notification is delivered. The team must reconstruct intent from code and dashboards. A design document with a failure boundary and an ADR with the accepted delivery semantics would make the migration review concrete.

### Lab or verified calculation

Use the design project below to write one ADR for a decision that has a measurable consequence. Check it against the [`STYLE.md` ADR structure](../../STYLE.md#design-documents-and-adrs): one decision, explicit alternatives, consequences including costs, and a reconsideration trigger. This is a document exercise, not a program simulation.

### Common misconceptions

> **Warning:** An ADR is not a vote record or a place to hide unresolved assumptions. Show the deciding constraint and what evidence could reverse the choice.

> **Tip:** The useful length of an ADR is the shortest version that preserves context and consequences for a future engineer.

> **Warning:** A signed-off design is not proof of a correct implementation. Instrument the chosen behavior and compare it with the target.

### What breaks at 10x and 100x

At 10×, a design may need new partitions, retention policies, and operational ownership; the old ADRs reveal which assumption has changed. At 100×, the migration may affect multiple regions and teams, and undocumented decisions can turn into incompatible interfaces. More scale increases the value of decision history, but not the value of recording trivial choices.

### Interview questions

<details><summary>1. What belongs in a design document that does not belong in an ADR?</summary>

The full problem, requirements, estimates, APIs, data model, architecture, failure analysis, operations, migration and open questions belong in the design document. An ADR captures one significant choice and its context, alternatives, consequences and revisit condition. The ADR points into the broader design; it is not a replacement for it.
</details>

<details><summary>2. What makes a decision architecturally significant enough for an ADR?</summary>

It materially affects structure, a non-functional property, dependencies, interfaces, operations, or the cost of future change. A useful test is whether a future engineer would need the context to safely revisit or preserve it.
</details>

<details><summary>3. Why keep a superseded ADR?</summary>

It explains why the system used the previous design and what changed. Deleting it discards context that may matter during rollback, migration, incident review, or a future return to the old option.
</details>

## Chapter design project

Design a merchant webhook delivery service for a fictional order platform. The deliverables and model answer are in [`designs/ch00-webhook-design-project.md`](../../designs/ch00-webhook-design-project.md). Complete the learner prompt first; then compare your document against the model and rubric.

## Recap

1. Clarify user-visible behavior before selecting components.
2. Keep functional requirements, quality targets, constraints, and assumptions distinct.
3. Make scope and exclusions explicit, especially around asynchronous completion.
4. Define the SLI at a boundary that reflects user impact.
5. An error budget depends on both objective and measurement unit.
6. Estimate before committing to architecture; label assumptions and units.
7. Explain choices as constraint, option, accepted cost, and reconsideration trigger.
8. A design document supports an end-to-end review; ADRs preserve individual decisions.
9. A design is incomplete until it explains failures, detection, and recovery.

## Self-check quiz

1. Classify “the service supports replaying failed deliveries for seven days” as a functional requirement, quality target, constraint, or assumption.
2. An API has 99.9% request success over 30 days and exactly 50 million valid requests. How many bad requests fit its budget?
3. What does a successful API response mean if the service later sends a webhook asynchronously?
4. A worker is alive but cannot read from its queue. Which is more useful for users: process uptime or an event-delivery SLI, and why?
5. A reviewer asks why the system uses one relational database rather than publishing before commit. What document artifact should preserve that decision and what belongs in it?

<details><summary>Show quiz answers</summary>

1. The seven-day replay behavior is functional. Whether it is a quality target depends on an additional measurable target such as replay completion time or success rate.
2.

<!-- calc: ch00.quiz_error_budget_requests -->
**Verified result:** quiz_error_budget_requests=50000 bad requests.
3. It should state a precise boundary, such as the event and delivery intent were durably recorded, not that the merchant received it.
4. The event-delivery SLI, because it measures the user-visible behavior. Process uptime can remain healthy while the queue path is broken.
5. An ADR. Record the context/invariant, selected decision, alternatives, consequences and costs, evidence/assumptions, status, and a trigger for reconsideration.
</details>

## Further reading

- [S02 — *Site Reliability Engineering*, 2nd ed. (Beyer, Jones, Leng, Huska, Petoff, and Murphy, eds., 2026)](../../SOURCES.md).
- [S05 — Michael Nygard, “Documenting Architecture Decisions” (2011)](../../SOURCES.md).
- [S01 — Martin Kleppmann and Chris Riccomini, *Designing Data-Intensive Applications*, 2nd ed. (2026)](../../SOURCES.md).
