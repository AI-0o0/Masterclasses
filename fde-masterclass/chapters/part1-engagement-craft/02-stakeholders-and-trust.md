# Chapter 2: Stakeholders and Trust — Make Ownership Visible

## Title and Overview

**Who can say yes, and who has to live with the decision?**

A sponsor wants a new report. An analyst uses it, a data owner controls access and a support team answers calls when it breaks. Each is a stakeholder: someone who can affect the work or feels its consequences.

- **Try this:** Write down who uses, approves and supports the report. Ask each person to confirm their part.
- **What success looks like:** You know where to take an access request, a disputed total and an incident.

**Fictional composite:** At Ledgerly, a job title gives you a starting point. Ask each person which decisions they can make.

## Learning Objectives

After this chapter you can:

- Distinguish sponsor, champion, user, gatekeeper, blocker, approver, data owner, and operator responsibilities without assuming a person fits only one role.
- Create a stakeholder map that records evidence, confidence, desired outcomes, trust actions, communication needs, and escalation paths.
- Use a power-interest map as a planning aid, not a personality label or substitute for asking who decides.
- Build trust through accurate commitments, visible uncertainty, reliable follow-through, and respectful disagreement.
- Write concise updates for executives, users, security teams, and engineering owners with decisions and actions clearly assigned.
- Escalate a risk or disagreement with evidence, impact, options, and a requested decision while respecting customer controls.

## Concept 1: Identify stakeholders by decisions and consequences

### Mental model

Start with a decision: “May we read the payment file?” List the person who needs the answer, the person who can grant access and anyone whose work will change. Ask each person to confirm the list.

**Diagram 2.1 — Trace each decision through evidence, authority, execution, acceptance, and operation.**

```mermaid
flowchart LR
    W[Workflow and affected users] --> E[Evidence providers]
    E --> D[Accountable decision owner]
    D --> A[Approver or gatekeeper]
    A --> X[Executor]
    X --> R[Acceptance owner]
    R --> O[Operator and support owner]
    O --> W
```

#### Monday at the customer — fictional composite

At Ledgerly Freight Finance, a finance sponsor asks for daily payment matching. The analyst explains the manual exception queue, the billing data owner explains invoice status, and IT/security describes access approval. No one has named the processor-file owner or the person who accepts match explanations.

- **Tempting wrong move:** treat the sponsor as the owner of every decision and proceed with the data available.
- **Professional move:** map decision ownership separately for business rules, source semantics, access, acceptance, and operations. Ask the sponsor to assign missing roles. Continue only with synthetic fixtures or approved artifacts while critical owners are unknown.
- **Evidence that changes the plan:** a documented delegation may show that the sponsor can approve the business rule; an operations runbook may identify an on-call owner. A verbal assumption or job title alone is not enough.

### Role model and discovery prompts

| Role label | Typical contribution | Questions that verify the role | Common trap |
|---|---|---|---|
| Sponsor | Priority, resources, outcome alignment, escalation | “Which outcome matters most, and who can resolve priority conflicts?” | Assuming sponsorship equals technical approval or user acceptance |
| Champion | Helps colleagues engage and explains local context | “Who can help us reach the people who do this work?” | Calling a supportive person a champion without confirming capacity or influence |
| User / operator | Performs the work, sees variations and recovery | “Can you walk me through the last normal case and one exception?” | Designing for the loudest stakeholder rather than daily users |
| Gatekeeper / approver | Controls access, deployment, policy, or consequential action | “What is the approval path and what evidence is required?” | Treating controls as obstacles to bypass |
| Data / system owner | Defines source meaning, lifecycle, and supported interface | “Who confirms field semantics and correction behavior?” | Assuming a database administrator owns business meaning |
| Blocker (working hypothesis) | A dependency, unresolved concern, or authority conflict prevents progress | “What condition is preventing a decision, and what evidence would address it?” | Labeling a person as a blocker instead of describing the dependency |
| Acceptance owner | Decides whether agreed outcome is met | “Who signs off, against which test or evidence?” | Letting the builder self-accept consequential work |
| Operations / support owner | Runs, monitors, recovers, and maintains the service | “Who responds to missing input and who owns upgrades?” | Treating handover as a document delivery rather than a tested transfer |

