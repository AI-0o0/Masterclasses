# Chapter 11: Reliability and Observability in the Field

## Title and Overview

**If a request times out, is it safe to try again?**

A timeout means the caller stopped waiting. The other system may already have saved the change. Sending the same request again could create a second payment.

- **Try this:** Check whether the operation reads or changes data. For a change, look up the original result before deciding what to repeat.
- **What success looks like:** You can limit retries, explain a delay and tell an operator when to step in.

The examples use a fictional customer. Use only the synthetic course data for practice.

## Learning Objectives

After this chapter you can:

- Choose bounded timeout and retry behavior for classified failures.
- Explain idempotency, checkpoints, dead-letter handling, and circuit breakers.
- Define logs, metrics, and traces that support diagnosis without leaking sensitive data.
- Write a runbook with stop conditions, escalation, and recovery verification.
- Communicate an incident and separate service health from business completion.

## Concept 1: Bound failure and protect the downstream system

### Mental model

Set two clocks. One limits how long a single attempt can take. The other limits the whole job, including waits between attempts. Retry only when repeating the operation is safe. Space attempts out and add a small random delay so callers do not all retry together.

**Diagram 11.1 — Classify, bound, and either resume or stop.**

```mermaid
flowchart LR
    C[Call with timeout] --> E{Error class}
    E -->|Transient and safe| B[Bounded retry/backoff]
    E -->|Permanent or ambiguous| S[Stop and report]
    B -->|budget remains| C
    B -->|exhausted| O[Open circuit or escalate]
    O --> R[Probe after recovery condition]
```

#### Monday at the customer — fictional composite

Ledgerly's mock API returns a 503. A loop with no bound can consume the window and amplify a service issue. Retry only the documented transient read within the lab budget; stop on 401 or malformed contract. Evidence of quota behavior or an idempotency guarantee may change policy.

### Tradeoffs

| Technique | Choose it when | Cost if wrong |
|---|---|---|
| Timeout | Every remote call | Too short creates false failures; too long ties up resources |
| Bounded retry | Classified transient and repeat-safe operation | Excess retries amplify load |
| Circuit breaker | Sustained dependency failures threaten callers | Aggressive thresholds can block a recovered dependency |
| Hold for review | A row is repeatedly rejected and must stay visible | The waiting list can grow unless an owner checks its age |

### Failure walkthrough

- **What you notice:** queue depth grows while requests continue to fail.
- **What to check:** retry attempts increase with no successful probes.
- **Possible cause:** no global budget or breaker.
- **How to recover:** pause new attempts, preserve checkpoint and failed items, notify service owner, and resume only after a bounded probe.
- **How to prevent a repeat:** expose attempt counts, oldest item, and breaker state. If the dependency recovers, require a controlled probe rather than a burst.

> **Common misconceptions**
>
> - Backoff cannot make an unsafe operation safe.
> - A circuit breaker does not fix the dependency.
> - A dead-letter queue is a work queue with ownership and retention obligations.

**Runnable lab:** `labs/ch11-reliability/` tests supplied random-delay values, capped retry waits, server-directed rate-limit waits within a deadline, and a simple closed/open/half-open state example. The breaker is a small single-process teaching example: it does not coordinate concurrent callers or enforce one probe at a time while half-open. A real service needs those rules defined and tested for its implementation.

<details><summary>Interview questions and model answers — resilience</summary>

1. **What do you retry?** Only classified failures where repetition is safe, within attempt and deadline bounds.
2. **What should a circuit breaker expose?** State, reason, open time, probe/transition evidence, and safe operator action.
3. **How do you handle poison records?** Quarantine with source reference, reason, age/owner, bounded replay process, and no silent deletion.

</details>

### Exercise 1: Classify a failure table

Choose retry, stop, or quarantine for timeout, 401, 503, malformed row, and conflicting duplicate. Requirements: state whether repetition is safe and identify the operator evidence for each decision. A good answer separates transport failures from business-data decisions. **Medium.** Hint: classify before selecting a retry. [Model answer](../../solutions/ch11/exercise-classify.md).

## Concept 2: Make operational state observable

### Mental model

**Think about this:** A metric counts failed imports. A log describes an event. A trace follows one request. Which would you look at first?

Logs record individual events. Metrics count or measure what happens over time. A trace follows one request across the steps it takes. Choose details that help the operator answer what failed, where and when. Leave out passwords and unnecessary customer data. Use a request ID to connect related records without exposing a person’s identity.

**Diagram 11.2 — Signals answer different operational questions.**

```text
Logs: event and safe context | Metrics: rate/latency/failure trend | Traces: path and dependency timing
                                      -> operator decision and recovery
```

#### Monday at the customer — fictional composite

An export is incomplete but the process is green. A tempting dashboard shows only process uptime. Add batch state, last successful checkpoint, retry exhaustion, quarantined count, and age of oldest item, with labels that avoid sensitive identifiers. A customer's agreed support question may justify a different signal set.

