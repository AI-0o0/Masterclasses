# Case Study: Finance Reconciliation Workflow — fictional composite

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
