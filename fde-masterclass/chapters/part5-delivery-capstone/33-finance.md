# Chapter 33: Case Study: Finance Reconciliation Workflow

## Title and Overview

**Is the invoice short, or did the payment arrive in parts?**

The first settlement looks too small. A second settlement may cover the difference. Someone must confirm that the payment file is complete before finance acts.

- **Try this:** Add the settled amounts for one invoice and currency, then check whether the evidence changed during review.
- **What success looks like:** You can distinguish a balanced invoice from an approved action.

**Fictional customer:** Estuary Finance asks, “Automatically clear short payments.”

## Learning Objectives

After this chapter you can:

- Add split payments without counting a repeat twice.
- Spot an approval based on an old balance.
- Check for a saved result before retrying.
- Reproduce the `retry` outcome and explain its consequences.

**[Read the complete engagement in order](../../labs/ch33-finance/engagement.md)**. Stop before the complication, write your response and compare it with the operator decision.

### Grouping and attribution

Compare the invoice amount with the settled payments in the same currency. Keep each payment ID and the version of the source data. Ignore an exact duplicate; send two different values for the same payment ID for review.

**Figure 33.1 — Grouping and attribution: decision path**

```text
payment IDs -> deduplicate -> group -> compare
```

#### Monday at the customer — fictional composite

An early component leaves an apparent shortfall.

- **Tempting wrong move:** create an adjustment for the first row.
- **What to check first:** Add the distinct payment amounts for the same invoice and currency.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** an unnecessary adjustment.
- **What to do now:** Wait for the complete batch and reconcile all components together.
- **When to reconsider:** the settlement owner confirms finality and a residual remains.

<details><summary>Common misconceptions and interview practice: What does a zero residual establish?</summary>

A zero difference means the amounts add up. It says nothing about who can post changes or whether the source sent every record.

[Compare your decision with the worked example](../../solutions/ch33/exercise-1.md).

</details>

## Mid-chapter Exercises

1. [Grouping and attribution](../../exercises/ch33/1.md) · [Model answer](../../solutions/ch33/exercise-1.md)
2. [Bound human review](../../exercises/ch33/2.md) · [Model answer](../../solutions/ch33/exercise-2.md)
3. [Audit trail and replay](../../exercises/ch33/3.md) · [Model answer](../../solutions/ch33/exercise-3.md)

### Bound human review

An approval must name the invoice, data version and proposed amount. Check that the reviewer still has permission, and use a different person to prepare and approve the change. If the source data changes, ask for a new approval.

**Figure 33.2 — Bound human review: decision path**

```text
proposal -> independent reviewer -> version check -> simulated effect
```

#### Monday at the customer — fictional composite

A later payment arrives while the reviewer has the case open.

- **Tempting wrong move:** apply yesterday’s approval to a new balance.
- **What to check first:** Compare the invoice version and difference on the review screen with the latest payment group.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** a duplicate credit.
- **What to do now:** Invalidate the proposal and show the refreshed breakdown.
- **When to reconsider:** an independent reviewer approves the updated scope.

<details><summary>Common misconceptions and interview practice: Which fields should the reviewer see?</summary>

Show payment IDs, currency, difference, version and proposed action so the reviewer can see exactly what would change.

[Compare your decision with the worked example](../../solutions/ch33/exercise-2.md).

</details>

### Audit trail and replay

Save the decision ID, its result and its audit record together as one database transaction. Record who reviewed it, the earlier state and which evidence they used. If the request times out and the result is unclear, look up the original decision before trying again.

**Figure 33.3 — Audit trail and replay: decision path**

```text
action identity -> committed record -> replay result
```

#### Monday at the customer — fictional composite

The reviewer clicks again after losing the confirmation.

- **Tempting wrong move:** create a fresh action identity.
- **What to check first:** Look up the original action ID and its saved result before sending anything again.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** a second simulated application.
- **What to do now:** Look up the original result and reconcile ambiguous state.
- **When to reconsider:** the operator verifies no effect under the original key.

