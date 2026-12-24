# Chapter 5: Running an Engagement

## Title and Overview

**When is a pilot ready to grow?**

A pilot is a limited trial with the people who would use the work, plus a safe way to stop. A successful demonstration still leaves questions about support, access and everyday use.

- **Try this:** Follow one task from the first customer conversation to the point where a customer operator runs it alone.
- **What success looks like:** You can recommend continuing, changing or pausing the trial and explain why.

The examples use a fictional customer. Use only the synthetic course data for practice.

## Learning Objectives

After this chapter you can:

- Describe the decision and responsible roles at each stage of an engagement.
- Set a cadence around decisions and surface blocked work early.
- Design a pilot with a safe fallback and independently owned release gates.
- Plan for onsite and remote work within customer access rules.
- Decide whether field learning belongs in configuration, an adapter, or a product proposal.

## Concept 1: Manage the lifecycle and the pilot

Before the sale, write down what you think is going wrong. At kickoff, agree who will check it. During the pilot, let a small group try the change. Before going live, make sure someone can support it and undo it. Repeat those checks for each new team.

**Diagram: A failed gate sends the team back to the approved scope.**

```text
Pre-sale -> discovery -> bounded pilot -> production -> expansion
                            |                |
                         hold gate       hold release
                            v                v
                       synthetic work   approved workflow
```

**Monday at the customer (fictional composite):** A demo earns sponsor interest, and a seller describes a wider rollout.

- **Tempting wrong move:** put a release date in the status update.
- **Better move:** preserve the sponsor's intent, document the unapproved data path and unknown support owner, and propose a synthetic rehearsal. Reviewed pilot evidence and an authorized release decision could change the recommendation.

### Tradeoffs

| Approach | Choose when | Cost of choosing incorrectly |
|---|---|---|
| Discovery rehearsal | Outcome or permissions remain uncertain | Limited evidence about the daily workflow |
| Bounded pilot | Participants, access, acceptance, and rollback are agreed | Unplanned support burden if the audience grows |
| Expansion review | The original pilot has evidence and the new group has an owner | Misapplied results if workflows differ |

**Failure walkthrough:** Users start relying on a pilot queue after a demo. The old queue stops receiving exceptions while support has no incident contact. Separate pilot output from the approved workflow, notify the operator, and restore the existing route. Prevent recurrence by naming the allowed audience, authoritative workflow, stop signal, and fallback in the pilot agreement.

> **Common misconceptions:** A sponsor's priority decision covers business urgency. Data access and release may have separate approvers.

**Checkable artifact:** Run `python labs/ch05-engagement/check.py solutions/ch05/project/gates.json` to check the recorded transition decision.

<details>
<summary>Interview questions and model answers — lifecycle</summary>

1. **A seller promised a date. How do you respond?** Confirm what was communicated and by whom, explain the gates and available evidence, and align the next update with the account and customer decision owners.
2. **What makes a pilot useful?** It tests a decision on a bounded workflow and provides evidence the named reviewer can interpret, with a fallback if the test fails.
3. **What makes expansion a new decision?** The participants, risks, permissions, and operating capacity may change; validate each before widening the boundary.

</details>

### Exercise 1: Respond to a premature rollout request

**Medium.** The sponsor wants to add a second team after a synthetic demo. Write a reply that acknowledges the desired outcome, identifies the evidence and approval gaps, and offers safe work. A good reply tells the sponsor who can unblock the request. **Hint:** distinguish the two teams' workflow owners. [Model answer](../../solutions/ch05/exercise-expansion.md).

## Concept 2: Set cadence, ownership, and work boundaries

**Think about this:** Which decision is waiting, and who can make it?

Set a regular meeting for the work, a separate time to make decisions and a way to raise urgent risks. Show the customer how to repeat the work. If only you can fix a problem, the handoff is not ready. Written steps and a practice recovery help whether the team works in one place or remotely.

**Diagram: Choose the forum according to what must happen next.**

```text
New evidence -> working sync -> action and next check
Authority gap -> decision checkpoint -> approve, hold, or decline
Immediate integrity risk -> escalation -> contain and notify
```

