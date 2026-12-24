# Chapter 8: Debugging Unfamiliar Systems

## Title and Overview

**How do you diagnose a missing payment without seeing the whole database?**

The customer can share a batch ID and a few approved log entries. That may be enough to recreate the problem with made-up records.

- **Try this:** Write down what you expected, what happened and where the two first differ. Change one thing at a time.
- **What success looks like:** Another person can repeat the failure and check whether your fix worked.

The examples use a fictional customer. Use only the synthetic course data for practice.

## Learning Objectives

After this chapter you can:

- Separate symptom, observation, hypothesis, and confirmed cause.
- Build a minimal reproduction that preserves the relevant failure without customer data.
- Request a useful diagnostic bundle with redaction and least privilege.
- Use logs, metrics, traces, and change history to narrow hypotheses.
- Communicate containment and recovery while root cause remains uncertain.

## Concept 1: Make the failure reproducible

### Mental model

Write a failure report that a teammate can try: “With this sample and this version, I expected four payments and saw two.” Include the time and environment. Remove one detail at a time until you have the smallest safe sample that still fails.

**Diagram: Narrow a field symptom to a safe, testable case.**

```mermaid
flowchart LR
    S[Symptom] --> F[Observed facts]
    F --> V[Variables and control]
    V --> M[Minimal safe reproduction]
    M --> H[Hypothesis test]
    H --> C[Cause or next evidence]
```

#### Monday at the customer — fictional composite

Ledgerly reports that one batch occasionally misses a payment.

- **Tempting wrong move:** request the entire export.
- **Better move:** Ask for a sanitized record shape, batch identifier, timestamps, client version, and the smallest input that reproduces the omission. A confirmed source correction or a reproducible pagination boundary changes the next test.

### Tradeoffs

| Approach | Choose when | Cost if wrong |
|---|---|---|
| Reproduce locally | Input and configuration can be sanitized | May omit an environment-only condition |
| Inspect customer evidence | Failure depends on deployment or timing | Sensitive data and access burden increase |
| Compare control case | One known-good path exists | A bad control can mislead every conclusion |

### Failure walkthrough

- **What you notice:** the team changes three variables and the failure disappears.
- **What to check:** no recorded baseline or control.
- **Possible cause:** debugging was treated as trial-and-error.
- **How to recover:** restore the last known case, record versions and inputs, and change one variable per run.
- **How to prevent a repeat:** preserve run IDs and a hypothesis log. If the failure cannot be safely reproduced, state that limitation and collect the next approved evidence.

> **Common misconceptions:** A minimal reproduction minimizes sensitive scope, not necessarily code effort. “Works locally” only narrows the environment difference.

**Checkable artifact:** `solutions/ch08/repro.md` is validated by `labs/ch08-debugging/check.py`.

<details><summary>Interview questions and model answers — reproducibility</summary>

1. **What belongs in a minimal reproduction?** Relevant input shape, version/config, environment assumptions, exact steps, expected/observed result, and control case.
2. **What if customer data is required?** Request the minimum approved fields, redact or synthesize where possible, and document the access/retention boundary.
3. **How do you avoid chasing a disappearing bug?** Preserve the failing case and change one variable at a time with a recorded hypothesis.

</details>

## Concept 2: Collect diagnostics safely and communicate uncertainty

### Mental model

**Think about this:** Can a batch ID and a count explain the failure without copying names into a ticket?

Before asking for logs or a sample, say what you need and why, which time period and fields to include, who may receive them and when they will be deleted. Remove passwords and personal details. Mark each conclusion as seen, likely or still unconfirmed. Stop harmful activity while you investigate.

**Diagram: Evidence collection has a security boundary.**

```text
Question -> minimum diagnostic request -> approved path -> sanitized evidence
             |                                      |
          redaction                             retention/deletion
```

#### Monday at the customer — fictional composite

An operator offers a full support bundle containing headers and environment variables. Accepting it would exceed the need. Request timestamps, request IDs, status classes, client version, and redacted error codes through the approved workspace. Evidence showing an auth refresh failure can change the containment action.

### Tradeoffs

| Evidence | Choose when | Cost if wrong |
|---|---|---|
| Structured logs | Request-level correlation is needed | Missing context if fields are inconsistent |
| Metrics | Rate, latency, and saturation trends matter | Aggregation can hide one-record failures |
| Traces | Cross-service path is unclear | Trace payloads and sampling may add privacy/cost risk |
| Change history | Failure follows deployment/config change | Correlation alone does not prove causation |

### Failure walkthrough

- **What you notice:** a support bundle resolves one question but creates a data exposure.
- **What to check:** request lacked field-level redaction and retention instructions.
- **Possible cause:** urgency displaced data minimization.
- **How to recover:** stop sharing, notify the data owner, delete according to the approved process, and request a narrower bundle.
- **How to prevent a repeat:** use a standard allowlist and review path. If the narrow bundle cannot answer the question, escalate the exact additional field and justification.

> **Common misconceptions:** More logs are not always better. Confidence labels are useful operational information, not weakness.

**Checkable artifact:** the reference repro includes an evidence request with redaction and retention fields.

<details><summary>Interview questions and model answers — diagnostics</summary>

1. **What makes a diagnostic request actionable?** Purpose, exact time/IDs/fields, owner, approved path, redaction, retention, and expected decision.
2. **How do you report an unconfirmed root cause?** Say what was observed, what is likely, what evidence would confirm it, and what safe containment is active.
3. **When do you escalate?** When integrity, security, availability, or decision lead time exceeds the normal investigation path.

</details>

### Exercise 1: Reduce a support request

