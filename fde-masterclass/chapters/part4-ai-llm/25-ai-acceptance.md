# Chapter 25: Setting Expectations and Acceptance for AI Work

## Title and Overview

**What should you tell a sponsor after one serious wrong answer?**

A pilot can look good overall while failing on the cases that matter most. A claim that changes a payment deserves a different response from a spelling mistake.

- **Try this:** Separate routine and disputed claims. Count how often the system answers, gets it right or asks for help.
- **What success looks like:** You can explain when to pause a trial even if its average score looks good.

**Fictional customer:** River Claims asks, “Promise every answer will be right.”

## Learning Objectives

After this chapter you can:

- Compare accuracy with the share of questions answered.
- Find groups missing from a trial.
- Explain when a serious error should pause a pilot.
- Reproduce the `critical` outcome and explain its consequences.

### Worked acceptance clause

Agree on groups of cases before the trial. A group, sometimes called a *slice*, might contain only disputed claims. In this example, pause expansion if any group lacks enough evidence. Stop drafting immediately after a serious error. The claims director reviews the incident and decides whether to restart. The lab assumes you supplied every group. It cannot detect a missing group on its own.

### Outcome distributions and thresholds

Suppose ten questions qualify. The assistant answers eight, gets six right and declines two. Three different measures tell you what happened:

- **Coverage:** How many got an answer? 8 out of 10, or 80%.
- **Accuracy among answers:** How many answers were right? 6 out of 8, or 75%.
- **Correct completions:** How many eligible questions got a correct answer? 6 out of 10, or 60%. This is the fraction the lab checks.

If nobody gets an answer, accuracy among answers is undefined. Report how many times the assistant declined, failed technically or gave an unsafe answer. Use the same eligibility rules for every version.

**Figure 25.1 — Outcome distributions and thresholds: decision path**

```text
eligible cases -> slice by risk -> outcomes -> decision
```

#### Monday at the customer — fictional composite

Routine lookups hide misses on disputed claims.

- **Tempting wrong move:** use a pooled mean.
- **What to check first:** Count correct answers and total cases separately for routine and disputed claims.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** silent failure in a rare category.
- **What to do now:** Report denominators by slice and agree a minimum for each before testing.
- **When to reconsider:** the owner accepts the observed risk in each slice.

<details><summary>Common misconceptions and interview practice: How could abstention inflate apparent quality?</summary>

If the tool answers one easy question correctly and skips nine, it is correct on every answer but covers only one in ten questions. Report both counts.

[Compare your decision with the worked example](../../solutions/ch25/exercise-1.md).

</details>

## Mid-chapter Exercises

1. [Outcome distributions and thresholds](../../exercises/ch25/1.md) · [Model answer](../../solutions/ch25/exercise-1.md)
2. [Probabilistic acceptance and pilot evidence](../../exercises/ch25/2.md) · [Model answer](../../solutions/ch25/exercise-2.md)
3. [The one wrong answer escalation](../../exercises/ch25/3.md) · [Model answer](../../solutions/ch25/exercise-3.md)

### Probabilistic acceptance and pilot evidence

Asking the same question ten ways can repeat the same mistake. Include different roles and sources. Save some examples for a final test and do not use them while adjusting your system. This saved set is sometimes called a *holdout*. A narrow statistical range can still mislead if your sample leaves out the night shift.

**Figure 25.2 — Probabilistic acceptance and pilot evidence: decision path**

```text
offline replay -> supervised cohort -> audited sample
```

#### Monday at the customer — fictional composite

A pilot includes only volunteers familiar with the tool.

- **Tempting wrong move:** generalize to all shifts.
- **What to check first:** List every shift and role represented in the pilot. Circle the ones missing from your sample.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** unsupported expansion.
- **What to do now:** Limit use to the group you observed and recruit missing roles.
- **When to reconsider:** independent review covers the intended population.

<details><summary>Common misconceptions and interview practice: What does a passing pilot authorize?</summary>

A successful trial supports a decision about those users and that version. Expanding it requires a new decision.

[Compare your decision with the worked example](../../solutions/ch25/exercise-2.md).

</details>

### The one wrong answer escalation

Severity drives containment. Distinguish a typo from a recommendation that could trigger a payment. Preserve sanitized evidence and assign a decision maker before discussing aggregate rates.

**Figure 25.3 — The one wrong answer escalation: decision path**

```text
report -> contain -> adjudicate -> replay -> sign-off
```

#### Monday at the customer — fictional composite

A reviewer catches an incorrect payment instruction.

- **Tempting wrong move:** dismiss it as an outlier.
- **What to check first:** Check whether anyone followed the incorrect instruction and which other drafts use the same rule.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** financial harm.
- **What to do now:** Pause affected drafts, check downstream actions and inform the claims director.
- **When to reconsider:** the corrected case and related variants pass expert review.

