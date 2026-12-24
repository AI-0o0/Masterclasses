# Chapter 29: Postmortems, Retrospectives and Product Feedback

## Title and Overview

**Why did the dashboard stay green when a delivery was missing?**

A postmortem reconstructs an incident and identifies ways to prevent a repeat. A retrospective looks at how the team worked together and what it can improve.

- **Try this:** Compare the time the export finished with the time it became available to the customer.
- **What success looks like:** You can explain what happened, what remains uncertain and how to test the proposed fix.

**Fictional customer:** Beacon Dispatch asks, “Tell us who missed the drop.”

## Learning Objectives

After this chapter you can:

- Separate the timeline from guesses about the cause.
- Prove that the team cleared the backlog.
- Decide when a fix belongs in a shared product.
- Reproduce the `duplicate-report` outcome and explain its consequences.

### Customer update — fictional example

Dispatch reports are delayed. The manual register remains available. The export completed, and we are checking which jobs entered the queue. The duty manager will update you after reconciling the backlog.

**Follow-up:** Before the next release, the pipeline owner will simulate a missing marker. Closure requires the dashboard to show incomplete delivery and the operator to receive the correct escalation.

### Blameless review and timeline

Write down when the problem began, when anyone noticed and when the customer was told. Use job IDs and the same time zone. Ask what the operator could see at the time and what would have limited the effect.

**Figure 29.1 — Blameless review and timeline: decision path**

```text
manifest event -> visible symptom -> detection -> recovery proof
```

#### Monday at the customer — fictional composite

The export completed but no ready marker appeared.

- **Tempting wrong move:** blame the operator who followed the green dashboard.
- **What to check first:** Place the export time and the first missing completion signal on the same timeline.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** fixing the wrong component.
- **What to do now:** Record the missing marker and the dashboard’s narrow health definition.
- **When to reconsider:** a producer trace identifies another contributing condition.

<details><summary>Common misconceptions and interview practice: What distinguishes a contributing factor from speculation?</summary>

A missing marker is observable. A claim that a process crashed needs supporting logs. A successful write in another folder could change the explanation.

[Compare your decision with the worked example](../../solutions/ch29/exercise-1.md).

</details>

## Mid-chapter Exercises

1. [Blameless review and timeline](../../exercises/ch29/1.md) · [Model answer](../../solutions/ch29/exercise-1.md)
2. [Customer communication and retrospective](../../exercises/ch29/2.md) · [Model answer](../../solutions/ch29/exercise-2.md)
3. [Product requests versus forks](../../exercises/ch29/3.md) · [Model answer](../../solutions/ch29/exercise-3.md)

### Customer communication and retrospective

Tell the customer what was affected, what still works, how recovery was checked and what remains uncertain. Name who will provide the next update. Later, review how the team made decisions. Give each improvement an owner, a due date and a test that shows it worked.

**Figure 29.2 — Customer communication and retrospective: decision path**

```text
impact -> update -> action owner -> drill evidence
```

#### Monday at the customer — fictional composite

A customer receives a recovery message before backlog reconciliation.

- **Tempting wrong move:** equate a restart with full recovery.
- **What to check first:** Compare the number waiting before the restart with completed and still pending jobs.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** premature return to automation.
- **What to do now:** Correct the update and retain manual dispatch until queue totals reconcile.
- **When to reconsider:** the duty manager validates the backlog.

<details><summary>Common misconceptions and interview practice: What closes an action item?</summary>

Repeat the failure in a drill. Close the action only when the team detects the missing delivery and accounts for the backlog.

[Compare your decision with the worked example](../../solutions/ch29/exercise-2.md).

</details>

### Product requests versus forks

If the same problem appears at several depots, compare examples from each one. Ask what stays the same and which rules differ. Put shared behavior in the product when it will help many customers. Keep a one-customer rule in that customer’s settings. A separate copy of the product needs its own updates and support.

**Figure 29.3 — Product requests versus forks: decision path**

```text
local workaround -> compare contexts -> product review -> adoption test
```

#### Monday at the customer — fictional composite

Different depots use different ready marker names.

- **Tempting wrong move:** hardcode a special reader per depot.
- **What to check first:** Compare what each depot means by “ready” before comparing file names.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** fragmented maintenance.
- **What to do now:** Propose configurable completion criteria with a shared incomplete state.
- **When to reconsider:** another integration reproduces the same need.

<details><summary>Common misconceptions and interview practice: When does a one-off stay local?</summary>