Rewrite “send all logs from the last week” into a minimum diagnostic request for one failed batch. **Medium.** [Model answer](../../solutions/ch08/exercise-request.md).

## Concept 3: Recover, verify, and hand over

### Mental model

**Think about this:** The job restarted. Which records prove it caught up?

For recovery, write down what you stopped, who owns the fix, what they will do and how to check the result. Keep a way to restore the old state. A successful retry does not explain why the first attempt failed. Update the customer and the instructions another operator will use.

**Diagram: Recovery closes with evidence and ownership.**

```mermaid
flowchart TD
    F[Failure] --> C[Contain]
    C --> R[Recover or rollback]
    R --> V[Verify expected state]
    V --> N[Notify and document]
    N --> H[Handover and prevention]
```

#### Monday at the customer — fictional composite

The team reruns a failed local batch and it succeeds.

- **Tempting wrong move:** close the incident as fixed.
- **Better move:** Compare input and output counts, preserve the failed run evidence, and document why the rerun was safe. A second failure with the same version or a changed source response requires a new hypothesis.

### Tradeoffs

| Recovery | Choose when | Cost if wrong |
|---|---|---|
| Retry | Operation is bounded and repeat-safe | Duplicate or amplified effects if not idempotent |
| Rollback | Recent change is isolated and reversal is tested | Loses intended fix or leaves mixed state |
| Contain and wait | Cause/authority is unknown | User impact continues; communicate it explicitly |

### Failure walkthrough

- **What you notice:** rerun appears green but output is duplicated.
- **What to check:** no pre/post counts or idempotency check.
- **Possible cause:** recovery verified process completion rather than business state.
- **How to recover:** stop downstream use, reconcile the duplicate, and ask the owner about correction.
- **How to prevent a repeat:** define state-based verification and safe rerun behavior before recovery.

> **Common misconceptions:** Recovery evidence and root-cause evidence are separate. A customer handover is incomplete until the operator can repeat the safe action.

**Checkable artifact:** `repro.md` includes verification and handover fields.

<details><summary>Interview questions and model answers — recovery</summary>

1. **What proves recovery?** The expected state and control evidence, verified by the responsible owner; a process exit code alone is insufficient.
2. **When should you stop retrying?** On non-retryable errors, exhausted budget/deadline, ambiguous side effects, or an integrity/security signal.
3. **What belongs in handover?** Symptom, evidence, safe steps, stop conditions, owner/backup, and how to verify or escalate.

</details>

## Mid-chapter Exercises

### Exercise 2: Write a hypothesis log

List three hypotheses for a missing payment and the evidence that would distinguish them. **Hard.** [Model answer](../../solutions/ch08/exercise-hypotheses.md).

## Chapter Project: Minimal reproduction packet

### Overview and learning goals

Create a sanitized repro and recovery packet that lets another engineer investigate a missing-record symptom safely.

### Customer context

Use the fictional Ledgerly batch omission scenario. No customer logs or live access are allowed.

### Functional requirements

Include symptom, observed facts, environment/version, safe input, expected/observed results, control, hypotheses, diagnostic request, containment, recovery, verification, owner, backup, and escalation.

### Non-functional requirements

Synthetic/local only; no secrets; explicit redaction and retention; recovery is bounded and reversible; claims are labeled by confidence.

### Deliverables and exact file tree

```text
repro.md
```

### Step-by-step guide

1. Separate facts from hypotheses.
2. Minimize the reproduction and label all synthetic inputs.
3. Request only approved evidence.
4. Define containment and state-based verification.
5. Have a second operator follow the handover section.

### Acceptance criteria

```bash
python labs/ch08-debugging/check.py solutions/ch08/repro.md
python -m unittest discover -s labs/ch08-debugging/tests -v
```

### Scoring rubric

| Area | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Evidence | Mixes claims and facts | Some labels | Repro and hypotheses are clear | Evidence gaps drive next tests |
| Safety | Requests broad sensitive data | Redaction mentioned | Minimum approved request | Retention, escalation, and reset are explicit |
| Recovery | “Retry and see” | Action without verification | Bounded recovery and state check | Backup operator can safely execute and stop |

### Self-review checklist

- Can another person reproduce without customer data?
- What happens at 3 a.m. if access is lost?
- Who approves diagnostic data and who deletes it?
- Does recovery prove state, not just process completion?

### Stretch goals

1. Add a machine-readable hypothesis list and evidence status.
2. Add a sanitized support-bundle schema with an allowlist.

### Reference solution

See `solutions/ch08/repro.md`.

## Recap

- Start with observed facts and a control case.
- Minimize evidence requests and protect customer data.
- Label confidence and preserve uncertainty.
- Contain before experimenting with consequential systems.
- Verify recovered state and hand over the safe path.

## Self-check Quiz

1. What is the difference between an observation and a hypothesis?
2. Why is a full log bundle usually a poor first request?
3. What must a recovery check prove?
4. When is a retry unsafe?
5. What makes a handover usable?

<details><summary>Show quiz answers</summary>

1. An observation is evidenced behavior; a hypothesis is a proposed explanation awaiting a distinguishing test.
2. It expands privacy, security, retention, and review burden beyond the minimum needed.
3. That the intended state is restored, with control evidence and owner confirmation.
4. When effects are ambiguous, the operation is not repeat-safe, the error is permanent, or the retry budget is exhausted.
5. Reproducible steps, stop conditions, verification, owner/backup, and escalation.

</details>

## Further reading

- [Support bundle template](../../templates/runbook.md).
- [Course sources](../../SOURCES.md).
