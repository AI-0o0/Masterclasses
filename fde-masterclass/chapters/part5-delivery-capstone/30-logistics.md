# Chapter 30: Case Study: Logistics Data Unification

## Title and Overview

**How many loads arrived if the scanner sent the same event twice?**

Dispatch lists loads, the scanner records events and a depot register translates local names. One delivery can appear in all three places.

- **Try this:** Trace one load through the files. Check whether a repeated code describes the same load or a different one.
- **What success looks like:** You can explain why a count changed and when the reporting service should withhold it.

**Fictional customer:** Delta Haul asks, “Give us one shipment count.”

## Learning Objectives

After this chapter you can:

- Count each delivered load once.
- Recognize a code that could mean two different loads.
- Distinguish an unavailable report from a count of zero.
- Reproduce the `reused` outcome and explain its consequences.

**[Read the complete engagement in order](../../labs/ch30-logistics/engagement.md)**. Stop before the complication, write your response and compare it with the operator decision.

### Three dirty sources

Dispatch may add spaces around a load code. The scanner may send the same event again. The depot may use its own name for a load. Keep the original values beside the agreed load ID so the team can explain each count.

**Figure 30.1 — Three dirty sources: decision path**

```text
dispatch -> alias map -> scan deduplication -> delivery set
```

#### Monday at the customer — fictional composite

A space-padded load appears twice after joining scans.

- **Tempting wrong move:** count rows after the join.
- **What to check first:** Write one column for scan IDs and another for the load each scan refers to.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** inflated delivery counts.
- **What to do now:** Normalize documented whitespace and case before grouping by load.
- **When to reconsider:** a source owner demonstrates case-sensitive identifiers.

<details><summary>Common misconceptions and interview practice: What distinguishes a repeated scan from a second delivery?</summary>

A repeated event ID can be a replay. Two different events can also describe one load. Count distinct confirmed loads for this report.

[Compare your decision with the worked example](../../solutions/ch30/exercise-1.md).

</details>

## Mid-chapter Exercises

1. [Three dirty sources](../../exercises/ch30/1.md) · [Model answer](../../solutions/ch30/exercise-1.md)
2. [Identity conflicts and unknowns](../../exercises/ch30/2.md) · [Model answer](../../solutions/ch30/exercise-2.md)
3. [Reporting API contract](../../exercises/ch30/3.md) · [Model answer](../../solutions/ch30/exercise-3.md)

### Identity conflicts and unknowns

Each active depot code must point to one dispatch load. If the code could point to more than one, set those rows aside for review. Show missing loads in an exception list; do not hide them inside a total.

**Figure 30.2 — Identity conflicts and unknowns: decision path**

```text
alias -> candidate check -> quarantine or match
```

#### Monday at the customer — fictional composite

A depot reuses an alias after a route change.

- **Tempting wrong move:** accept the first mapping.
- **What to check first:** List every possible load for the alias on the date of the scan.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** misattributed delivery.
- **What to do now:** Hold the batch and request a table showing when each code applies.
- **When to reconsider:** the depot validates a non-overlapping mapping window.

<details><summary>Common misconceptions and interview practice: Can a high match rate authorize ambiguous joins?</summary>

Even one ambiguous code can credit the wrong depot. Hold it until the owner can show which mapping was valid at that time.

[Compare your decision with the worked example](../../solutions/ch30/exercise-2.md).

</details>

### Reporting API contract

Return a read-only saved report. The local exercise receives the HTTP method and user role as inputs, then returns a status and either a count or a reason. In a real service, publish a report only after checks pass, and show when it was made and which batch it used.

**Figure 30.3 — Reporting API contract: decision path**

```text
reader -> GET -> validated snapshot -> response
```

#### Monday at the customer — fictional composite

A client renders an unavailable batch as zero.

- **Tempting wrong move:** return success for incomplete data.
- **What to check first:** Compare the screen shown for a missing batch with the screen for a complete batch with no deliveries.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** false operational alerts.
- **What to do now:** Use an explicit conflict response and retain the last good report with an age label.
- **When to reconsider:** the client distinguishes unavailable from zero.