A role map is an initial model. Validate it with actual decisions and actions. Record a role-level name where the fictional or real person's identity is not needed; never add unnecessary personal information.

### Tradeoffs

| Approach | Choose it when | Cost if wrong |
|---|---|---|
| Interview every role before any work | Decisions are consequential and dependencies are unclear | Can delay safe discovery if interviews are broad and unstructured |
| Start with users and trace decisions outward | Workflow evidence is missing and users can show safe examples | May miss executive constraints unless sponsor and gatekeeper are engaged early |
| Let the sponsor nominate all contacts | The sponsor understands the organization and can make introductions | May overrepresent hierarchy and omit operators or dissenting roles |
| Use a role-based stakeholder map | Sharing personal identity is unnecessary or unknown | Role labels can conceal that no accountable person has actually been assigned |

### Failure walkthrough

**What goes wrong:** an FDE assumes the finance director can approve the integration. A prototype is built, then security rejects the data flow and operations declines ownership. The team has mistaken sponsor support for access, acceptance, and operational authority.

**Detection:** approval requests have no named owner; acceptance criteria lack a signer; handover has no operator; meetings repeatedly produce “we will check” without an assigned person or date.

**Recovery:** pause the gated activity; write down each decision and its required authority; ask the sponsor to assign the missing roles; present the smallest decision request and options; keep progressing on safe synthetic work.

**Prevention:** map decisions before promising a date. For each gate, record accountable role, evidence required, due trigger, and fallback if the decision is delayed.

> **Common misconceptions**
>
> - “The most senior person is the stakeholder who matters.” Users, reviewers, operators, and gatekeepers hold distinct evidence and decision rights.
> - “Blocker is a personality type.” Describe the unresolved dependency or concern; do not assign blame to a person.
> - “One person must own each role.” Roles may combine, but each consequential decision still needs a clear accountable owner.
> - “A meeting invite means buy-in.” Attendance does not establish agreement, authority, or capacity.

**Checkable artifact:** complete the stakeholder register and decision-owner map in the [Stakeholder and Trust Packet lab](../../labs/ch02-stakeholders/README.md). Run `python labs/ch02-stakeholders/check.py solutions/ch02/project` from course root.

### Interview questions — stakeholder roles

<details>
<summary>Show model answers</summary>

1. **How do you identify stakeholders on a new engagement?**
   I start with decisions and workflow consequences, then identify users, source owners, approvers, acceptance owners, operators, and sponsor. I verify authority by asking who decides and who accepts; I keep unknown roles visible and ask the sponsor for introductions.

2. **The sponsor says they can approve access, but IT says approval must go through security. What do you do?**
   I record the difference without treating either statement as bad faith, ask security to explain the documented approval path, and ask the sponsor to help route the request. I do not access the system until the required approval is explicit.

3. **How do you handle a person you think is blocking progress?**
   I describe the specific decision or dependency, its impact, the evidence needed, and options. I ask what concern remains and who has authority to resolve it. I avoid personal labels and preserve the control boundary.

4. **Why include an operator during discovery?**
   The operator knows alerts, recovery, maintenance, and the reality of support after deployment. Without them, a successful pilot can become an unsupported service.

</details>

## Concept 2: Power, interest, and influence are hypotheses

### Mental model

**Think about this:** A manager can fund the work but may have no say over data access. Who actually approved the last request?

A power-interest map is a planning list: who can change a decision, who is affected and what information each person needs. Its labels are guesses to check, not labels for people. IT may approve network access but not decide whether finance accepts a total. An analyst may know more than anyone about the exceptions, even if the analyst cannot approve the project.

**Diagram 2.2 — Engagement changes by decision influence and practical interest.**

