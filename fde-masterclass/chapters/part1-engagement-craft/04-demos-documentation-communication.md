# Chapter 4: Demos, Documentation and Communication — Make Evidence Usable

## Title and Overview

**What decision should a demo help someone make?**

A finance sponsor has time to see one example. Show the payment that needs a human decision, then explain exactly what the software did with it.

- **Try this:** Start with the old process, show the result and ask the sponsor to choose the next step.
- **What success looks like:** Someone who missed the meeting can read your note and tell who agreed to do what.

The examples use a fictional customer. Use only the synthetic course data for practice.

## Learning Objectives

After this chapter you can:

- Design a demo around a customer decision, with an explicit boundary and evidence trail.
- Produce concise executive and operator updates that distinguish facts, assumptions, risks, and requests.
- Record meeting decisions, owners, due dates, and unresolved questions so work can continue asynchronously.
- Write technical notes that let another engineer reproduce a result and understand its limitations.
- Communicate a delivery risk early with options, impact, and a safe next step.

## Concept 1: Design a demo around a decision

### Mental model

Finish this sentence before opening the demo: “After seeing this, I want the analyst to decide whether …” Now choose one payment that helps them decide. Show the original record, what changed and what still needs their judgment.

**Diagram 4.1 — A useful demo connects a question to evidence and a recorded decision.**

```mermaid
flowchart LR
    Q[Decision question] --> S[Safe scenario and sample]
    S --> R[Observable result]
    R --> L[Limits and failure behavior]
    L --> F[Focused feedback]
    F --> D[Decision, owner, and date]
```

#### Monday at the customer — fictional composite

Ledgerly’s finance sponsor wants a quick demonstration of a reconciliation queue.

- **Tempting wrong move:** show only clean matches from a hand-selected fixture and describe the flow as automated reconciliation.
- **Professional move:** state that the demo uses generated fixtures, show one candidate and one exception, explain that outputs are proposals, and ask the reviewer whether the reason labels support a decision.
- **Evidence that changes the choice:** an approved representative sample and reviewer-agreed labels can support a broader pilot; they still do not authorize posting or production access.

### Tradeoffs

| Demo approach | Choose it when | Cost if wrong |
|---|---|---|
| Scripted happy path plus one failure | The audience needs a focused decision and time is short | May hide variation if the sample is unrepresentative |
| Exploratory walkthrough | The workflow or terminology is still being discovered | Can become unfocused without a question and timebox |
| Recorded demo | Attendees cannot join or a repeatable reference is useful | Questions and context can be lost; label version and limits |

### Failure walkthrough

- **What you notice:** attendees leave believing an unapproved behavior is ready.
- **What to check:** demo language implies production readiness, data origin is unstated, and no acceptance decision is recorded.
- **Possible cause:** the presenter optimized for polish rather than decision evidence.
- **How to recover:** send a correction with the actual boundary, evidence, open questions, and decision owner; update the artifact.
- **How to prevent a repeat:** rehearse claims against the demonstrated path and put the environment/data boundary on the opening slide or note. If audience feedback reveals a different decision, revise the demo question before adding features.

> **Common misconceptions**
>
> - A demo is not acceptance unless agreed acceptance criteria and an authorized owner are present.
> - A failure path is useful evidence when it is safe, reproducible, and clearly labeled.
> - A recorded demo needs version, date, and data provenance because it can outlive the implementation.

**Checkable artifact:** the demo brief in `solutions/ch04/demo-brief.md` states audience, question, data boundary, sequence, limitations, and requested decision.

<details>
<summary>Interview questions and model answers — demos</summary>

1. **How do you keep a demo from becoming an accidental promise?** State environment, data, scope, limitations, and the exact decision sought; separate observed behavior from future capability.
2. **What do you show when the happy path works but failures are unknown?** Demonstrate only verified behavior, identify the unknown failure cases, and make them explicit follow-up acceptance work.
3. **The sponsor wants a polished executive demo while operators need details. What do you do?** Keep one evidence base and prepare an outcome-focused narrative plus an operator appendix with inputs, failure behavior, and reproduction steps.