<details><summary>Common misconceptions and interview practice: What must survive restart?</summary>

Save the decision and its audit record together so the next process can find them. Chapter 33 models this with a flag; Chapter 34 uses SQLite.

[Compare your decision with the worked example](../../solutions/ch33/exercise-3.md).

</details>

## Chapter Project

## Customer and context

Estuary Finance (fictional composite). The finance controller decides whether to proceed. Only finance reviews deltas. Treasury owns finality. The review tool has no payment credentials and the close window cannot wait for speculative retries.

## Stated request vs underlying need

“Automatically clear short payments.”

Separate grouped settlement evidence from authorization to change a record.

## Discovery findings and assumptions log

Observed: PAY-02 and PAY-03 refer to INV-1003. Assumption: the settlement export is complete. Treasury must confirm the batch control record before any proposal.

## Scope: goals, non-goals, success metrics

Compare the synthetic USD invoice using integer minor units, identify conflicting references and simulate an approved action once. No ledger posting or auto-approval.

## Constraints (security, network, data, people, time)

Only finance reviews deltas. Treasury owns finality. The review tool has no payment credentials and the close window cannot wait for speculative retries.

## Solution design (Mermaid diagram) and alternatives rejected

**Decision flow — Finance Reconciliation Workflow**

```mermaid
flowchart LR
    P[Settlements] --> G[Group by invoice]
    G --> D[Difference]
    D --> R[Controller]
    R --> H[Action history]
```

Automatic writeback would convert an incomplete batch into an accounting change. Keep the comparison read-only, with explicit approval for a simulated action.

## Delivery plan (thin slices, milestones, risks and mitigations)

Start with the balanced split. Introduce a conflicting duplicate and then a changed revision. The controller owns the stale decision risk and can pause approvals.

## Data and integration decisions

The fixed invoice is INV-1003 for USD 999 minor units. Inputs model a trusted approval record and prior-action lookup. The next chapter persists simulated decisions. A live implementation must authenticate the reviewer and derive ledger state server-side.

## Failure modes in the field (table: failure, impact, detection, mitigation)

| Failure | Impact | Detection | Mitigation |
|---|---|---|---|
| create an adjustment for the first row | an unnecessary adjustment | An early component leaves an apparent shortfall. | Wait for the complete batch and reconcile all components together. |
| apply yesterday’s approval to a new balance | a duplicate credit | A later payment arrives while the reviewer has the case open. | Invalidate the proposal and show the refreshed breakdown. |
| create a fresh action identity | a second simulated application | The reviewer clicks again after losing the confirmation. | Look up the original result and reconcile ambiguous state. |

## Security, privacy and compliance considerations

Restrict component references to finance and record decisions in a protected history. Keep free text out of action parameters. Awareness only, not legal advice. Confirm obligations with customer compliance staff.

## Pilot, rollout and adoption plan

Shadow the manual close. Have a second controller challenge every suggested delta and exercise a retry before considering expansion.

## Handover and operations

Treasury confirms the final manifest; finance rechecks unresolved references. After a timeout operators must locate the original action before resuming.

## What went wrong (a realistic complication injected into the story) and how it was handled

A component arrived during approval. The team compared revisions, discarded the stale proposal and grouped both payments. The full balance reconciled with no adjustment.

## Product feedback generated

Expose grouped evidence and automatic invalidation when revisions change. Keep customer-specific adjustment policy outside the generic matcher.

## Interview variant: how to present this engagement in 45 minutes

Use the [assumed timing](../../calc/case-interview.json): 10 minutes eliciting the real request, 15 drawing the boundary, 10 working through `retry` and 10 defending the handoff. Ask the interviewer: What does a zero residual establish? Close with a decision for the finance controller and evidence that would reverse it.

### Overview, customer context and learning goals

**Your task:** Separate grouped settlement evidence from authorization to change a record.

**Work through one case first.** In `split`, 899 cents plus 100 cents equals the invoice total of 999 cents. With only the first payment, the difference would be 100 cents. The lab takes the revision and the prior recording flag from the caller. It cannot confirm that a bank settled a payment.

