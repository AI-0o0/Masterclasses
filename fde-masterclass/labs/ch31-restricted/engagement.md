# Case Study: Restricted-Network Bank-Like Deployment — fictional composite

## Customer and context

Granite Cooperative (fictional composite). The change manager decides whether to proceed. No outbound network. A local operator controls imports and the identity team owns groups. The release must fit a booked change window.

## Stated request vs underlying need

“Install our pilot in the sealed zone.”

Prove offline reproducibility and scoped operator access.

## Discovery findings and assumptions log

Observed: the staging cache contains extra files. Assumption: the internal identity service is available during the window. The identity owner must demonstrate a permitted read and denied role.

## Scope: goals, non-goals, success metrics

Accept exact inventory, denied unmapped groups and a tested restore decision. No real bank integration, live SSO or infrastructure changes.

## Constraints (security, network, data, people, time)

No outbound network. A local operator controls imports and the identity team owns groups. The release must fit a booked change window.

## Solution design (Mermaid diagram) and alternatives rejected

**Decision flow — Restricted-Network Bank-Like Deployment**

```mermaid
flowchart LR
    B[Approved bundle] --> G[Import review]
    G --> Z[Restricted runtime]
    I[Internal SSO] --> Z
    Z --> L[Local evidence]
```

A startup download violates the zone design. A built-in shared operator would bypass the agreed identity process.

## Delivery plan (thin slices, milestones, risks and mitigations)

Stage a clean install, simulate absent roles and fail the queue check. The change manager reserves a restore window and requires a local witness.

## Data and integration decisions

The manifest is a pinned teaching fixture. Compare the complete inventory before writing known files. Keep secrets and environment-specific identity material outside the bundle.

## Failure modes in the field (table: failure, impact, detection, mitigation)

| Failure | Impact | Detection | Mitigation |
|---|---|---|---|
| reuse a warm installation | a failed change window | The application starts on staging but requires a missing dependency inside the zone. | Rebuild in a clean directory and inventory every dependency. |
| assign a default operator role | unintended privilege | A signed-in user lacks the operations group. | Deny the operation and route group mapping to the identity team. |
| approve on process health alone | unusable service after the window | The new release passes health but cannot read the queue. | Restore the previous compatible package and verify a known job. |

## Security, privacy and compliance considerations

Keep logs inside the zone; share only approved result codes. Verify identity and transfer procedures with local security. Awareness only, not legal advice. Confirm obligations with customer compliance staff.

## Pilot, rollout and adoption plan

Begin with supervised read-only access. Expand only after an independent operator restores and verifies the visible queue.

## Handover and operations

Local operations owns artifact retention and restoration. The identity team handles revocation and group drift. Keep the prior package available until acceptance.

## What went wrong (a realistic complication injected into the story) and how it was handled

The staged runtime had cached rules. The first clean import lacked them. Inventory validation rejected the package; release engineering rebuilt it and repeated the empty-directory check.

## Product feedback generated

Request a portable dependency inventory and offline preflight report with no customer-specific claims.

## Interview variant: how to present this engagement in 45 minutes

Use the [assumed timing](../../calc/case-interview.json): 10 minutes eliciting the real request, 15 drawing the boundary, 10 working through `queue` and 10 defending the handoff. Ask the interviewer: What should travel separately? Close with a decision for the change manager and evidence that would reverse it.