```mermaid
quadrantChart
    title Working engagement map (validate by decision)
    x-axis Lower interest --> Higher interest
    y-axis Lower influence --> Higher influence
    quadrant-1 Partner closely
    quadrant-2 Keep satisfied
    quadrant-3 Monitor respectfully
    quadrant-4 Keep informed and listen
    Finance sponsor: [0.72, 0.83]
    Reconciliation analyst: [0.88, 0.48]
    IT security approver: [0.42, 0.91]
    Processor export owner: [0.55, 0.56]
```

The placements are illustrative scenario hypotheses, not measurements. A blank or unknown is better than false precision. Revisit the map when a decision, risk, or stakeholder changes.

#### Monday at the customer — fictional composite

The analyst has detailed exception knowledge but says they cannot approve the new workflow. IT/security can veto an outbound connection but does not decide what finance considers a valid match. The sponsor can resolve priority but cannot make a reviewer accept weak evidence.

- **Tempting wrong move:** invite only high-ranking people and treat their agreement as evidence that the workflow works.
- **Professional move:** plan different conversations: user walkthrough, finance acceptance discussion, source-owner semantic review, and security data-flow review. State the decision each meeting is meant to resolve.
- **Evidence that changes the plan:** if an analyst is formally delegated acceptance authority, their role changes for that decision; if an IT review reveals a mandatory control, technical sequencing changes. Update the map with evidence rather than debating quadrant placement.

### Tradeoffs

| Method | Choose it when | Cost if wrong |
|---|---|---|
| Power-interest quadrant | Quickly planning communication across several stakeholders | Can create false precision or become a label that is never revisited |
| Decision-by-decision responsibility table | The work has several approvals and handoffs | More detail to maintain; confirm the listed authority with the customer |
| Informal relationship notes | A very small team has clear direct communication | Tacit agreements can be lost when people are absent or roles change |
| Stakeholder interviews | Influence and interest are uncertain or contested | Interviewing without a decision question consumes time and may invite politics |

### Failure walkthrough

**What goes wrong:** a project team classifies a skeptical security analyst as “low interest” and sends a late generic demo invite. Security then raises an unanswered data-retention question that blocks deployment.

**Detection:** late reviews surface basic questions; invitations lack purpose and required evidence; important roles receive status after decisions have already been made.

**Recovery:** acknowledge the missed engagement; provide a concise data-flow and purpose summary; ask what evidence/security decision is outstanding; revise the milestone plan without pressuring approval.

**Prevention:** map influence per decision, engage gatekeepers early, and treat unanswered concerns as dependencies with owners—not as resistance to be managed away.

> **Common misconceptions**
>
> - “Power means job title.” Influence may come from expertise, system ownership, policy, or the ability to accept the result.
> - “High interest means support.” Someone may care deeply because they see risk.
> - “The map is objective.” It is a working hypothesis that should include evidence and confidence.
> - “Keep satisfied means avoid telling them bad news.” Every affected owner deserves accurate, timely information appropriate to their role.

**Checkable artifact:** for each mapped stakeholder, give role-specific desired outcomes, evidence confidence, a trust action, and a communication channel in the lab packet.

### Interview questions — influence and engagement

<details>
<summary>Show model answers</summary>

1. **How do you use a power-interest matrix without stereotyping stakeholders?**
   I use it as a temporary communication-planning aid, distinguish influence by decision, document evidence and confidence, and ask stakeholders to validate ownership. I update it when authority or engagement changes.

2. **A frontline user has little formal authority but strongly opposes the design. What next?**
   I ask for a concrete workflow example and the failure they anticipate, test the claim against artifacts or a walkthrough, and identify who can decide the tradeoff. Their evidence matters even if they are not the formal approver.

3. **When should security be involved?**
   Before architecture or schedule depends on access, data movement, identity, or deployment approval. I bring a specific purpose and data-flow question rather than a vague request to “sign off.”

