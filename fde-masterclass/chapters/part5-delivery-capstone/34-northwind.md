# Chapter 34: Capstone: Northwind Engagement

## Title and Overview

**Which invoices can Northwind explain, and which need a person?**

Northwind Freight & Finance wants to close its books faster. You have invoices, payments and a ledger. They disagree in several different ways.

- **Try this:** Trace one invoice to its payments and ledger entry. Ask who can confirm a missing link and who can approve a review.
- **What success looks like:** You can demonstrate a read-only comparison and recover a review after an interruption without recording it twice.

**Fictional customer:** Northwind Freight & Finance asks, “Clear freight invoices automatically.”

## Learning Objectives

After this chapter you can:

- Trace an invoice through payments and the ledger.
- Explain missing records and conflicting amounts.
- Recover a review after an interruption.
- Demonstrate the offline workflow to the controller.
- Reproduce the `replay` outcome and explain its consequences.

### Required engagement specification

Follow the [eight-week project plan, five system diagrams, data model, staged failures and final checks](../../capstone/northwind-engagement/README.md). Build the comparison and review engine before the scenario driver. Give the sponsor the [decision record](../../solutions/ch34/acceptance.md) with evidence from your tests. A passing scenario driver alone is not enough. Run `python capstone/northwind-engagement/acceptance.py` five times in fresh processes.

### Scope and source ownership

Ask the desk to demonstrate its last unresolved exception. Identify who owns the invoice, the settlement batch and the ledger crosswalk. Negotiate visibility first and reserve changes for named approvers.

**Figure 34.1 — Scope and source ownership: decision path**

```text
observe close -> classify exceptions -> agree exclusions
```

#### Monday at the customer — fictional composite

The sponsor wants automation while Treasury disputes the mapping.

- **Tempting wrong move:** treat sponsor urgency as data approval.
- **What to check first:** Ask Treasury to trace one ledger code back to the invoice it represents.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** unauthorized corrections.
- **What to do now:** Limit the slice to read-only comparison.
- **When to reconsider:** Treasury validates the mapping between records and the units used.

<details><summary>Common misconceptions and interview practice: What is the smallest useful delivery?</summary>

Start with a read-only list of differences. Link each row to the records a reviewer needs and mark missing evidence.

[Compare your decision with the worked example](../../solutions/ch34/exercise-1.md).

</details>

## Mid-chapter Exercises

1. [Scope and source ownership](../../exercises/ch34/1.md) · [Model answer](../../solutions/ch34/exercise-1.md)
2. [Three-way reconciliation](../../exercises/ch34/2.md) · [Model answer](../../solutions/ch34/exercise-2.md)
3. [Approval, audit and interruption](../../exercises/ch34/3.md) · [Model answer](../../solutions/ch34/exercise-3.md)
4. [Restricted deployment and ownership](../../exercises/ch34/4.md) · [Model answer](../../solutions/ch34/exercise-4.md)

### Three-way reconciliation

Compare whole cents (or the currency’s smallest unit) only within the same currency. Add eligible payment parts before comparing them with an invoice. Keep payments without a matching invoice visible. Show the difference between no ledger row and a ledger row whose amount is zero.

**Figure 34.2 — Three-way reconciliation: decision path**

```text
active invoices -> grouped payments -> ledger comparison -> queue
```

#### Monday at the customer — fictional composite

A single component appears short while a sibling payment settles the residual.

- **Tempting wrong move:** post an adjustment per component.
- **What to check first:** List each payment once and compare their sum with the invoice and ledger.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** double settlement.
- **What to do now:** Compare the complete payment group before classifying differences.
- **When to reconsider:** the final manifest confirms a residual.

<details><summary>Common misconceptions and interview practice: What invalidates a batch?</summary>

Stop if a row cannot be read or a ledger code could mean two things. A missing ledger entry can instead be reported for review.

[Compare your decision with the worked example](../../solutions/ch34/exercise-2.md).

</details>

### Approval, audit and interruption

An AI model may explain a proposed action, but it cannot approve it. A separate controller reviews each exception. Tie the decision to the evidence version and save one unique audit record in the same database transaction.

**Figure 34.3 — Approval, audit and interruption: decision path**

```text
snapshot -> proposal -> independent approval -> commit
```

#### Monday at the customer — fictional composite

The operator loses confirmation during a review.

- **Tempting wrong move:** submit a new decision without inspection.
- **What to check first:** Compare the saved decision key and evidence version with the pending request.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** repeated actions.
- **What to do now:** Inspect the durable key and revalidate evidence before a retry.
- **When to reconsider:** the audit store confirms a missing effect.

<details><summary>Common misconceptions and interview practice: How should stale decisions behave?</summary>

If the evidence changed, show the new difference and ask for fresh approval. Replaying a saved decision should never create another entry.

[Compare your decision with the worked example](../../solutions/ch34/exercise-3.md).

</details>

### Restricted deployment and ownership

The proposed production design uses the customer’s local sign-in service and approved files transferred offline. The lab uses made-up identity and advice results. Before handover, ask the backup operator to practise handling an interruption and restoring the service.

**Figure 34.4 — Restricted deployment and ownership: decision path**