</details>

### Exercise 1: Rewrite a demo claim

Draft claim: “The system now reconciles invoices automatically.” The only evidence is a local synthetic fixture with two proposed matches.

- **Requirements:** write a truthful one-sentence demo caption, identify two limitations, and ask one decision question.
- **What a good answer contains:** fixture provenance, proposal language, no production or coverage claim, and a specific reviewer response.
- **Hint:** say what was observed and name the environment.
- **Difficulty:** Easy.
- **Model answer:** [Demo claim exercise](../../solutions/ch04/exercise-demo.md).

## Concept 2: Write updates for the reader’s decision

### Mental model

**Think about this:** What does this reader need to decide today?

Put the current state and evidence first in an update. Then say what it affects, who owns the next step and when it is due. A sponsor needs the consequence and choice. An operator needs the conditions, checks and recovery steps. Keep both updates consistent.

**Diagram 4.2 — Use one evidence base to create role-appropriate messages.**

```mermaid
flowchart TD
    E[Observed evidence] --> F[Impact and confidence]
    F --> X[Decision or action needed]
    X --> A[Executive summary]
    X --> O[Operator detail]
    A --> R[Owner and due date]
    O --> R
```

#### Monday at the customer — fictional composite

The synthetic batch has one malformed row and the finance reviewer is not assigned.

- **Tempting wrong move:** send “mostly green, working on it” to avoid raising concern.
- **Professional move:** state that the local fixture run detected and quarantined one malformed row, that no customer data was used, and that customer-specific acceptance is blocked until an authorized reviewer is assigned. Ask the sponsor to assign that role by an agreed date.
- **Evidence that changes the choice:** a validated source contract may change the technical risk; a named reviewer changes the acceptance gate, not the data boundary.

### Tradeoffs

| Update style | Choose it when | Cost if wrong |
|---|---|---|
| Short executive update | A sponsor must decide or unblock work | Too little evidence can sound like unsupported reassurance |
| Detailed operator note | Someone must reproduce, monitor, or recover a run | Excess detail can bury the needed decision |
| Shared status with linked appendix | Both audiences need the same facts at different depth | Broken links or stale appendices fragment the record |

### Failure walkthrough

- **What you notice:** the sponsor is surprised by a missed gate even though engineers discussed it.
- **What to check:** update contains activity but no impact, owner, decision request, or due date.
- **Possible cause:** progress reporting was mistaken for decision communication.
- **How to recover:** issue a corrected status with verified facts, consequence, options, recommendation, and owner.
- **How to prevent a repeat:** review each update for “what changed, why it matters, who acts, by when.” If the risk is unresolved, keep it visible rather than changing its color to improve optics.

> **Common misconceptions**
>
> - Concision means removing background that changes the decision, not removing uncertainty.
> - A green status is a claim that needs evidence and a defined reporting scope.
> - Audience adaptation changes emphasis and detail; it does not change the facts.

**Checkable artifact:** `solutions/ch04/status-update.md` includes status, evidence, decisions, owners, due dates, and risks.

<details>
<summary>Interview questions and model answers — status communication</summary>

1. **How do you report a blocker without sounding alarmist?** State the evidence, consequence, confidence, owner, due date, and available options in neutral language.
2. **What belongs in an executive update?** Outcome, current state, material change, customer impact, decision needed, accountable owner, and timing; link technical detail separately.
3. **Can technical and executive updates use different status colors?** They should use the same defined status and evidence; explain differences in scope rather than silently changing the signal.

</details>

### Exercise 2: Make a blocker actionable

Rewrite “Waiting on security” as a status entry that identifies the exact decision, role owner, consequence, safe work while waiting, and requested due date.