4. **How do you handle a stakeholder who is not responding?**
   Send a concise request stating decision, options, impact of waiting, and requested date; use the documented escalation path if the dependency threatens scope or safety. Do not interpret silence as approval.

</details>

## Concept 3: Trust is built through evidence and follow-through

### Mental model

**Think about this:** If you promise an update on Friday and the file is still missing, what can you report on Friday?

People learn to trust an engineer through what happens repeatedly. Can they see the evidence, the limits, who owns the next step and when to expect it? Trust grows when you keep promises, admit uncertainty, protect information and raise a problem early. Surprises, exaggerated claims and blame make trust harder.

**Diagram 2.3 — A reliable trust loop turns commitments into evidence and updated expectations.**

```mermaid
flowchart LR
    C[Make bounded commitment] --> O[Name owner and date]
    O --> E[Produce observable evidence]
    E --> S[Share status and uncertainty]
    S --> R[Invite correction or decision]
    R --> C
```

#### Monday at the customer — fictional composite

The finance director asks whether a review-only prototype will reduce unresolved cases before the planning review. The FDE has not measured a baseline and only has a scripted sample.

- **Tempting wrong move:** say “yes” to preserve momentum and plan to measure later.
- **Professional move:** state what the sample can demonstrate, what it cannot, and propose a bounded test with a baseline, representative cases, and a reviewer decision. Send the date and owner for each dependency.
- **Evidence that changes the plan:** if a representative historical set and agreed outcome labels are provided, the team can assess performance on that set; if only selected happy paths are available, claims remain limited to those examples.

### Trust practices in the field

1. **Make small, verifiable commitments.** Replace “I’ll fix reconciliation” with “I’ll reproduce the duplicate-row example using the approved fixture and report the result by the agreed review.”
2. **Show provenance.** Distinguish participant statement, observed artifact, measurement, and inference.
3. **Surface risk early.** Include impact and decision required, not just “blocked.”
4. **Protect boundaries.** Use access only for the approved purpose; do not copy secrets or sensitive data into informal channels.
5. **Close loops.** When a decision is made, write the decision, owner, date/trigger, and what changes.
6. **Invite correction.** Ask users to correct your workflow summary before the design hardens.
7. **Own mistakes without defensiveness.** State what happened, impact, containment, recovery, and next prevention step.

### Tradeoffs

| Communication behavior | Choose it when | Cost if wrong |
|---|---|---|
| Frequent short updates | A dependency or risk can change quickly | Too many low-value messages can obscure decisions |
| Weekly summary with decision log | Work is stable and owners can respond asynchronously | Too slow for a safety issue or urgent blocker |
| Early escalation | A gate threatens safety, acceptance, or a committed milestone | Escalating without evidence can damage relationships and waste attention |
| Hold a claim until measured | Evidence is incomplete or sample is biased | Can sound hesitant unless paired with a concrete measurement plan |
| Publicly acknowledge a mistake | Others may rely on incorrect status or output | Delayed or defensive disclosure compounds impact and damages trust |

### Failure walkthrough

**What goes wrong:** an FDE repeatedly says “almost done” while a schema mismatch remains unresolved. The sponsor learns about the dependency only on the promised demo date.

**Detection:** status is expressed as optimism rather than evidence; milestones have no named dependency owner; a risk is repeatedly carried forward without a decision request.

**Recovery:** promptly correct the status; explain impact and known/unknown facts; provide options (reduce scope, move gate, or wait for the owner); ask the accountable person to decide; update downstream commitments.

**Prevention:** define done in observable terms, track assumptions and decisions, and make “at risk” visible before a deadline is missed.

> **Common misconceptions**
>
> - “Trust means always agreeing.” Honest, respectful disagreement is safer than silent compliance.
> - “Confidence builds trust.” Accurate confidence calibrated to evidence builds trust; unsupported certainty does not.
> - “A demo is evidence of production readiness.” It only validates the behavior, data, and environment it actually exercises.
> - “Bad news should wait until the recovery is complete.” If others are making decisions from stale information, report the issue and containment early.