```text
approved bundle -> local service -> deputy rehearsal -> handoff
```

#### Monday at the customer — fictional composite

The staging demo succeeds but the target has no outbound internet.

- **Tempting wrong move:** rely on a remote provider at runtime.
- **What to check first:** Run the comparison without the optional drafting service and ask the operator to explain the result.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** a blocked financial close.
- **What to do now:** Keep deterministic comparison available without the advisory feature.
- **When to reconsider:** the local operator demonstrates the approved offline path.

<details><summary>Common misconceptions and interview practice: Who accepts residual risk?</summary>

The controller decides whether the remaining business risk is acceptable. Record that decision separately from the result of a software test.

[Compare your decision with the worked example](../../solutions/ch34/exercise-4.md).

</details>

## Chapter Project

### Overview, customer context and learning goals

**Your task:** Reconcile invoices, payments and ledger entries under human control.

**Work through one case first.** Read `baseline` from left to right. One invoice differs, one has no ledger entry and one balances. `PAY-04` has no matching invoice. Keep that payment visible even though there is no invoice row to attach it to.

### Functional requirements

1. Implement `decide(fault)`. Derive results from inputs, never the case name or expected column.
2. Run each example twice. Check that the input stays unchanged and the answer stays the same.
3. Write a short note for the finance controller. After a lost confirmation, how do you tell a duplicate request from one based on changed evidence? Include a safe next step and who will take it.

### Non-functional requirements

Use only the supplied synthetic data. The reference uses a local SQLite database and made-up user identities. It does not connect to a bank, identity service or live ledger. Use the case ID in an error message instead of copying private records.

### Deliverables and file responsibilities

```text
labs/ch34-northwind/README.md           setup and starter command
labs/ch34-northwind/starter.py          learner implementation
labs/ch34-northwind/cases.json          scenario inputs and acceptance labels
labs/ch34-northwind/expected-output.txt exact reference transcript
labs/ch34-northwind/tests/test_ch34.py contract, replay and transcript checks
solutions/ch34/reference.py        executable reference
solutions/ch34/decision.md         owner handoff
solutions/ch34/exercise-1.md     worked exercise 1
solutions/ch34/exercise-2.md     worked exercise 2
solutions/ch34/exercise-3.md     worked exercise 3
solutions/ch34/exercise-4.md     worked exercise 4
```

### Step-by-step guide

1. Walk through `baseline`. List the inputs and the rule that determines the answer.
2. Predict `replay` before writing code. Which rule should run first if two rules apply?
3. Follow the [lab instructions](../../labs/ch34-northwind/README.md), compare results, then hand the decision to a peer without coaching them.

### Acceptance criteria

First test your own `starter.py` in Git Bash. Without `FDE_EXERCISE`, the tests run the supplied solution.

```bash
FDE_EXERCISE=34 python -m unittest discover -s labs/ch34-northwind/tests -v
```

Then compare with the reference:

```bash
python solutions/ch34/reference.py
python -m unittest discover -s labs/ch34-northwind/tests -v
```

All tests should pass. The reference prints these lines:

```text
baseline: difference,missing-ledger,balanced;unmatched:PAY-04
advisory: propose_only
denied: denied
approved: recorded
changed: stale
replay: duplicate
```

### Scoring rubric

| Area | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Problem and scope | Repeats request | Names user | Explains underlying task | Names exclusions and owner |
| Correctness and data | Hardcoded labels | Happy case | All fixtures pass | New boundary case passes |
| Reliability and security | Exposes inputs | Handles errors | Safe repeatable output | Access loss rehearsed |
| Communication and handover | No note | Generic advice | Evidence and owner | Peer reproduces recovery |

### Self-review checklist

After a lost confirmation, how do you tell a duplicate request from one based on changed evidence? Give your note to a peer and ask them to point to the evidence for their answer.

### Stretch goals

- Combine the last failure with an empty input and define a safe precedence rule.
- Add a versioned decision history and a sanitized change summary for the finance controller.

### Reference solution

[Implementation](../../solutions/ch34/reference.py) · [Handoff](../../solutions/ch34/decision.md)

## Recap

- Limit the slice to read-only comparison.
- Compare the complete payment group before classifying differences.
- Inspect the durable key and revalidate evidence before a retry.
- Keep deterministic comparison available without the advisory feature.
- Retain the reviewed case and version.
- Rehearse recovery with the finance controller.

## Self-check Quiz

1. What is the smallest useful delivery?
2. What invalidates a batch?
3. How should stale decisions behave?
4. What if `replay` occurs?
5. Who can resolve a disputed decision?

<details><summary>Answers</summary>

1. Start with a read-only list of differences. Link each row to the records a reviewer needs and mark missing evidence.
2. Stop if a row cannot be read or a ledger code could mean two things. A missing ledger entry can instead be reported for review.
3. If the evidence changed, show the new difference and ask for fresh approval. Replaying a saved decision should never create another entry.
4. Expect `duplicate`. Reproduce with the matching case before changing policy.
5. The finance controller, after reviewing the case evidence and remaining assumptions.

</details>

## Further reading

[Course evidence and scope](../../SOURCES.md#field-labs)
