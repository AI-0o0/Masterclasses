# Chapter 24: Operating LLM Systems

## Title and Overview

**Why did a short answer take so long and cost so much?**

A request may wait in a queue, search documents and call the model several times. A trace ties those steps to the same request. Each timed step is called a span.

- **Try this:** Compare the work done on each attempt with what the user received.
- **What success looks like:** You can find repeated work and keep the evidence available when drafting fails.

**Fictional customer:** Harbor Desk asks, “Keep drafting during outages.”

## Learning Objectives

After this chapter you can:

- Count the cost of repeated attempts.
- Check permissions before reusing a saved answer.
- Turn off drafting while keeping evidence available.
- Reproduce the `retry-budget` outcome and explain its consequences.

The lab uses a synthetic cumulative token cap before the next attempt. It simulates routing only. Each letter in a key stands for a distinct revision or scope. Real clients must also bound the next request itself.

### Traces, tokens and cost

Follow one request through search and answer generation using its request ID. Each timed step is a *span*. Count input and output tokens for every attempt, including failed attempts. Multiply the counts by the rates in the current provider agreement. Measure time spent waiting in a queue separately from time spent making the answer.

**Figure 24.1 — Traces, tokens and cost: decision path**

```text
request -> spans -> usage ledger -> budget check
```

#### Monday at the customer — fictional composite

Drafts become expensive while final answers stay short.

- **Tempting wrong move:** measure only final output.
- **What to check first:** Add the usage for each attempt, including the ones that failed.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** hidden retry cost.
- **What to do now:** Group attempts by trace and inspect repeated context.
- **When to reconsider:** a replay shows the context is necessary and affordable.

<details><summary>Common misconceptions and interview practice: How should missing usage be reported?</summary>

Write “unknown” for a missing reading. A blank entry could hide billed work. Compare the trace with the provider’s usage report.

[Compare your decision with the worked example](../../solutions/ch24/exercise-1.md).

</details>

## Mid-chapter Exercises

1. [Traces, tokens and cost](../../exercises/ch24/1.md) · [Model answer](../../solutions/ch24/exercise-1.md)
2. [Cache isolation and fallback](../../exercises/ch24/2.md) · [Model answer](../../solutions/ch24/exercise-2.md)
3. [Versions, drift, incidents and feedback](../../exercises/ch24/3.md) · [Model answer](../../solutions/ch24/exercise-3.md)

### Cache isolation and fallback

Sometimes the service saves an earlier result to answer a repeated question faster. Before returning it, check that the user still has permission and the source is still current. Keep results separate across customers, users’ access changes, questions and model versions. If drafting times out, show the permitted source evidence and say that the draft is unavailable.

**Figure 24.2 — Cache isolation and fallback: decision path**

```text
permission -> versioned cache -> generate or evidence only
```

#### Monday at the customer — fictional composite

A cached draft cites a retired policy.

- **Tempting wrong move:** extend cache expiry.
- **What to check first:** Compare the permission and document versions on the saved answer with today’s versions.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** stale advice.
- **What to do now:** Invalidate the affected revision and serve current evidence only.
- **When to reconsider:** the updated draft cites the correct source on the same questions.

<details><summary>Common misconceptions and interview practice: Why include the access revision?</summary>

A reader who could see the answer yesterday may have lost access today. Check permission before returning any saved text.

[Compare your decision with the worked example](../../solutions/ch24/exercise-2.md).

</details>

### Versions, drift, incidents and feedback

For each release, record which documents, search code, model and instructions were used. Test the same saved questions before and after a change. Also review new questions from users. A score can change because the questions changed, even if the software did not.

**Figure 24.3 — Versions, drift, incidents and feedback: decision path**

```text
flag -> small cohort -> feedback -> compare -> restore
```

#### Monday at the customer — fictional composite

Operators report wrong answers after a prompt release.

- **Tempting wrong move:** assume the prompt caused every miss.
- **What to check first:** Replay the same question with the old and new instructions while keeping the documents fixed.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** continued harmful suggestions.
- **What to do now:** Disable drafts for the affected group, preserve trace references and replay against the prior bundle.
- **When to reconsider:** reviewers confirm recovery on old and new cases.

<details><summary>Common misconceptions and interview practice: How does a flag help on call?</summary>

A feature flag is a switch. Turn drafting off for the affected users and check that they can still open permitted evidence.