**Lab artifact:** submit a status update that states evidence, risks, decisions, owners, dates/triggers, and customer impact. The checker detects missing sections and ownerless decision rows; a human still judges accuracy and tone.

### Interview questions — trust and disagreement

<details>
<summary>Show model answers</summary>

1. **How do you build trust when you cannot meet the requested deadline?**
   I explain the evidence and dependency, distinguish what is done from what remains, offer a safe reduced slice or options, name decision owners, and give a date for the next update. I avoid promising an outcome I cannot verify.

2. **How do you disagree with a customer request?**
   I acknowledge the desired outcome, state the specific safety or correctness concern with evidence, explain the consequence, and propose a viable alternative or decision gate. I remain respectful and do not bypass controls.

3. **What do you do after discovering that an earlier status was wrong?**
   Correct the record promptly, state known impact and uncertainty, contain unsafe behavior if needed, provide recovery options and owners, and explain how reporting or detection will improve.

4. **What is a reliable commitment?**
   A bounded action with a named owner, an observable result, and a time or trigger. The commitment also states dependencies and when the owner will report if it is at risk.

</details>

## Concept 4: Audience-aware updates and escalation

### Mental model

**Think about this:** An analyst needs a row to check. A sponsor needs the effect on the deadline. How would you describe the same delay to each?

Write an update so the reader can act. Keep what you observed separate from what you think it means. A sponsor needs the outcome and the decision. An operator needs to know what changed. A security reviewer needs to know what data moves and who can see it. An engineer needs the steps to reproduce a failure. Keep the facts the same for everyone.

**Diagram 2.4 — One evidence record feeds role-appropriate messages and a durable decision.**

```mermaid
flowchart TD
    F[Verified facts and observations] --> I[Impact and uncertainty]
    I --> D{Who must act?}
    D -->|Sponsor| S[Outcome, options, decision date]
    D -->|User| U[Workflow effect, workaround, feedback]
    D -->|Security| G[Purpose, data flow, controls, approval]
    D -->|Engineering| E[Repro, interface, diagnostics]
    S --> L[Decision and owner log]
    U --> L
    G --> L
    E --> L
```

#### Monday at the customer — fictional composite

A scheduled test uses an outdated schema fixture. The finance sponsor wants to know whether the milestone is safe; the analyst needs to know whether to continue manual work; the security owner needs confirmation that no production data was involved.

- **Tempting wrong move:** send everyone a long stack trace or reassure everyone that “the service is fine.”
- **Professional move:** write a short incident-style update: test-only scope and evidence, impact, what is contained, manual fallback, decision/owner needed, next update time. Give engineering a reproducible diagnostic separately; confirm the data boundary accurately.
- **Evidence that changes the plan:** if logs show a production endpoint was contacted, escalate as a potential security incident through the customer process immediately. If the test remained local and synthetic, state that specifically without minimizing the functionality failure.

### A practical update structure

Use the course status template (`templates/status-update.md`):

- Executive summary and evidence (green/amber/red is a shorthand, not a substitute for explanation).
- Completed and next, with observable evidence.
- Decisions needed: decision, options, owner, due date or trigger, impact if delayed.
- Risks and mitigations with an owner.
- Blockers and escalation path.
- Scope changes and customer impact/communication.

For urgent escalation, state: **what happened; when; affected scope; known facts and unknowns; containment; customer impact; action requested; accountable owner; next update time.** Follow customer incident, security, and communication procedures. Do not send unredacted secrets or personal data in a broad update.

### Tradeoffs

| Format | Choose it when | Cost if wrong |
|---|---|---|
| Executive summary | Sponsor must choose among options or reset priority | Too little evidence can sound like opinion |
| Technical note | System owner needs reproducible facts and diagnostics | Excess detail can hide the decision needed from leadership |
| User-facing change note | Workflow, fallback, or training changes | Technical accuracy without practical action leaves users unsure |
| Live meeting | Ambiguity or disagreement needs real-time clarification | Decisions can be forgotten unless recorded with owner and date |
| Written escalation | A consequential dependency or incident needs a durable record | Broad or premature distribution can expose sensitive information or create alarm |