### Tradeoffs

| Signal | Choose it when | Cost if wrong |
|---|---|---|
| Structured log | Individual event needs explanation | High-cardinality or sensitive fields create exposure/noise |
| Metric | Trend or threshold needs monitoring | Aggregation hides the specific failed record |
| Trace | Cross-service latency/path matters | Payload capture may violate privacy and sampling can omit rare paths |

### Failure walkthrough

- **What you notice:** support cannot correlate a user report with a failed run.
- **What to check:** logs have no run ID or event time.
- **Possible cause:** observability was added after the incident.
- **How to recover:** use approved timestamps and sanitized IDs to reconstruct the path, mark missing evidence, and add an explicit run identifier.
- **How to prevent a repeat:** define an event schema and redaction tests before rollout. If a correlation field identifies a person, replace it with an approved opaque reference.

> **Common misconceptions**
>
> - More telemetry can increase cost and privacy risk without improving decisions.
> - A metric is not a substitute for record-level exception evidence.
> - Health does not prove a batch reached its terminal checkpoint.

**Checkable artifact:** the model support bundle in `solutions/ch11/support-bundle.json` excludes secret-like fields.

<details><summary>Interview questions and model answers — observability</summary>

1. **What are useful integration metrics?** Request outcomes/latency, retry exhaustion, checkpoint age, queue/quarantine counts, and completeness state, with bounded labels.
2. **How do you make logs safe?** Allowlist fields, redact credentials and payloads, test with canary values, and control retention/access.
3. **Why keep both metrics and logs?** Metrics reveal trends; logs explain selected events. Each has different volume and privacy properties.

</details>

### Exercise 2: Design a support bundle

Specify an allowlist that can diagnose an exhausted retry budget without storing a token or row payload. Requirements: include run identity, status class, bounded attempt count, checkpoint, and owner/retention. A good answer allows support to decide the next safe step without exposing a credential or raw record. **Medium.** Hint: list fields by operator question. [Model answer](../../solutions/ch11/exercise-bundle.md).

## Concept 3: Operate with runbooks, escalation, and recovery

### Mental model

**Think about this:** A runbook tells the next operator what to check, when to stop and whom to call. Could they follow yours alone?

A runbook is a set of steps for the operator. State what access and information they need, when to stop, what to try, how to check the result and whom to call. Separate a temporary connection problem from a bad record. Never make the program retry forever in the background.

**Diagram 11.3 — The operator has a safe branch for each visible state.**

```mermaid
flowchart TD
    A[Alert with evidence] --> T{Transport or record?}
    T -->|Transport| R[Bounded retry/probe]
    T -->|Record| Q[Quarantine and assign owner]
    R -->|Recovered| V[Verify checkpoint]
    R -->|Exhausted| E[Escalate to dependency owner]
    Q --> E2[Resolve under approved rule]
```

#### Monday at the customer — fictional composite

At 3 a.m. a batch is partially processed and the primary operator cannot access the system.

- **Tempting wrong move:** rerun the whole batch.
- **Better move:** The runbook says stop, preserve the checkpoint, contact the backup, compare source/output counts, and rerun only if idempotency evidence permits. A confirmed atomic batch contract can change the recovery path.

### Tradeoffs

| Operational path | Choose it when | Cost if wrong |
|---|---|---|
| Retry from checkpoint | Operation is idempotent and checkpoint is trustworthy | Duplicate or skipped records if checkpoint semantics are wrong |
| Replay entire batch | Source and sink guarantee deduplication and replay is approved | High load or duplicate effects |
| Quarantine and defer | Record needs human/business decision | Growing backlog without aging and owner alerts |

### Failure walkthrough

- **What you notice:** runbook says “retry” for every red alert.
- **What to check:** authentication errors and malformed records receive the same action.
- **Possible cause:** states were not classified.
- **How to recover:** stop the unsafe branch, update the runbook, and exercise each condition with synthetic fixtures.
- **How to prevent a repeat:** review with operators and source owners. If a recovery step can write or alter customer records, require a separate approved procedure.

> **Common misconceptions**
>
> - An alert is useful only when a role can act on it.
> - “Retry” is not a recovery plan without bounds and state verification.
> - The FDE should not become the permanent 24/7 operator by default.

**Checkable artifact:** `solutions/ch11/runbook.md` names operator, backup, failure branches, stop points, and verification.

<details><summary>Interview questions and model answers — runbooks</summary>

1. **What makes a runbook safe?** Prerequisites, clear states, bounded steps, stop conditions, verification, escalation, owner/backup, and revision date.
2. **What do you verify after replay?** Source/checkpoint range, output counts, duplicate effects, quarantines, and downstream state against agreed control evidence.
3. **Who owns after-hours recovery?** The customer-designated operator/rotation under the agreed support boundary, with a documented escalation path.