### Functional requirements

1. Implement `decide(rows, revision, approval=None, recorded=False)`. Derive results from inputs, never the case name or expected column.
2. Run each example twice. Check that the input stays unchanged and the answer stays the same.
3. Write a short note for the finance controller. Which approval becomes stale if a second payment arrives? Include a safe next step and who will take it.

### Non-functional requirements

Use only the supplied sample data. The exercise makes no network calls and simulates decisions; it cannot confirm a bank settlement or post to a ledger. Use the case ID in an error message instead of copying private records.

### Deliverables and file responsibilities

```text
labs/ch33-finance/README.md           setup and starter command
labs/ch33-finance/starter.py          learner implementation
labs/ch33-finance/cases.json          scenario inputs and acceptance labels
labs/ch33-finance/expected-output.txt exact reference transcript
labs/ch33-finance/tests/test_ch33.py contract, replay and transcript checks
solutions/ch33/reference.py        executable reference
solutions/ch33/decision.md         owner handoff
solutions/ch33/exercise-1.md     worked exercise 1
solutions/ch33/exercise-2.md     worked exercise 2
solutions/ch33/exercise-3.md     worked exercise 3
```

### Step-by-step guide

1. Walk through `split`. List the inputs and the rule that determines the answer.
2. Predict `retry` before writing code. Which rule should run first if two rules apply?
3. Follow the [lab instructions](../../labs/ch33-finance/README.md), compare results, then hand the decision to a peer without coaching them.

### Acceptance criteria

First test your own `starter.py` in Git Bash. Without `FDE_EXERCISE`, the tests run the supplied solution.

```bash
FDE_EXERCISE=33 python -m unittest discover -s labs/ch33-finance/tests -v
```

Then compare with the reference:

```bash
python solutions/ch33/reference.py
python -m unittest discover -s labs/ch33-finance/tests -v
```

All tests should pass. The reference prints these lines:

```text
split: balanced
conflict: quarantine
stale: review
approved: simulate:INV-1003:v2:100
retry: already-recorded
```

### Scoring rubric

| Area | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Problem and scope | Repeats request | Names user | Explains underlying task | Names exclusions and owner |
| Correctness and data | Hardcoded labels | Happy case | All fixtures pass | New boundary case passes |
| Reliability and security | Exposes inputs | Handles errors | Safe repeatable output | Access loss rehearsed |
| Communication and handover | No note | Generic advice | Evidence and owner | Peer reproduces recovery |

### Self-review checklist

Which approval becomes stale if a second payment arrives? Give your note to a peer and ask them to point to the evidence for their answer.

### Stretch goals

- Combine the last failure with an empty input and define a safe precedence rule.
- Add a versioned decision history and a sanitized change summary for the finance controller.

### Reference solution

[Implementation](../../solutions/ch33/reference.py) · [Handoff](../../solutions/ch33/decision.md)

## Recap

- Wait for the complete batch and reconcile all components together.
- Invalidate the proposal and show the refreshed breakdown.
- Look up the original result and reconcile ambiguous state.
- Retain the reviewed case and version.
- Rehearse recovery with the finance controller.

## Self-check Quiz

1. What does a zero residual establish?
2. Which fields should the reviewer see?
3. What must survive restart?
4. What if `retry` occurs?
5. Who can resolve a disputed decision?

<details><summary>Answers</summary>

1. A zero difference means the amounts add up. It says nothing about who can post changes or whether the source sent every record.
2. Show payment IDs, currency, difference, version and proposed action so the reviewer can see exactly what would change.
3. Save the decision and its audit record together so the next process can find them. Chapter 33 models this with a flag; Chapter 34 uses SQLite.
4. Expect `already-recorded`. Reproduce with the matching case before changing policy.
5. The finance controller, after reviewing the case evidence and remaining assumptions.

</details>

## Further reading

[Course evidence and scope](../../SOURCES.md#field-labs)