### Failure walkthrough

**What goes wrong:** an FDE sends “all green” to the sponsor while a key user cannot finish the workflow and security has not approved the data path.

**Detection:** status colors have no linked evidence; user feedback and approvals are absent; the next action has no owner.

**Recovery:** correct the status in the same channel; name the unmet acceptance and approval gates; describe user impact and safe fallback; request a decision from the appropriate owner; schedule the next update.

**Prevention:** define status criteria before reporting. “Green” means the agreed evidence and dependencies are met, not merely that code runs locally.

> **Common misconceptions**
>
> - “The same message should be copied to everyone.” Different roles need different actions and detail, while facts must remain consistent.
> - “Red means failure.” It means a named condition threatens the agreed outcome and needs attention; explain evidence and response.
> - “Escalation is blame.” Good escalation moves a decision to the person authorized to make it, with evidence and options.
> - “A meeting decision is enough.” Record decision, owner, and due date/trigger in an accessible artifact.

**Checkable artifact:** the project status update is checked against `templates/status-update.md`; packet validation is described in the lab README.

### Interview questions — communication and escalation

<details>
<summary>Show model answers</summary>

1. **What belongs in an executive update?**
   Current outcome against evidence, material risks, impact, options, and the decision needed with owner and date. Keep implementation detail available separately.

2. **How do you escalate a dependency without blaming a team?**
   Name the decision or artifact needed, the agreed owner or role, the impact and date/trigger, what has already been tried, and safe options. Ask the sponsor to route it if the decision owner is unknown.

3. **When should an FDE send an incident update?**
   When others need timely information to protect users, data, service, or decisions. Follow customer procedures, share verified facts and uncertainty, avoid speculative cause, and state containment and next update time.

4. **What does amber status mean?**
   A defined risk or dependency threatens acceptance or timing, with a mitigation and owner. It is not a vague feeling; explain evidence and what would turn it green or red.

</details>

## Mid-chapter Exercises

### Exercise 1: Find the missing decision owner

A sponsor approves the project priority. The analyst shows a workflow, but no one can say who defines a valid payment match. Security owns production access; a reviewer approves adjustments; an operator is not yet identified.

- **Requirements:** identify each known and missing role; write four neutral questions that discover business-rule ownership, source semantics, acceptance, and operations; state what work can proceed safely while roles are confirmed.
- **What a good answer contains:** no invented authority; the missing match-rule owner is explicit; synthetic/read-only work can continue; no access or write action bypasses approval.
- **Hint:** list decisions before listing job titles.
- **Difficulty:** Easy.
- **Model answer:** [Stakeholder decision-owner exercise](../../solutions/ch02/exercise-owners.md).

### Exercise 2: Rewrite a risky status update

Draft update: “Everything is basically done. Security is being difficult about the API, but we can probably get around it with a quick tunnel. The demo should still be Friday.” Rewrite it for the sponsor and security owner.

- **Requirements:** separate verified facts from opinion; remove blame and any bypass; state impact, safe fallback, decision owner, requested action, and next update. Give a sponsor version and a security version.
- **What a good answer contains:** no claim of approval; the proposed tunnel is explicitly rejected pending authorized review; dates are conditional on a decision; the manual/local synthetic path is preserved.
- **Hint:** write the decision request first, then choose the details each reader needs.
- **Difficulty:** Medium.
- **Model answer:** [Status-update rewrite](../../solutions/ch02/exercise-status.md).

## Chapter Project: Stakeholder and Trust Packet

### Overview and learning goals

Create a concise engagement packet for the fictional Ledgerly Freight Finance discovery described in Chapter 1. Demonstrate that you can identify decision roles, distinguish evidence from hypotheses, plan trust-building communication, and make an escalation path actionable without assuming authority or bypassing controls.