</details>

### Exercise 3: Write the 3 a.m. branch

Write a branch for a partially processed batch when access is lost and duplicate effects are possible. Requirements: give immediate stop action, backup escalation, evidence to preserve, and a condition for resuming. A good answer avoids borrowing credentials and makes replay contingent on proven repeat safety. **Hard.** Hint: protect integrity before restoring throughput. [Model answer](../../solutions/ch11/exercise-oncall.md).

## Mid-chapter Exercises

### Exercise 4: Review the reliability budget

Assess a policy with three immediate retries and no overall deadline. State what additional evidence is needed before using it. Requirements: address retry safety, service rate-limit guidance, jitter/backoff, per-attempt timeout, total deadline, and exhaustion behavior. A good answer names the owner/source for those values rather than inventing production settings. **Medium.** Hint: retries consume a shared downstream budget. [Model answer](../../solutions/ch11/exercise-budget.md).

## Chapter Project: Integration runbook and support evidence

### Overview and learning goals

Create an operator packet for the fictional payment reader with bounded retries, safe diagnostics, and a recovery decision tree.

### Customer context

Use the local Ledgerly mock and synthetic data only. No external dependency or production support commitment is included.

### Functional requirements

1. Separate auth, transient transport, contract, and record-quality states.
2. Define attempt/deadline assumptions and an exhausted state.
3. Define checkpoint and quarantine verification.
4. Provide a redacted support bundle and named owner/backup roles.

### Non-functional requirements

Offline and deterministic; no secrets; bounded execution; audit and operator handover; no unsupported SLO/benchmark claims. The sample retry parameters are test inputs only, not recommendations for a production service.

### Deliverables and exact file tree

```text
solutions/ch11/
  runbook.md            # operator procedure and escalation boundaries
  support-bundle.json   # diagnostic allowlist and excluded fields
  expected-output.txt   # exact demo output
  exercise-*.md         # separate model answers for each exercise
labs/ch11-reliability/
  README.md             # setup, safety, commands, and acceptance
  reliability.py        # deterministic retry/deadline/circuit primitives and demo
  check.py              # checks the human-authored runbook/support packet
  expected-output.txt   # expected demo stdout
  tests/                # packet, retry, deadline, and breaker tests
```

`reliability.py` accepts supplied random-delay and time values, never sleeps, and does not call a service. Its breaker example has no concurrency control. `check.py` checks the written packet; tests check only the included code behavior.

### Acceptance criteria

```bash
python labs/ch11-reliability/check.py solutions/ch11
python -m unittest discover -s labs/ch11-reliability/tests -v
python labs/ch11-reliability/reliability.py
```

The demo must print exactly the lines in `labs/ch11-reliability/expected-output.txt`.

### Scoring rubric

| Area | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Reliability | Unbounded retry | Some limits | Classified, bounded branches | Deadlines and recovery assumptions explicit |
| Observability | No actionable evidence | Logs only | Safe signals match operator actions | Redaction and retention tested |
| Recovery | Retry everything | Stops but no owner | Checkpoint/quarantine and escalation | Backup can verify recovery independently |

### Self-review checklist

- Empty/late/duplicate input behavior?
- 3 a.m. owner and backup?
- What if access is revoked mid-run?
- What prevents a replay from duplicating effects?
- What evidence closes an incident without overstating root cause?

### Stretch goals

1. Add a metrics taxonomy with bounded label cardinality.
2. Add deterministic breaker state tests for open, half-open, and closed behavior.

### Reference solution

See `solutions/ch11/` and the deterministic tests.

## Recap

- Classify failures and bound attempts and deadlines.
- Retry only repeat-safe operations.
- Expose checkpoints, retry exhaustion, and quarantine age.
- Redact by default and retain only useful evidence.
- Give operators safe stop, recovery, and escalation choices.

## Self-check Quiz

1. Why use a deadline in addition to an attempt limit?
2. What does a circuit breaker protect?
3. Which signal proves batch completeness?
4. When should a failed row be quarantined?
5. What must be verified after replay?

<details><summary>Show quiz answers</summary>

1. Attempts may have variable latency; a deadline bounds total resource and user wait.
2. Callers/dependencies from repeated calls during sustained failure; it does not fix the dependency.
3. Validated traversal to the expected terminal checkpoint and agreed count/control evidence.
4. When it cannot be safely processed under known rules and needs visible owner review.
5. Checkpoint range, outputs, duplicate effects, exception/quarantine counts, and downstream state.

</details>

## Further reading

- [OpenTelemetry observability primer](../../SOURCES.md#engineering-and-integration).
- [IETF HTTP Semantics and additional status codes](../../SOURCES.md#engineering-and-integration).
- [Runbook template](../../templates/runbook.md).
- [Local mock API contract](../../world/README.md#frozen-world-interface-v1).