**Monday at the customer (fictional composite):** A customer invites the FDE onsite and offers to forward an export to a personal email address. It would be quick to accept. Use the approved workspace and access request, confirm visitor and recording rules, and document decisions for remote participants. A security-approved route and confirmed retention policy can allow sample handling later.

### Tradeoffs

| Approach | Choose when | Cost of choosing incorrectly |
|---|---|---|
| Written update | Participants need a shared record or work asynchronously | A hard decision can stall without a deadline |
| Live decision review | Options or authority need joint clarification | People outside the meeting may miss the decision |
| Paired operator rehearsal | A customer owner needs to repeat a procedure | Hands-on work requires approved access and supervision |

**Failure walkthrough:** The FDE's access expires and nobody can produce a status update or rerun fixture review. The access register and run record reveal a single operator. Ask the customer owner to run the approved path, recover from documented evidence, and record which steps fail. Prevent recurrence by naming a backup, documenting role-specific access, and asking the backup to demonstrate recovery.

> **Common misconceptions:** Being onsite does not change the authorization boundary. A reply in a meeting chat only closes a gate if the right owner makes a clear decision and the record is retained.

**Checkable artifact:** Use the cadence and escalation sections of the [reference brief](../../solutions/ch05/project/brief.md) as a review list. For each forum, identify its purpose, owner, trigger, and resulting record.

<details>
<summary>Interview questions and model answers — cadence and ownership</summary>

1. **When do you escalate outside the usual cadence?** When integrity, safety, or decision lead time is at risk; share containment, impact, and the next required decision.
2. **How do you work when access is delayed?** Request specific least-privilege access through the customer process and continue with approved fixtures or sanitized evidence.
3. **How do you know the handoff is working?** A named customer operator and backup can find the evidence and execute recovery without relying on the FDE's account or memory.

</details>

## Concept 3: Turn field learning into product feedback

**Think about this:** Would the same change help another team with a different file format?

When you tell the product team about a customer problem, include an invented or approved, cleaned example, the effect on the user, the current workaround and evidence that the problem happens again. Keep customer-specific rules in a small connector that translates that customer’s data into the shared format. If a temporary fix should go away later, say when.

**Diagram: Local evidence informs a choice about where the behavior belongs.**

```text
Field problem -> evidence and workaround -> product review
                                               |
                              configuration / adapter / core proposal
```

**Monday at the customer (fictional composite):** Ledgerly uses a custom status field to route exceptions. Hard-coding the field in a shared matcher would speed up this demo. Keep the mapping in the Ledgerly adapter and document the generic routing need. Independent examples of the same configurable behavior and a stable contract would make a product proposal stronger.

### Tradeoffs

| Placement | Choose when | Cost of choosing incorrectly |
|---|---|---|
| Configuration | Contract is common with small declared variations | Too many options can make behavior hard to understand |
| Adapter | Rules translate one customer interface into a stable core contract | Permanent maintenance if the adapter has no owner |
| Core product | Evidence supports a widely applicable behavior and stable semantics | Customer-specific behavior can leak into every deployment |

**Failure walkthrough:** A patch for one customer changes another customer's routing. Reproduce with separate synthetic fixtures to locate the shared behavior, restore the prior contract, and isolate the mapping in the adapter. Prevent recurrence with contract examples and an owner for approved exceptions.

> **Common misconceptions:** Frequency is one product signal. Consequence, fit, maintenance, and alternatives also matter.