### Customer context

Ledgerly's fictional finance sponsor wants fewer unresolved payment items and has asked about automatic reconciliation. The analyst compares a billing export and processor spreadsheet, searches a portal for exceptions, and prepares reviewer notes. Billing owns invoice amount/status semantics. IT/security controls production access and outbound network. The processor export owner, finance process owner, acceptance owner, and post-launch operator are not yet confirmed. Use only the scripted synthetic transcript in `labs/ch01-discovery/transcript.md`; do not infer additional customer facts.

### Functional requirements

1. Produce a stakeholder map with every heading in `templates/stakeholder-map.md`.
2. List at least five role entries, including sponsor, user, data owner, gatekeeper, and one unresolved role (processor owner, acceptance owner, or operator).
3. For each entry, state desired outcome/concern, evidence and confidence, trust action and owner, communication channel/cadence, and escalation path or “not yet known.”
4. Distinguish verified transcript roles from inferred power/interest; identify decision-specific authority as unconfirmed where the transcript does not establish it.
5. Produce one complete weekly status update with every heading in `templates/status-update.md`; include at least two decision requests with owners and dates/triggers, and at least two risk rows with named role owner and mitigation.
6. Include an explicit safe-work plan while access or ownership is unresolved; do not imply production approval.
7. Document one escalation route for access/security, one for business-rule disagreement, and one for missed operational ownership.

### Non-functional requirements

- **Reliability:** a different FDE can identify the next action and owner from the packet without relying on hallway context.
- **Security:** no real data, credentials, broad access request, or control bypass; use only the fictional transcript and role labels.
- **Performance:** not applicable; this judgment artifact sets no runtime target.
- **Operability:** state who owns the next communication and what happens if the decision is delayed.
- **Auditability:** each material claim is attributed to the supplied transcript or labeled as a hypothesis; decisions have an owner and trigger.

### Deliverables and exact file tree

```text
ch02-project/
├── README.md
├── stakeholder-map.md
└── status-update.md
```

| File | Responsibility and required public content | Must not contain |
|---|---|---|
| `README.md` | Scenario, exact validator command, limitations, and self-review checklist | Claims that the checker validates human judgment or real customer authority |
| `stakeholder-map.md` | All headings from `templates/stakeholder-map.md`; role register and evidence/confidence per role | Unnecessary personal data, inferred authority presented as fact |
| `status-update.md` | All headings from `templates/status-update.md`; status evidence, actions, decisions, risks, escalation and impact | Secret values, blame, an unapproved tunnel, or “silence means approval” |

### Step-by-step guide

1. Read the supplied transcript and mark each role statement, direct observation supplied by the exercise, and unknown.
2. For each important decision, identify evidence provider, accountable owner, approver, executor, acceptance owner, and operator. Mark gaps rather than filling them with guesses.
3. Draft the stakeholder register; rate influence/interest only as working hypotheses and say which decision they relate to.
4. Select one practical trust-building action for each stakeholder and assign its owner.
5. Draft the status update for the current discovery stage: reflect what is done, what remains unknown, decision requests, risks and a safe next step.
6. Check each escalation route against the right authority; do not turn a status message into an access request or permission.
7. Run the checker, inspect its output, then use the human self-review checklist.

### Acceptance criteria

Run from course root:

```bash
python labs/ch02-stakeholders/check.py solutions/ch02/project
python -m unittest discover -s labs/ch02-stakeholders/tests -v
```

The validator must print `Stakeholder packet check passed: required sections, owners, and evidence fields present`. Tests must exit successfully, including a negative test that removes a decision owner and is rejected. The checker validates headings and selected fields only; a peer must review evidence attribution, decision authority, tone, and safety. No cloud resources, real customer systems, or credentials are used.

### Scoring rubric