- **What a good answer contains:** neutral language, no assumption that approval is guaranteed, and an alternative that respects controls.
- **Hint:** name the specific data flow or permission under review.
- **Difficulty:** Medium.
- **Model answer:** [Blocker update exercise](../../solutions/ch04/exercise-update.md).

## Concept 3: Capture decisions and produce reproducible technical notes

### Mental model

**Think about this:** Could another engineer repeat your result from the note alone?

Meeting notes do not need every spoken word. Keep the decisions, reasons, other options, owners, dates and open questions. For a technical procedure, also record the software version, computer setup, commands, output and recovery steps. Mark what you observed and what you recommend as separate things.

**Diagram 4.3 — Convert conversation into traceable work.**

```mermaid
flowchart LR
    C[Conversation and evidence] --> D[Decision or open question]
    D --> O[Owner and due date]
    O --> A[Action or gate]
    A --> V[Verification artifact]
    V --> C
```

#### Monday at the customer — fictional composite

After a review, attendees agree that candidate explanations need source-row references, while the correction process remains unresolved.

- **Tempting wrong move:** write “team aligned on matching” and leave the correction rule implicit.
- **Professional move:** record the exact agreed output requirement, who accepted it, the unresolved correction question and owner, and the evidence that will close it.
- **Evidence that changes the choice:** an approved correction contract may resolve the question; a conflict between owner accounts should remain open with a verification action.

### Tradeoffs

| Record | Choose it when | Cost if wrong |
|---|---|---|
| Decision log | A choice changes scope, risk, or direction | Missing rationale makes later review difficult |
| Meeting action list | Several people owe follow-up work | Vague ownership leaves actions unclaimed |
| Technical run note | Another person must reproduce or recover behavior | Missing environment/version details make results misleading |

### Failure walkthrough

- **What you notice:** a later operator repeats a failed command or treats a proposal as an accepted decision.
- **What to check:** notes omit version, command, output, or decision state.
- **Possible cause:** informal memory was treated as a record.
- **How to recover:** reconstruct from available logs, mark uncertainty, and request owner confirmation.
- **How to prevent a repeat:** label each item `decision`, `action`, `open question`, or `observation`; include date, owner, and evidence. If evidence cannot be reconstructed, say so rather than backfilling an invented result.

> **Common misconceptions**
>
> - A meeting attendee is not automatically the decision owner.
> - A command copied into documentation is not verified unless it was actually run in the stated environment.
> - Recording a decision does not remove the need to revisit it when its assumptions change.

**Checkable artifact:** `solutions/ch04/decision-notes.md` records decisions, actions, open questions, owners, dates, and evidence.

<details>
<summary>Interview questions and model answers — records</summary>

1. **What is the minimum useful decision record?** Decision, date, authorized owner, rationale/evidence, alternatives considered, consequences, and revisit trigger.
2. **How do you document a command that failed?** Preserve the exact command and sanitized error, state environment/version, impact, recovery, and whether the result is reproduced.
3. **How do you handle disagreement in notes?** Record the differing claims with attribution, mark the decision open, and assign an evidence-gathering owner and date.

</details>

### Exercise 3: Turn notes into an action record

Raw note: “Maybe use the new export. Alex will check. Fix before review.” Convert it into a decision/action/open-question record without inventing what was agreed.

- **What a good answer contains:** explicit ambiguity, owner role clarification, evidence request, and due date to be agreed.
- **Hint:** distinguish “will check” from a decision to adopt the export.
- **Difficulty:** Medium.
- **Model answer:** [Decision-record exercise](../../solutions/ch04/exercise-record.md).

## Concept 4: Communicate bad news early with choices

### Mental model

**Think about this:** If a file misses the cutoff, what can still be delivered safely?

When something goes wrong, say what you confirmed, what it affects, what remains safe and what is still unknown. Give the decision owner clear options and a deadline. Explain which option you recommend and why. Raise serious risks promptly without blaming people.

**Diagram 4.4 — Surface a delivery risk while there is still room to choose.**