**Checkable artifact:** Review the [product feedback in the reference brief](../../solutions/ch05/project/brief.md#product-feedback) for a problem, evidence, workaround, ownership, and revisit condition.

<details>
<summary>Interview questions and model answers — product feedback</summary>

1. **When do you keep a customer rule in an adapter?** When it translates local semantics and the shared model can express the resulting intent cleanly.
2. **What makes field feedback actionable?** A workflow and consequence, sanitized evidence, alternatives, and an explicit product decision.
3. **How do you avoid a permanent fork?** Own the workaround, test its boundary, record the revisit condition, and review whether it is still needed when the product changes.

</details>

## Mid-chapter Exercises

### Exercise 2: Decide where a custom mapping belongs

**Medium.** One customer requests a custom exception label and another requests control over who receives exceptions. Write a proposal that separates the two needs, identifies the local workaround, and names the evidence needed to productize shared behavior. A good answer preserves existing routing guarantees. **Hint:** ask which change affects visibility. [Model answer](../../solutions/ch05/exercise-product.md).

## Chapter Project: Ledgerly engagement checkpoint

### Overview and learning goals

Write a checkpoint brief and gate record that another FDE can use to keep the approved scope in effect during an ownership gap.

### Customer context

The fictional Ledgerly sponsor wants a customer-data pilot after the synthetic review. The access path, finance reviewer, and operator recovery role are unconfirmed. The scheduled sponsor review is approaching. Existing manual review remains authoritative.

### Functional requirements

1. Record the current decision and each access, acceptance, and recovery gate with a responsible role, evidence needed, and status.
2. Define the safe work, the escalation path, and what evidence would justify a new decision.
3. Explain a local workaround and submit the generic need as product feedback.

### Non-functional requirements

Use local synthetic data; perform no network access or writes to customer systems. The checker can run offline and returns a failing exit status for inconsistent decisions. The brief must enable recovery when the author is unavailable and retain the evidence required for a later decision.

### Deliverables and exact file tree

```text
project/
  brief.md
  gates.json
```

`brief.md` owns the narrative, cadence, and rollback record. `gates.json` owns the structural decision and gate evidence descriptions. Neither file may include real identities, credentials, or an implied approval.

### Step-by-step guide

1. Compare the request with the existing scope.
2. Identify the role authorized to close each gate and the evidence needed.
3. Record a hold if any gate is open and define what work remains in bounds.
4. Explain who restores the existing workflow and how they confirm restoration.
5. Review product feedback separately from the pilot approval decision.

### Acceptance criteria

```bash
python labs/ch05-engagement/check.py solutions/ch05/project/gates.json
python -m unittest discover -s labs/ch05-engagement/tests -v
```

Expect `Engagement gate check passed: hold`. Tests must reject advancement with an open gate and an ownerless gate. Review the brief for feasible actions and consistent authority.

### Scoring rubric

| Skill | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Scope and correctness | No decision | Hold without reason | Hold maps to open gates | Evidence and alternate paths are explicit |
| Data, security, and reliability | Uses unapproved path | Boundary without stop signal | Synthetic scope and fallback | Recovery evidence and backup named |
| Communication and handover | No owner | Some actions are unowned | Owners and escalation recorded | Another operator can demonstrate recovery |

### Self-review checklist

- How do you handle a late or empty input during the rehearsal?
- Who handles a failure at 3 a.m., and what can they safely do after losing access?
- Which approver reviews data movement, and who confirms rollback?
- Which customer role owns the existing workflow while the pilot is held?

### Stretch goals

1. Add an explicit sunset decision for the adapter workaround.
2. Write a second checkpoint for a new site with a different operator and approval path.

### Reference solution

See [the model brief](../../solutions/ch05/project/brief.md) and [gate record](../../solutions/ch05/project/gates.json).

## Recap

- Qualify pre-sale hypotheses and confirm decision rights at kickoff.
- Treat each new pilot and expansion as a bounded decision.
- Match communication cadence to the action and consequence.
- Rehearse recovery with a named customer operator and backup.
- Route recurring field needs to product with evidence and a maintained workaround.

## Self-check Quiz

1. Does sponsor interest permit using a customer export?
2. Which work can proceed when the customer-data gate is open?
3. What should happen if nobody can restore the approved workflow?
4. What makes a workaround eligible for removal?
5. An adapter update changes another site’s output. Which evidence helps contain the failure?

<details>
<summary>Show quiz answers</summary>

1. The authorized data and security roles still need to approve the exact path.
2. Run the approved synthetic rehearsal and prepare the evidence and access request.
3. Hold the release and rehearse recovery with a named owner and authorized backup.
4. The shared feature covers the verified use case, a migration is tested, and an owner approves removal.
5. Compare the prior contract and synthetic cases for each site, restore the approved version, and isolate the customer mapping.

</details>

## Further reading

- [Course sources and claim discipline](../../SOURCES.md).
- [Product feedback template](../../templates/product-feedback.md).
