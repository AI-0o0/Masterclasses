# Case Study: Logistics Data Unification — fictional composite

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
| accept the first mapping | misattributed delivery | A depot reuses an alias after a route change. | Hold the batch and request an effective-dated crosswalk. |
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
