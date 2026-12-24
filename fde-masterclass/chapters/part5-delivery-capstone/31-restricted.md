# Chapter 31: Case Study: Restricted-Network Bank-Like Deployment

## Title and Overview

**Can the customer install the release in a room with no internet access?**

The staging machine already has files the customer machine might lack. An offline test starts with an empty folder and a list of exactly what should be there.

- **Try this:** Compare the copied files with an approved list. Then check who can read the queue after signing in.
- **What success looks like:** You can separate a packaging problem from an access problem and explain when to restore the previous release.

**Fictional customer:** Granite Cooperative asks, “Install our pilot in the sealed zone.”

## Learning Objectives

After this chapter you can:

- Check an offline copy against a trusted inventory.
- Explain why signing in may still leave a queue inaccessible.
- Test one real task before reopening a service.
- Reproduce the `queue` outcome and explain its consequences.

**[Read the complete engagement in order](../../labs/ch31-restricted/engagement.md)**. Stop before the complication, write your response and compare it with the operator decision.

### Offline bundle and manifest

Here, a *manifest* is an approved list of files and their fingerprints, called hashes. Copy the files to an empty folder and compare them with a trusted copy of the list. A mismatch shows that a file differs. A match does not prove who approved the list, so get it through a separate trusted channel.

**Figure 31.1 — Offline bundle and manifest: decision path**

```text
staging -> transfer review -> clean install -> inventory
```

#### Monday at the customer — fictional composite

The application starts on staging but requires a missing dependency inside the zone.

- **Tempting wrong move:** reuse a warm installation.
- **What to check first:** Compare the clean folder with the reviewed list of files and versions.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** a failed change window.
- **What to do now:** Rebuild in a clean directory and inventory every dependency.
- **When to reconsider:** a disconnected install and rollback both succeed.

<details><summary>Common misconceptions and interview practice: What should travel separately?</summary>

Get the approved file list through a trusted channel independent of the copy you are checking. A matching file and list alone do not prove approval.

[Compare your decision with the worked example](../../solutions/ch31/exercise-1.md).

</details>

## Mid-chapter Exercises

1. [Offline bundle and manifest](../../exercises/ch31/1.md) · [Model answer](../../solutions/ch31/exercise-1.md)
2. [SSO and role mapping](../../exercises/ch31/2.md) · [Model answer](../../solutions/ch31/exercise-2.md)
3. [Rollback in a restricted window](../../exercises/ch31/3.md) · [Model answer](../../solutions/ch31/exercise-3.md)

### SSO and role mapping

With single sign-on (SSO), the customer’s identity service handles sign-in. The application then maps approved group information to its own roles. The lab uses made-up sign-in results. A real application must check the identity response with a maintained security library.

**Figure 31.2 — SSO and role mapping: decision path**

```text
identity service -> validated identity -> role map -> access
```

#### Monday at the customer — fictional composite

A signed-in user lacks the operations group.

- **Tempting wrong move:** assign a default operator role.
- **What to check first:** Compare the user’s confirmed group membership with the group required for queue access.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** unintended privilege.
- **What to do now:** Deny the operation and route group mapping to the identity team.
- **When to reconsider:** the identity owner confirms correct membership.

<details><summary>Common misconceptions and interview practice: What does sign-in establish?</summary>

Sign-in establishes identity. The queue checks whether that identity belongs to `granite-readers` in the lab.

[Compare your decision with the worked example](../../solutions/ch31/exercise-2.md).

</details>

### Rollback in a restricted window

Keep the last approved software package, matching settings and a restorable data copy inside the restricted network. Before approval, check that an operator can read a known item and that an unauthorized action is denied.

**Figure 31.3 — Rollback in a restricted window: decision path**

```text
install -> smoke checks -> release or restore
```

#### Monday at the customer — fictional composite

The new release passes health but cannot read the queue.

- **Tempting wrong move:** approve on process health alone.
- **What to check first:** Ask the operator to read one known queue item after starting the service.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** unusable service after the window.
- **What to do now:** Restore the previous compatible package and verify a known job.
- **When to reconsider:** the change manager accepts a repeated functional drill.

<details><summary>Common misconceptions and interview practice: Who can authorize reopening?</summary>

Have the service owner verify the result and the local change authority approve reopening. A running process is only the first check.