<details><summary>Common misconceptions and interview practice: Why keep a previous snapshot?</summary>

A dated report gives dispatch a fallback. Label its age so nobody reads yesterday’s count as today’s result.

[Compare your decision with the worked example](../../solutions/ch30/exercise-3.md).

</details>

## Chapter Project

## Customer and context

Delta Haul (fictional composite). The dispatch controller decides whether to proceed. The depot exports files only. The reporting desk can read totals but cannot edit dispatch IDs during shift close.

## Stated request vs underlying need

“Give us one shipment count.”

Report delivered loads once despite conflicting identifiers and repeated scans.

## Discovery findings and assumptions log

Observed: the scan journal repeats the same event on reconnect. Assumption: the load is the unit of delivery. Dispatch must compare a split-route manifest with the register before approval.

## Scope: goals, non-goals, success metrics

Count distinct delivered loads on a complete batch. Exclude driver ranking and live vehicle tracking. Replaying an event must leave the count unchanged.

## Constraints (security, network, data, people, time)

The depot exports files only. The reporting desk can read totals but cannot edit dispatch IDs during shift close.

## Solution design (Mermaid diagram) and alternatives rejected

**Decision flow — Logistics Data Unification**

```mermaid
flowchart LR
    D[Dispatch] --> M[Crosswalk]
    R[Register] --> M
    S[Scans] --> V[Validate events]
    M --> V
    V --> A[Snapshot API]
```

A direct join would multiply scans. Stage the batch and keep the API read-only. The exercise invokes the handler in process.

## Delivery plan (thin slices, milestones, risks and mitigations)

First publish a reviewed route, then replay duplicate and conflicting events. Dispatch owns the risk of late scans and keeps the manual close sheet until comparison passes.

## Data and integration decisions

GET /deliveries returns a delivered count. Empty scan files are incomplete in this contract. Event identity is stable within the batch. A contradictory event or alias blocks publication.

## Failure modes in the field (table: failure, impact, detection, mitigation)

| Failure | Impact | Detection | Mitigation |
|---|---|---|---|
| count rows after the join | inflated delivery counts | A space-padded load appears twice after joining scans. | Normalize documented whitespace and case before grouping by load. |
| accept the first mapping | misattributed delivery | A depot reuses an alias after a route change. | Hold the batch and request a table showing when each code applies. |
| return success for incomplete data | false operational alerts | A client renders an unavailable batch as zero. | Use an explicit conflict response and retain the last good report with an age label. |

## Security, privacy and compliance considerations

Keep driver details out of aggregate responses and restrict the alias journal to dispatch. Awareness only, not legal advice. Confirm obligations with customer compliance staff.

## Pilot, rollout and adoption plan

Compare a route against manual close, repeat after a delayed scan, then add depots only after the desk correctly handles conflicts.

## Handover and operations

The controller checks batch age, quarantines ambiguous aliases and requests corrected exports. Restore the prior snapshot if totals change on replay.

## What went wrong (a realistic complication injected into the story) and how it was handled

A depot reassigned x from A to B. The first export carried both. Publication froze; the controller split the export at the reassignment boundary and replayed each valid interval.

## Product feedback generated

Expose a reusable effective-date conflict report with source references. Keep depot names in configuration.

## Interview variant: how to present this engagement in 45 minutes

Use the [assumed timing](../../calc/case-interview.json): 10 minutes eliciting the real request, 15 drawing the boundary, 10 working through `reused` and 10 defending the handoff. Ask the interviewer: What distinguishes a repeated scan from a second delivery? Close with a decision for the dispatch controller and evidence that would reverse it.

### Overview, customer context and learning goals

**Your task:** Report delivered loads once despite conflicting identifiers and repeated scans.

**Work through one case first.** In `repeat`, the register says `x` means load A. Events 1, 1 and 2 all point to `x`. That gives three rows, two distinct events and one delivered load. The lab returns a string describing a response; it does not start a web server.