```mermaid
flowchart TD
    I[Verified issue] --> C[Consequence and confidence]
    C --> S[Safe work and unknowns]
    S --> O[Options and recommendation]
    O --> D[Decision owner and due date]
    D --> U[Update plan and record]
```

#### Monday at the customer — fictional composite

An approved review window is tomorrow, but the source owner has not confirmed whether a file is complete.

- **Tempting wrong move:** silently use the file and hope the discrepancy is small, or wait until the review to mention it.
- **Professional move:** state that completeness is unconfirmed, exclude the file from any acceptance claim, continue local validation with synthetic fixtures, and ask the source owner whether to defer or use a confirmed sample by a named checkpoint.
- **Evidence that changes the choice:** a source-owner completion signal and validated row counts can support the review; missing confirmation keeps the gate closed.

### Tradeoffs

| Response | Choose it when | Cost if wrong |
|---|---|---|
| Immediate escalation | Safety, data integrity, or irreversible action is at risk | Over-escalating low-impact issues can reduce signal |
| Timeboxed investigation | Impact is bounded and safe work can continue | Delay is harmful if the issue is more consequential than believed |
| Defer the affected scope | Evidence or authority is missing | Schedule or outcome changes must be communicated explicitly |

### Failure walkthrough

- **What you notice:** a small uncertainty becomes a late delivery surprise.
- **What to check:** risk was known internally but absent from customer updates.
- **Possible cause:** the team waited for certainty or feared a difficult conversation.
- **How to recover:** disclose the verified facts, correct any earlier overstatement, and offer bounded options.
- **How to prevent a repeat:** define escalation triggers and update cadence in advance. If new evidence reduces impact, update the status with that evidence rather than leaving an outdated alarm in place.

> **Common misconceptions**
>
> - Early communication does not require a complete diagnosis; label what is known and unknown.
> - Neutral language can name accountability without assigning blame.
> - An option is only useful if its consequence, owner, and decision deadline are clear.

**Checkable artifact:** the status update includes a material risk, mitigation owner, decision request, and next checkpoint.

<details>
<summary>Interview questions and model answers — bad news</summary>

1. **When do you communicate a risk before its cause is known?** When its plausible consequence or decision lead time matters; share observed facts, uncertainty, safe containment, and next update time.
2. **How do you avoid blame while preserving accountability?** Describe the process condition and evidence, identify the role that owns the next action, and avoid attributing intent.
3. **What if a sponsor rejects the recommended option?** Confirm the authorized choice and tradeoff in writing, update the plan and risk record, and maintain any non-negotiable safety boundary.

</details>

## Mid-chapter Exercises

### Exercise 4: Draft an early risk message

A dependency is unresolved and could affect the planned review. Write a concise message with evidence, impact, options, recommendation, owner, and next update time.

- **What a good answer contains:** no invented cause or certainty; one actionable decision request.
- **Hint:** distinguish remaining engineering effort from waiting on a customer decision.
- **Difficulty:** Hard.
- **Model answer:** [Early risk message](../../solutions/ch04/exercise-risk.md).

## Chapter Project: Customer Communication Packet

### Overview and learning goals

Create a short demo brief, decision record, and status update for the fictional Ledgerly read-only slice. Demonstrate truthful claims, audience-aware detail, and clear ownership.

### Customer context

Ledgerly’s sponsor will review a local synthetic candidate/exception workflow. Customer data, production access, writes, and acceptance authority are not approved or established. One malformed fixture is quarantined; finance reviewer assignment remains open.

### Functional requirements

1. State the demo audience, question, sample provenance, environment, sequence, limitations, and requested decision.
2. Record one decision, two actions, and one open question with owners and dates or explicit dates-to-confirm.
3. Write an executive status update with evidence, impact, status rationale, decision request, owner, due date, risk, and safe work while waiting.
4. Keep every claim consistent with the supplied fictional context; do not claim acceptance, production readiness, or business impact.