If only one depot needs a special file name, keep that translation in its connector. Name a maintainer and say when it can be removed.

[Compare your decision with the worked example](../../solutions/ch29/exercise-3.md).

</details>

## Chapter Project

### Overview, customer context and learning goals

**Your task:** Prevent a repeat and turn evidence into a reusable product decision.

**Work through one case first.** In `restart`, the service runs again but the team has yet to account for the waiting jobs. Keep recovery open. A second report from the same depot also counts as only one setting when deciding whether to change the product.

### Functional requirements

1. Implement `decide(reconciled, owner, drill, contexts, invariant)`. Derive results from inputs, never the case name or expected column.
2. Run each example twice. Check that the input stays unchanged and the answer stays the same.
3. Write a short note for the incident lead. Which observation would let the team announce recovery? Include a safe next step and who will take it.

### Non-functional requirements

Use only the supplied case details. The exercise does not investigate a real incident or make network calls. Use the case ID in an error message instead of copying private records.

### Deliverables and file responsibilities

```text
labs/ch29-retrospective/README.md           setup and starter command
labs/ch29-retrospective/starter.py          learner implementation
labs/ch29-retrospective/cases.json          scenario inputs and acceptance labels
labs/ch29-retrospective/expected-output.txt exact reference transcript
labs/ch29-retrospective/tests/test_ch29.py contract, replay and transcript checks
solutions/ch29/reference.py        executable reference
solutions/ch29/decision.md         owner handoff
solutions/ch29/exercise-1.md     worked exercise 1
solutions/ch29/exercise-2.md     worked exercise 2
solutions/ch29/exercise-3.md     worked exercise 3
```

### Step-by-step guide

1. Walk through `restart`. List the inputs and the rule that determines the answer.
2. Predict `duplicate-report` before writing code. Which rule should run first if two rules apply?
3. Follow the [lab instructions](../../labs/ch29-retrospective/README.md), compare results, then hand the decision to a peer without coaching them.

### Acceptance criteria

First test your own `starter.py` in Git Bash. Without `FDE_EXERCISE`, the tests run the supplied solution.

```bash
FDE_EXERCISE=29 python -m unittest discover -s labs/ch29-retrospective/tests -v
```

Then compare with the reference:

```bash
python solutions/ch29/reference.py
python -m unittest discover -s labs/ch29-retrospective/tests -v
```

All tests should pass. The reference prints these lines:

```text
restart: recovery-open
no-owner: action-open
repeated: product-review
duplicate-report: owned-adapter
```

### Scoring rubric

| Area | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Problem and scope | Repeats request | Names user | Explains underlying task | Names exclusions and owner |
| Correctness and data | Hardcoded labels | Happy case | All fixtures pass | New boundary case passes |
| Reliability and security | Exposes inputs | Handles errors | Safe repeatable output | Access loss rehearsed |
| Communication and handover | No note | Generic advice | Evidence and owner | Peer reproduces recovery |

### Self-review checklist

Which observation would let the team announce recovery? Give your note to a peer and ask them to point to the evidence for their answer.

### Stretch goals

- Combine the last failure with an empty input and define a safe precedence rule.
- Add a versioned decision history and a sanitized change summary for the incident lead.

### Reference solution

[Implementation](../../solutions/ch29/reference.py) · [Handoff](../../solutions/ch29/decision.md)

## Recap

- Record the missing marker and the dashboard’s narrow health definition.
- Correct the update and retain manual dispatch until queue totals reconcile.
- Propose configurable completion criteria with a shared incomplete state.
- Retain the reviewed case and version.
- Rehearse recovery with the incident lead.

## Self-check Quiz

1. What distinguishes a contributing factor from speculation?
2. What closes an action item?
3. When does a one-off stay local?
4. What if `duplicate-report` occurs?
5. Who can resolve a disputed decision?

<details><summary>Answers</summary>

1. A missing marker is observable. A claim that a process crashed needs supporting logs. A successful write in another folder could change the explanation.
2. Repeat the failure in a drill. Close the action only when the team detects the missing delivery and accounts for the backlog.
3. If only one depot needs a special file name, keep that translation in its connector. Name a maintainer and say when it can be removed.
4. Expect `owned-adapter`. Reproduce with the matching case before changing policy.
5. The incident lead, after reviewing the case evidence and remaining assumptions.

</details>

## Further reading

[Course evidence and scope](../../SOURCES.md#field-labs)