### Functional requirements

1. Implement `decide(dispatch, scans, register, role="reader", method="GET")`. Derive results from inputs, never the case name or expected column.
2. Run each example twice. Check that the input stays unchanged and the answer stays the same.
3. Write a short note for the dispatch controller. If A and a were different loads, which part of the matching rule would need to change? Include a safe next step and who will take it.

### Non-functional requirements

Use only the supplied sample data. The exercise makes no network calls and has no retry loop. Use the case ID in an error message instead of copying private records.

### Deliverables and file responsibilities

```text
labs/ch30-logistics/README.md           setup and starter command
labs/ch30-logistics/starter.py          learner implementation
labs/ch30-logistics/cases.json          scenario inputs and acceptance labels
labs/ch30-logistics/expected-output.txt exact reference transcript
labs/ch30-logistics/tests/test_ch30.py contract, replay and transcript checks
solutions/ch30/reference.py        executable reference
solutions/ch30/decision.md         owner handoff
solutions/ch30/exercise-1.md     worked exercise 1
solutions/ch30/exercise-2.md     worked exercise 2
solutions/ch30/exercise-3.md     worked exercise 3
```

### Step-by-step guide

1. Walk through `repeat`. List the inputs and the rule that determines the answer.
2. Predict `reused` before writing code. Which rule should run first if two rules apply?
3. Follow the [lab instructions](../../labs/ch30-logistics/README.md), compare results, then hand the decision to a peer without coaching them.

### Acceptance criteria

First test your own `starter.py` in Git Bash. Without `FDE_EXERCISE`, the tests run the supplied solution.

```bash
FDE_EXERCISE=30 python -m unittest discover -s labs/ch30-logistics/tests -v
```

Then compare with the reference:

```bash
python solutions/ch30/reference.py
python -m unittest discover -s labs/ch30-logistics/tests -v
```

All tests should pass. The reference prints these lines:

```text
repeat: 200 delivered=1
write: 405 read-only
unknown: 409 scan
reused: 409 alias
```

### Scoring rubric

| Area | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Problem and scope | Repeats request | Names user | Explains underlying task | Names exclusions and owner |
| Correctness and data | Hardcoded labels | Happy case | All fixtures pass | New boundary case passes |
| Reliability and security | Exposes inputs | Handles errors | Safe repeatable output | Access loss rehearsed |
| Communication and handover | No note | Generic advice | Evidence and owner | Peer reproduces recovery |

### Self-review checklist

If A and a were different loads, which part of the matching rule would need to change? Give your note to a peer and ask them to point to the evidence for their answer.

### Stretch goals

- Combine the last failure with an empty input and define a safe precedence rule.
- Add a versioned decision history and a sanitized change summary for the dispatch controller.

### Reference solution

[Implementation](../../solutions/ch30/reference.py) · [Handoff](../../solutions/ch30/decision.md)

## Recap

- Normalize documented whitespace and case before grouping by load.
- Hold the batch and request a table showing when each code applies.
- Use an explicit conflict response and retain the last good report with an age label.
- Retain the reviewed case and version.
- Rehearse recovery with the dispatch controller.

## Self-check Quiz

1. What distinguishes a repeated scan from a second delivery?
2. Can a high match rate authorize ambiguous joins?
3. Why keep a previous snapshot?
4. What if `reused` occurs?
5. Who can resolve a disputed decision?

<details><summary>Answers</summary>

1. A repeated event ID can be a replay. Two different events can also describe one load. Count distinct confirmed loads for this report.
2. Even one ambiguous code can credit the wrong depot. Hold it until the owner can show which mapping was valid at that time.
3. A dated report gives dispatch a fallback. Label its age so nobody reads yesterday’s count as today’s result.
4. Expect `409 alias`. Reproduce with the matching case before changing policy.
5. The dispatch controller, after reviewing the case evidence and remaining assumptions.

</details>

## Further reading

[Course evidence and scope](../../SOURCES.md#field-labs)