### Non-functional requirements

- **Reliability:** another FDE can identify the next action without oral context.
- **Security:** synthetic/local data only; no credentials or unapproved paths.
- **Performance:** no software service is built.
- **Operability:** status includes next checkpoint and escalation route.
- **Auditability:** distinguish observed result, assumption, decision, and proposal.

### Deliverables and exact file tree

```text
ch04-project/
├── README.md
├── demo-brief.md
├── decision-notes.md
└── status-update.md
```

### Step-by-step guide

1. List only the facts supplied in the scenario and label unresolved items.
2. Choose the audience decision and build a demo sequence that supports it.
3. Record decisions separately from actions and open questions.
4. Draft the status summary with evidence, consequence, requested action, owner, and due date.
5. Run the structural checker and inspect whether any sentence implies approval or production use.

### Acceptance criteria

Run from the course root:

```bash
python labs/ch04-communication/check.py solutions/ch04
python -m unittest discover -s labs/ch04-communication/tests -v
```

The checker reports `Communication packet check passed: demo boundary, decisions, owners, and status actions present`. It does not grade tone, judgment, or customer suitability.

### Scoring rubric

| Criterion | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Evidence and claims | Unsupported claims | Some limits stated | Claims match supplied evidence and boundaries | Limitations and confidence are clear at each decision point |
| Audience fit | No clear reader or purpose | Purpose present, details misplaced | Executive decision and operator evidence are usable | One fact base supports both audiences without contradiction |
| Ownership | No accountable next steps | Owners or dates are incomplete | Decisions/actions have roles and dates | Open authority gaps and escalation path are explicit |
| Recovery and safety | Implies unsafe action | Boundary is vague | Safe work and stop conditions are clear | Recovery and communication triggers are easy to follow |

### Self-review checklist

- Does the demo identify its environment and data provenance?
- Can a viewer distinguish proposal from accepted decision?
- Are decisions separated from actions and unresolved questions?
- Does every blocker have an owner, requested date, consequence, and safe interim action?
- Could another operator reproduce the evidence without receiving secrets?

### Stretch goals

1. Create executive and operator versions from one evidence ledger.
2. Add a correction note for a previously overstated demo claim.
3. Produce a sanitized run-note appendix with exact commands and observed output.

### Reference solution

The matching packet is in `solutions/ch04/`; dates and unassigned roles remain explicitly qualified where the scenario supplies no confirmed authority.

## Recap

- Begin demos with a decision question and label the data/environment boundary.
- Show enough failure behavior to support the decision without implying broad coverage.
- Keep status facts consistent across audiences while changing depth and emphasis.
- Record decisions, actions, and open questions as different things.
- Make technical notes reproducible with version, environment, commands, and observed output.
- Surface material risks while the customer still has choices.
- State consequence, options, recommendation, owner, and due date in a blocker message.

## Self-check Quiz

1. What makes a demo claim stronger than the evidence shown?
2. Which fields turn a vague blocker into an actionable decision request?
3. Why should a meeting note distinguish a decision from an action?
4. What should a technical reproduction note include besides a command?
5. A data-completeness gate is unknown before a review. What can continue safely, and what claim must remain closed?

<details>
<summary>Show quiz answers</summary>

1. Claims about production, coverage, acceptance, or business impact that are not supported by the shown environment and sample.
2. Verified evidence, consequence, uncertainty, safe interim work, options/recommendation, accountable owner, and requested due date.
3. A decision records an authorized choice; an action assigns work to test or implement something. Confusing them can create false approval.
4. Environment and version, prerequisites, sanitized output/error, limitations, and recovery or reset guidance.
5. Local synthetic validation may continue. Customer-specific completeness, acceptance, and production-readiness claims remain unmade until the owner and evidence gate close.

</details>

## Further reading

- [Status update template](../../templates/status-update.md).
- [Decision record template](../../templates/adr.md).
- [Sourcing and claim discipline](../../SOURCES.md).