| Criterion | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Stakeholder coverage | Sponsor alone | Several roles but key decision roles missing | User, sponsor, data, gatekeeper, acceptance and operations considered | Gaps are turned into precise, owned discovery questions |
| Evidence and authority | Guesses presented as facts | Some uncertainty noted | Statements and hypotheses distinguished; authority validated | Decision-specific confidence and evidence-changing conditions are explicit |
| Trust actions | Generic “communicate more” | Actions without owner or channel | Practical actions, owners and cadence by role | Actions reduce a named uncertainty and close the feedback loop |
| Status quality | Vague or overconfident | Progress and risk included but no clear decision | Evidence, impact, next action, owner and trigger are clear | Audience-specific messages are concise and consistent |
| Escalation and safety | Bypass, blame, or no escalation | Route exists but no requested decision | Correct owner, options, impact and safe fallback named | Escalation remains useful while respecting customer control and uncertain authority |
| Operability | FDE is sole owner | Some follow-up owners | Next action, backup route, and unresolved operator role visible | Packet remains actionable if the original FDE is absent |

### Self-review checklist

- Who approves access, who defines match meaning, who accepts the outcome, and who operates it?
- Which role assignments are directly supported by the transcript, and which are hypotheses?
- What happens if an owner misses the requested date?
- Can a user tell what they should continue doing while the slice is under review?
- Does the status communicate risk without blame or false reassurance?
- Could any sentence be read as permission to bypass a security control?
- Is there a next update owner and trigger?
- Would a backup FDE know how to route a disagreement?

### Stretch goals

1. Create audience-specific sponsor, analyst, and security summaries from the same evidence record; verify they do not contradict each other.
2. Add a RACI-style decision table and explain where it would need customer validation before it is treated as authoritative.
3. Simulate a missed decision date and write an escalation note with options and impact, preserving a safe workstream.

### Reference solution

The complete reference project is in `solutions/ch02/project/`. It is one plausible answer and intentionally leaves authority gaps visible. The checker confirms structural completeness, not that a real customer would agree with the map.

## Recap

- Identify stakeholders through decisions, evidence, acceptance, and consequences—not only titles.
- A role may be unknown; record the gap and ask the sponsor to assign it.
- Power and interest vary by decision and should be treated as hypotheses.
- Trust is built through bounded commitments, evidence, transparency, secure boundaries, and follow-through.
- Different audiences need different detail, but the underlying facts must stay consistent.
- A useful status update names impact, action, owner, and date or trigger.
- Escalation is a decision-routing mechanism, not a blame ritual or a control bypass.
- Handover and operations ownership are discovery topics, not end-of-project paperwork.

## Self-check Quiz

1. A sponsor supports a release, but the security owner has not approved the data path. What can you do next, and what must wait?
2. What is the difference between a user, an acceptance owner, and an operator?
3. Why should power-interest placement be specific to a decision?
4. An update says “green” because the code runs locally, while the user workflow and access path are unvalidated. What is wrong with the status?
5. A key owner misses a decision date. What should a constructive escalation include?

<details>
<summary>Show quiz answers</summary>

1. Continue safe work using synthetic fixtures or approved artifacts; production access and any live data movement wait for the customer's documented approval.
2. The user performs or experiences the workflow; the acceptance owner decides whether agreed criteria are met; the operator runs and recovers the service after deployment. One person may fill multiple roles, but responsibilities should be explicit.
3. Influence is contextual: the security owner may decide network access but not finance acceptance, while an analyst may have high workflow knowledge but no formal approval authority.
4. The status overstates evidence. Report local code execution as one completed check, label workflow and access validation as open, state impact and owners, and provide a safe next step.
5. State the decision needed, prior actions, known evidence, impact of waiting, safe options, accountable escalation path, and requested response date/trigger. Do not imply silence is approval.

</details>

## Further reading

- [Stakeholder map template](../../templates/stakeholder-map.md).
- [Weekly status update template](../../templates/status-update.md).
- [Discovery notes and assumptions from Unit 1](01-discovery.md).
- [Sources and claim discipline](../../SOURCES.md); this chapter makes no unsourced claims about real organizations or standards.