[Compare your decision with the worked example](../../solutions/ch24/exercise-3.md).

</details>

## Chapter Project

### Overview, customer context and learning goals

**Your task:** Return a safe evidence view when language assistance fails.

**Work through one case first.** In `retry-budget`, the first attempt uses 4 units and the second uses 6. That uses all 10 units, so the reader gets `evidence-only`. The units are invented. The lab checks an allowed cache hit before charging for another draft.

### Functional requirements

1. Implement `decide(allowed, enabled, key, cached, usage, budget, timeout=False)`. Derive results from inputs, never the case name or expected column.
2. Run each example twice. Check that the input stays unchanged and the answer stays the same.
3. Write a short note for the service owner. What happens when a saved answer matches but access has been withdrawn? Include a safe next step and who will take it.

### Non-functional requirements

Use only the supplied sample data. The exercise makes no network calls; it only checks the supplied usage list. Use the case ID in an error message instead of copying private records.

### Deliverables and file responsibilities

```text
labs/ch24-llm-operations/README.md           setup and starter command
labs/ch24-llm-operations/starter.py          learner implementation
labs/ch24-llm-operations/cases.json          scenario inputs and acceptance labels
labs/ch24-llm-operations/expected-output.txt exact reference transcript
labs/ch24-llm-operations/tests/test_ch24.py contract, replay and transcript checks
solutions/ch24/reference.py        executable reference
solutions/ch24/decision.md         owner handoff
solutions/ch24/exercise-1.md     worked exercise 1
solutions/ch24/exercise-2.md     worked exercise 2
solutions/ch24/exercise-3.md     worked exercise 3
```

### Step-by-step guide

1. Walk through `hit`. List the inputs and the rule that determines the answer.
2. Predict `retry-budget` before writing code. Which rule should run first if two rules apply?
3. Follow the [lab instructions](../../labs/ch24-llm-operations/README.md), compare results, then hand the decision to a peer without coaching them.

### Acceptance criteria

First test your own `starter.py` in Git Bash. Without `FDE_EXERCISE`, the tests run the supplied solution.

```bash
FDE_EXERCISE=24 python -m unittest discover -s labs/ch24-llm-operations/tests -v
```

Then compare with the reference:

```bash
python solutions/ch24/reference.py
python -m unittest discover -s labs/ch24-llm-operations/tests -v
```

All tests should pass. The reference prints these lines:

```text
hit: cache
revoked: deny
revision: draft-eligible
flag-off: evidence-only
timeout: evidence-only
retry-budget: evidence-only
```

### Scoring rubric

| Area | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Problem and scope | Repeats request | Names user | Explains underlying task | Names exclusions and owner |
| Correctness and data | Hardcoded labels | Happy case | All fixtures pass | New boundary case passes |
| Reliability and security | Exposes inputs | Handles errors | Safe repeatable output | Access loss rehearsed |
| Communication and handover | No note | Generic advice | Evidence and owner | Peer reproduces recovery |

### Self-review checklist

What happens when a saved answer matches but access has been withdrawn? Give your note to a peer and ask them to point to the evidence for their answer.

### Stretch goals

- Combine the last failure with an empty input and define a safe precedence rule.
- Add a versioned decision history and a sanitized change summary for the service owner.

### Reference solution

[Implementation](../../solutions/ch24/reference.py) · [Handoff](../../solutions/ch24/decision.md)

## Recap

- Group attempts by trace and inspect repeated context.
- Invalidate the affected revision and serve current evidence only.
- Disable drafts for the affected group, preserve trace references and replay against the prior bundle.
- Retain the reviewed case and version.
- Rehearse recovery with the service owner.

## Self-check Quiz

1. How should missing usage be reported?
2. Why include the access revision?
3. How does a flag help on call?
4. What if `retry-budget` occurs?
5. Who can resolve a disputed decision?

<details><summary>Answers</summary>

1. Write “unknown” for a missing reading. A blank entry could hide billed work. Compare the trace with the provider’s usage report.
2. A reader who could see the answer yesterday may have lost access today. Check permission before returning any saved text.
3. A feature flag is a switch. Turn drafting off for the affected users and check that they can still open permitted evidence.
4. Expect `evidence-only`. Reproduce with the matching case before changing policy.
5. The service owner, after reviewing the case evidence and remaining assumptions.

</details>

## Further reading

[Course evidence and scope](../../SOURCES.md#field-labs)