<details><summary>Common misconceptions and interview practice: What should the sponsor hear first?</summary>

Say what could have changed, what you paused, what you still need to check and who will give the next update.

[Compare your decision with the worked example](../../solutions/ch25/exercise-3.md).

</details>

## Chapter Project

### Overview, customer context and learning goals

**Your task:** Define a defensible pilot decision under uncertainty.

**Work through one case first.** In `rare`, the easy group scores 100 out of 100. The harder group scores 2 out of 5. Together that is 102 out of 105, about 97%. The harder group scores only 40%, below the example threshold of 80%, so the decision is `hold`.

### Functional requirements

1. Implement `decide(slices, minimum, threshold, severe=False)`. Derive results from inputs, never the case name or expected column.
2. Run each example twice. Check that the input stays unchanged and the answer stays the same.
3. Write a short note for the claims director. Why does 4 out of 5 earn a review while 2 out of 5 stops the trial? Include a safe next step and who will take it.

### Non-functional requirements

Use only the supplied sample data. The exercise makes no network calls and does not sample a live service. Use the case ID in an error message instead of copying private records.

### Deliverables and file responsibilities

```text
labs/ch25-ai-acceptance/README.md           setup and starter command
labs/ch25-ai-acceptance/starter.py          learner implementation
labs/ch25-ai-acceptance/cases.json          scenario inputs and acceptance labels
labs/ch25-ai-acceptance/expected-output.txt exact reference transcript
labs/ch25-ai-acceptance/tests/test_ch25.py contract, replay and transcript checks
solutions/ch25/reference.py        executable reference
solutions/ch25/decision.md         owner handoff
solutions/ch25/exercise-1.md     worked exercise 1
solutions/ch25/exercise-2.md     worked exercise 2
solutions/ch25/exercise-3.md     worked exercise 3
```

### Step-by-step guide

1. Walk through `boundary`. List the inputs and the rule that determines the answer.
2. Predict `critical` before writing code. Which rule should run first if two rules apply?
3. Follow the [lab instructions](../../labs/ch25-ai-acceptance/README.md), compare results, then hand the decision to a peer without coaching them.

### Acceptance criteria

First test your own `starter.py` in Git Bash. Without `FDE_EXERCISE`, the tests run the supplied solution.

```bash
FDE_EXERCISE=25 python -m unittest discover -s labs/ch25-ai-acceptance/tests -v
```

Then compare with the reference:

```bash
python solutions/ch25/reference.py
python -m unittest discover -s labs/ch25-ai-acceptance/tests -v
```

All tests should pass. The reference prints these lines:

```text
boundary: pilot-review
rare: hold
small: hold
critical: contain
```

### Scoring rubric

| Area | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Problem and scope | Repeats request | Names user | Explains underlying task | Names exclusions and owner |
| Correctness and data | Hardcoded labels | Happy case | All fixtures pass | New boundary case passes |
| Reliability and security | Exposes inputs | Handles errors | Safe repeatable output | Access loss rehearsed |
| Communication and handover | No note | Generic advice | Evidence and owner | Peer reproduces recovery |

### Self-review checklist

Why does 4 out of 5 earn a review while 2 out of 5 stops the trial? Give your note to a peer and ask them to point to the evidence for their answer.

### Stretch goals

- Combine the last failure with an empty input and define a safe precedence rule.
- Add a versioned decision history and a sanitized change summary for the claims director.

### Reference solution

[Implementation](../../solutions/ch25/reference.py) · [Handoff](../../solutions/ch25/decision.md)

## Recap

- Report denominators by slice and agree a minimum for each before testing.
- Limit use to the group you observed and recruit missing roles.
- Pause affected drafts, check downstream actions and inform the claims director.
- Retain the reviewed case and version.
- Rehearse recovery with the claims director.

## Self-check Quiz

1. How could abstention inflate apparent quality?
2. What does a passing pilot authorize?
3. What should the sponsor hear first?
4. What if `critical` occurs?
5. Who can resolve a disputed decision?

<details><summary>Answers</summary>

1. If the tool answers one easy question correctly and skips nine, it is correct on every answer but covers only one in ten questions. Report both counts.
2. A successful trial supports a decision about those users and that version. Expanding it requires a new decision.
3. Say what could have changed, what you paused, what you still need to check and who will give the next update.
4. Expect `contain`. Reproduce with the matching case before changing policy.
5. The claims director, after reviewing the case evidence and remaining assumptions.

</details>

## Further reading

[Course evidence and scope](../../SOURCES.md#field-labs)