[Compare your decision with the worked example](../../solutions/ch31/exercise-3.md).

</details>

## Chapter Project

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

### Overview, customer context and learning goals

**Your task:** Prove offline reproducibility and scoped operator access.

**Work through one case first.** In `offline`, the program copies two tiny files into a temporary directory and compares them with expected contents. The sign-in, group list and queue result are supplied inputs. A real installation still needs a disconnected machine and a real operator.

### Functional requirements

1. Implement `decide(bundle, authenticated, groups, smoke=True)`. Derive results from inputs, never the case name or expected column.
2. Run each example twice. Check that the input stays unchanged and the answer stays the same.
3. Write a short note for the change manager. Can you distinguish a missing file from a file whose contents changed? Include a safe next step and who will take it.

### Non-functional requirements

Use only the supplied sample files and sign-in values. The exercise copies files in a temporary folder; it does not install an application or contact an identity service. Use the case ID in an error message instead of copying private records.

### Deliverables and file responsibilities

```text
labs/ch31-restricted/README.md           setup and starter command
labs/ch31-restricted/starter.py          learner implementation
labs/ch31-restricted/cases.json          scenario inputs and acceptance labels
labs/ch31-restricted/expected-output.txt exact reference transcript
labs/ch31-restricted/tests/test_ch31.py contract, replay and transcript checks
solutions/ch31/reference.py        executable reference
solutions/ch31/decision.md         owner handoff
solutions/ch31/exercise-1.md     worked exercise 1
solutions/ch31/exercise-2.md     worked exercise 2
solutions/ch31/exercise-3.md     worked exercise 3
```

### Step-by-step guide

1. Walk through `offline`. List the inputs and the rule that determines the answer.
2. Predict `queue` before writing code. Which rule should run first if two rules apply?
3. Follow the [lab instructions](../../labs/ch31-restricted/README.md), compare results, then hand the decision to a peer without coaching them.

### Acceptance criteria

First test your own `starter.py` in Git Bash. Without `FDE_EXERCISE`, the tests run the supplied solution.

```bash
FDE_EXERCISE=31 python -m unittest discover -s labs/ch31-restricted/tests -v
```

Then compare with the reference:

```bash
python solutions/ch31/reference.py
python -m unittest discover -s labs/ch31-restricted/tests -v
```

All tests should pass. The reference prints these lines:

```text
offline: read-only
missing: reject-inventory
drift: reject-content
unmapped: deny
queue: restore
```

### Scoring rubric

| Area | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Problem and scope | Repeats request | Names user | Explains underlying task | Names exclusions and owner |
| Correctness and data | Hardcoded labels | Happy case | All fixtures pass | New boundary case passes |
| Reliability and security | Exposes inputs | Handles errors | Safe repeatable output | Access loss rehearsed |
| Communication and handover | No note | Generic advice | Evidence and owner | Peer reproduces recovery |

### Self-review checklist

Can you distinguish a missing file from a file whose contents changed? Give your note to a peer and ask them to point to the evidence for their answer.

### Stretch goals

- Combine the last failure with an empty input and define a safe precedence rule.
- Add a versioned decision history and a sanitized change summary for the change manager.

### Reference solution

[Implementation](../../solutions/ch31/reference.py) · [Handoff](../../solutions/ch31/decision.md)

## Recap

- Rebuild in a clean directory and inventory every dependency.
- Deny the operation and route group mapping to the identity team.
- Restore the previous compatible package and verify a known job.
- Retain the reviewed case and version.
- Rehearse recovery with the change manager.

## Self-check Quiz

1. What should travel separately?
2. What does sign-in establish?
3. Who can authorize reopening?
4. What if `queue` occurs?
5. Who can resolve a disputed decision?

<details><summary>Answers</summary>

1. Get the approved file list through a trusted channel independent of the copy you are checking. A matching file and list alone do not prove approval.
2. Sign-in establishes identity. The queue checks whether that identity belongs to `granite-readers` in the lab.
3. Have the service owner verify the result and the local change authority approve reopening. A running process is only the first check.
4. Expect `restore`. Reproduce with the matching case before changing policy.
5. The change manager, after reviewing the case evidence and remaining assumptions.

</details>

## Further reading

[Course evidence and scope](../../SOURCES.md#field-labs)
