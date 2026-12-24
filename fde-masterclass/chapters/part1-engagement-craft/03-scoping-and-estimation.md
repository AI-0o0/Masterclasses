# Chapter 3: Scoping and Estimation — Make the Promise Testable

## Title and Overview

**What can you safely promise by the next review?**

A sponsor asks for automatic reconciliation. Reconciliation means comparing records and explaining differences. The team can demonstrate a list of differences before it can safely change any records.

- **Try this:** Agree on what to show, what to leave out and who decides whether the result is good enough.
- **What success looks like:** You can explain a range of possible effort and name the assumptions behind it.

The examples use a fictional customer. Use only the synthetic course data for practice.

## Learning Objectives

After this chapter you can:

- Translate a requested solution into an evidence-backed problem statement, goals, non-goals, and a bounded first slice.
- Write measurable acceptance criteria and distinguish delivery success from adoption or business impact.
- Record assumptions, dependencies, customer responsibilities, risks, decision owners, and change control.
- Estimate effort as a range from decomposed work and named uncertainty rather than a single unsupported date.
- Choose thin vertical slices that test the riskiest end-to-end assumptions and propose safe alternatives when a request is not yet supportable.

## Concept 1: Scope the outcome, not the requested feature

### Mental model

Scope answers three questions. What will we deliver? What will we leave for later? How will the customer check our work? For example, an analyst can review a list of unmatched payments even if the program cannot edit an invoice.

**Diagram 3.1 — Evidence narrows a request into a bounded outcome and a decision gate.**

```mermaid
flowchart LR
    R[Stated request] --> E[Discovery evidence]
    E --> N[Underlying need]
    N --> G[Goals and measurable outcomes]
    N --> X[Explicit non-goals]
    G --> B[Bounded first slice]
    X --> B
    B --> A[Acceptance decision]
```

#### Monday at the customer — fictional composite

At Ledgerly Freight Finance, a sponsor asks for “automatic reconciliation by the next review.” The analyst describes repeated manual comparison across a billing export and processor spreadsheet, but the processor-file owner and match-rule owner are not yet identified.

- **Tempting wrong move:** accept “automatic reconciliation” as the scope and promise a date before learning whether source files are complete or what counts as a match.
- **Professional move:** write a conditional first slice: ingest an approved synthetic or redacted sample, produce read-only candidate matches and explainable exceptions, and let a named reviewer decide. Explicitly exclude posting, payment movement, production access, and a coverage claim until owners and evidence exist.
- **Evidence that changes the choice:** a representative, approved dataset, documented source contract, and reviewer-approved examples could justify a larger pilot; a discovered correction or approval rule could narrow it.

### Tradeoffs

| Scope approach | Choose it when | Cost if wrong |
|---|---|---|
| Outcome-first, bounded slice | Need and decision authority are still being validated | May feel slower if a truly stable standard deliverable already exists |
| Feature-list scope | Interfaces and acceptance are stable and independently testable | Can ship features without solving the user's workflow |
| Broad transformation scope | Multiple outcomes and owners are funded and governed as a program | Hides dependencies and makes change control contentious |
| Conditional discovery gate | Critical facts or approvals are unknown | Requires an explicit revisit date so “conditional” does not become indefinite |

### Failure walkthrough

- **What you notice:** a demo contains a polished matching screen, but finance cannot say whether its candidates are acceptable and the source owner disputes the file meaning.
- **What to check:** no approved examples, no named acceptance owner, and no evidence that the demo uses representative data.
- **Possible cause:** request language was copied into the SOW as a solution promise.
- **How to recover:** relabel the result as exploratory, stop outcome claims, obtain owner-reviewed examples, and write a narrower decision gate.
- **How to prevent a repeat:** trace each goal to evidence, owner, and acceptance; list non-goals next to goals. New evidence of stable rules and representative data may support expanding scope.

> **Common misconceptions**
>
> - “Scope is fixed even when assumptions fail.” The agreed change process governs how scope changes; it does not make false assumptions true.
> - “A customer's feature request is the need.” It is evidence about a proposed solution; ask what job or consequence it addresses.
> - “A small prototype is automatically low risk.” Data access, user interpretation, and downstream decisions can make even a prototype consequential.

**Checkable artifact:** the SOW and decision log in `labs/ch03-scoping/`; run `python labs/ch03-scoping/check.py solutions/ch03/project` from the course root.

<details>
<summary>Interview questions and model answers — scope boundaries</summary>

1. **A sponsor asks for a full automation commitment before you have seen the source data. What do you do?** I restate the outcome, identify the missing evidence and authority, propose a bounded read-only or synthetic first slice, and make expansion conditional on explicit acceptance gates.
2. **How do you prevent a pilot from silently becoming production?** State the environment, users, data, actions, support boundary, exit criteria, and approval required for each stage; record any requested change through the agreed decision owner.
3. **When is it reasonable to widen scope?** When evidence changes the expected value or risk and the authorized owners explicitly accept the revised goals, dependencies, effort range, and acceptance criteria.

</details>

### Exercise 1: Rewrite the request as a bounded outcome

A fictional finance sponsor says, “Automate every match before quarter close.” The transcript says only that an analyst compares two exports and queues exceptions; data access and match rules are unconfirmed.

- **Requirements:** write one evidence-based problem statement, two goals, at least three non-goals, and a gate that must pass before scope expands.
- **What a good answer contains:** request and need are distinct; unknowns remain visible; no date or coverage claim is invented; a human acceptance owner is required.
- **Hint:** define the decision the first slice helps a person make.
- **Difficulty:** Medium.
- **Model answer:** [Bounded-scope exercise](../../solutions/ch03/exercise-scope.md).

## Concept 2: Make acceptance and success measurable

### Mental model

**Think about this:** Which rows belong in the test, and who will check a disputed result?

Acceptance means deciding whether the agreed work meets its test. State what is included, what result to expect, how to check it and who makes the decision. “The report opens” can be checked on delivery. “The team saves time” needs a before-and-after measure, a period and an owner. A working screen alone does not prove that work became faster.

**Diagram 3.2 — A claim needs a measurement path and an accountable decision.**

```mermaid
flowchart TD
    O[Outcome claim] --> D[Define population and baseline]
    D --> M[Choose measure and method]
    M --> T[Run agreed test]
    T --> E[Evidence with limitations]
    E --> A[Acceptance owner decides]
    E --> F[Follow-up impact review]
```

#### Monday at the customer — fictional composite

The Ledgerly sponsor asks whether the proposed review queue will “reduce unresolved work.” No baseline, denominator, time period, or definition of unresolved has been agreed.

- **Tempting wrong move:** report a large percentage improvement from a small hand-selected demo set.
- **Professional move:** define a delivery test on a named fixture and separately propose a business-impact measurement with a baseline period, representative population, and finance owner. Report the first result without implying the second.
- **Evidence that changes the choice:** an agreed baseline and representative cases with a known review outcome allow a meaningful pilot measurement; a partial export makes the result directional only.

### Tradeoffs

| Measurement choice | Choose it when | Cost if wrong |
|---|---|---|
| Binary acceptance test | A deliverable has a deterministic contract | Can miss usability or operational suitability |
| Threshold metric | Owners agree on a denominator, sample, and threshold | False precision if labels or population are biased |
| Qualitative reviewer rubric | Judgment and explanation quality matter | Lower reproducibility unless reviewers calibrate examples |
| Combined delivery and impact gates | The project claims operational benefit | More effort; prevents a feature check from masquerading as impact |

### Failure walkthrough

- **What you notice:** the dashboard passes a smoke test but the sponsor rejects the outcome claim.
- **What to check:** acceptance says “works well,” with no sample, threshold, or signer.
- **Possible cause:** output correctness, user usefulness, and business impact were conflated.
- **How to recover:** separate the claims; agree on a deterministic delivery check and define a later impact study with an owner and limitations.
- **How to prevent a repeat:** every goal maps to a method, evidence artifact, and decision owner. If the task is inherently judgment-based, use a stated rubric and multiple reviewer examples rather than a fake precise score.

> **Common misconceptions**
>
> - “A numeric target makes a criterion objective.” The population, labels, and measurement method still need to be valid.
> - “A passing test proves business value.” It proves only the behavior and conditions exercised.
> - “Acceptance is the builder's call.” The agreed acceptance owner decides; the builder supplies traceable evidence.

**Checkable artifact:** `solutions/ch03/project/sow.md` maps each goal to an acceptance criterion and owner; `labs/ch03-scoping/check.py` rejects goals without criteria or owners.

<details>
<summary>Interview questions and model answers — acceptance</summary>

1. **What makes an acceptance criterion useful?** It is observable, scoped to a defined input/environment, has an explicit pass condition, identifies evidence and an authorized decision owner, and names exclusions or limitations.
2. **The feature works on five curated examples. Can you claim improved business outcomes?** No. I can report behavior on those examples; a business claim needs an agreed baseline, a representative population, a measurement method, and a qualified owner review.
3. **How do you set a threshold when no baseline exists?** First define the task and collect a labeled baseline or pilot sample; choose a threshold with the customer based on consequences and review capacity, document the rationale, and revisit it with evidence.

</details>

### Exercise 2: Repair an untestable success metric

Draft criterion: “The tool should match most records quickly and users should like it.”

- **Requirements:** rewrite this into one delivery acceptance criterion and one separate impact-measurement proposal. Include sample/population, evidence, owner, limitations, and what happens if the sample is incomplete.
- **What a good answer contains:** no fabricated threshold presented as a fact; the customer owns threshold selection; delivery and impact are separate.
- **Hint:** ask “what artifact would let a second reviewer reproduce this decision?”
- **Difficulty:** Hard.
- **Model answer:** [Acceptance and metric exercise](../../solutions/ch03/exercise-acceptance.md).

## Concept 3: Make assumptions, dependencies, and change control explicit

### Mental model

**Think about this:** If access arrives a week late, which promise needs to change?

An assumption is something you are treating as true until you check it. A dependency is something you need from another person or system. A risk is something uncertain that could cause harm or delay. For each, name an owner, how to check it, when to check and what to do if it fails. Use the agreed change process when new evidence or a new request changes the work.

**Diagram 3.3 — Validate uncertainty before it becomes a surprise scope change.**

```mermaid
flowchart LR
    U[Unknown or requested change] --> C[Classify: assumption, dependency, risk, change]
    C --> O[Name owner and evidence]
    O --> G{Gate met?}
    G -->|Yes| P[Proceed within approved scope]
    G -->|No| F[Fallback or decision request]
    F --> D[Authorized change decision]
    D --> P
```

#### Monday at the customer — fictional composite

A finance team says the processor export “usually arrives overnight.” No schedule or late-file alert is documented, and the source owner has not confirmed correction behavior.

- **Tempting wrong move:** estimate as if delivery is guaranteed and write “daily feed” into the scope.
- **Professional move:** record arrival timing as an assumption with a source-owner validation date, make a complete-file signal a dependency, and define a safe late/missing-file fallback. Route any request for automated backfill through the owner and SOW change decision.
- **Evidence that changes the choice:** a documented delivery contract and observed test drops may remove the timing assumption; evidence of variable arrival may require a different schedule or a narrower pilot.

### Tradeoffs

| Technique | Choose it when | Cost if wrong |
|---|---|---|
| Assumptions log with expiry/validation | A plan relies on unverified facts | Too many low-value entries can obscure critical gates |
| Dependency register | Another team, approval, artifact, or environment gates work | Treating it as a passive list hides schedule impact; assign an owner and trigger |
| Formal change request | Goals, risk, acceptance, or effort materially change | Heavy process for a wording clarification can slow useful work |
| Lightweight decision log | Small team, low consequence, rapid iteration | Weak audit trail if consequential changes are not escalated |

### Failure walkthrough

- **What you notice:** work expands from read-only reports to automatic posting without a revised acceptance or approval.
- **What to check:** backlog items no longer map to goals; no decision record names the new risk owner; estimate is unchanged despite added work.
- **Possible cause:** assumptions and change requests were discussed verbally and treated as commitments.
- **How to recover:** pause the new behavior, document the delta and consequence, present options (defer, replace scope, or approve revised scope), and resume only after the authorized decision.
- **How to prevent a repeat:** connect every change to goals, non-goals, evidence, owner, risk, and estimate. If the requested change is clarifying rather than material, record the clarification without inflating process.

> **Common misconceptions**
>
> - “An assumption is a fact because it is written down.” It remains unverified until its validation evidence is recorded.
> - “Dependencies belong to the FDE to solve.” The FDE can coordinate; the accountable customer or system owner retains their decision and deliverable.
> - “Change control means saying no.” It makes tradeoffs explicit and offers safe options, including replacing or deferring work.

**Checkable artifact:** the SOW, assumption/dependency ledger, and change log in `solutions/ch03/project/`; the lab verifies owner, validation, and fallback fields.

<details>
<summary>Interview questions and model answers — uncertainty and change</summary>

1. **How do you distinguish an assumption from a dependency?** An assumption is a proposition being treated as true pending validation; a dependency is a needed input, action, or decision, usually owned by someone else. Either may create risk.
2. **A customer asks for an extra export after work starts. What do you do?** Clarify outcome and urgency, assess security/data/effort/acceptance impact, offer defer/replace/expand options, and record the authorized decision before changing commitments.
3. **What makes an assumption actionable?** A named owner, a validation method and due trigger, consequence if false, and a safe fallback or decision gate.

</details>

## Concept 4: Estimate ranges from decomposed work and uncertainty

### Mental model

**Think about this:** Five person-days means five days of effort for one person. How long will it take if the reviewer is away?

An estimate is a reasoned guess based on stated assumptions. Split the work into tasks, say what each includes and name what could change it. Five person-days means five working days for one person; it does not promise delivery in five calendar days. Reviews, access and people’s schedules can add waiting time. This course’s five-to-nine-day range is an example, not a benchmark.

**Diagram 3.4 — Build a range from work items, evidence, and named uncertainty.**

```mermaid
flowchart TD
    S[Agreed scope] --> W[Decompose work]
    W --> L[Low and high effort per item]
    U[Uncertainties and dependencies] --> B[Explicit contingency]
    L --> R[Effort range]
    B --> R
    R --> C[Calendar plan with availability and gates]
    C --> V[Re-estimate when evidence changes]
```

#### Monday at the customer — fictional composite

For this fictional project, allow time for discovery, loading sample files, review, testing and handover. The [low estimate](../../calc/ch03-estimate-min.json) adds up to 5 person-days. The [high estimate](../../calc/ch03-estimate-max.json) adds up to 9. The extra time is already in the individual tasks. Adding another four days would count that uncertainty twice. These are practice figures.

- **Tempting wrong move:** announce a single calendar completion date by adding task estimates and ignoring review/access queues.
- **Professional move:** show the effort range, assumptions, exclusions, confidence limits, dependencies, and next estimate checkpoint. Convert effort to calendar only after owners and availability are known.
- **Evidence that changes the choice:** a validated interface, approved sample, available reviewer, and completed access gate can narrow uncertainty; a schema variation or missing source owner widens it or blocks the relevant work.

### Tradeoffs

| Estimation method | Choose it when | Cost if wrong |
|---|---|---|
| Analogous estimate | A genuinely comparable slice and known differences exist | Hidden differences create unjustified confidence |
| Bottom-up range | Work can be decomposed and owners can discuss uncertainty | False precision if decomposition omits discovery or integration work |
| Expert judgment with explicit assumptions | Evidence is sparse and a range is needed to plan discovery | Can encode bias; label confidence and revisit promptly |
| Timebox a discovery spike | Unknowns dominate and learning is more valuable than a delivery promise | A spike without a decision question can consume time without reducing uncertainty |

### Failure walkthrough

- **What you notice:** the effort estimate appears accurate, but the promised date is missed while awaiting security approval and finance review.
- **What to check:** estimate lists build tasks only and has no gate or customer-responsibility entries.
- **Possible cause:** effort was represented as calendar time and external dependencies were omitted.
- **How to recover:** separate remaining effort from elapsed blockers, show revised range and options, ask owners for a decision, and update the commitment.
- **How to prevent a repeat:** estimate discovery, testing, review, deployment, and handover; name dependency owners; re-estimate when evidence changes. A stable, repeatable task may justify a narrower range, but not removal of unrelated gate uncertainty.

> **Common misconceptions**
>
> - “A range means the team lacks confidence.” It communicates what is known and what can change; unsupported certainty is not confidence.
> - “Add a buffer and the estimate is safe.” A buffer does not replace missing scope, ownership, or approval gates.
> - “Person-days equal days on the calendar.” They differ whenever work is parallel, blocked, or constrained by availability.

**Checkable artifact:** [low](../../calc/ch03-estimate-min.json) and [high](../../calc/ch03-estimate-max.json) estimates and `solutions/ch03/project/estimate.md`; recompute with `python scripts/check-math.py` and validate consistency with `python labs/ch03-scoping/check.py solutions/ch03/project`.

<details>
<summary>Interview questions and model answers — estimation</summary>

1. **How do you estimate with incomplete discovery?** Decompose the known slice, state assumptions and exclusions, use ranges, isolate unknowns as spikes or gates, and explain what evidence would narrow or widen the range.
2. **Why is effort not a delivery date?** Effort sums work capacity; elapsed time also depends on sequencing, availability, approvals, review turnaround, and external dependencies.
3. **When do you re-estimate?** When material evidence changes scope, dependency timing, complexity, acceptance, or risk. Preserve the old estimate and explain the delta rather than silently editing history.

</details>

### Exercise 3: Diagnose the optimistic estimate

A plan says “one developer, three days” for a new customer integration. It lists coding but not source access, sample validation, pagination, retry behavior, customer review, or rollback.

- **Requirements:** identify omitted work and dependencies, create a low/high effort estimate with assumptions, separate effort from elapsed-time gates, and name the evidence that would narrow the range.
- **What a good answer contains:** work decomposition, explicit uncertainty, no invented industry benchmark, and a next re-estimation trigger.
- **Hint:** include the work that makes the result safe to accept and operate, not only code production.
- **Difficulty:** Hard.
- **Model answer:** [Range-estimation exercise](../../solutions/ch03/exercise-estimate.md).

## Concept 5: Deliver thin vertical slices and say “not yet” constructively

### Mental model

**Think about this:** Can you take one invoice all the way from import to review before adding another source?

Build one useful piece all the way through: read a sample, process it, show the result, ask the owner to check it and practise recovery. This is a small end-to-end slice. It tests more than whether the code runs. Start with the step that teaches you most or could cause the greatest harm. If a request cannot yet be supported, explain why, say what evidence could change the answer and offer a safe next step.

**Diagram 3.5 — Each slice tests an end-to-end assumption before the next commitment.**

```mermaid
flowchart LR
    Q[Question or risk] --> S[Small end-to-end slice]
    S --> I[Input and processing evidence]
    I --> U[User/reviewer observation]
    U --> G{Acceptance and safety gate}
    G -->|Pass| N[Choose next slice]
    G -->|Fail| R[Recover, revise scope, or stop]
```

#### Monday at the customer — fictional composite

The Ledgerly team proposes beginning with a synthetic batch, a read-only candidate-match file, reviewer feedback, and a documented rerun. The team does not yet have approval for live data or a confirmed posting workflow.

- **Tempting wrong move:** build a complete automation path using guessed rules to make the demo look end-to-end.
- **Professional move:** demonstrate the smallest workflow that tests parsing, explanation, exception handling, reviewer usefulness, and safe rerun. Say “not yet” to automatic posting and explain the owner/evidence gate; keep the existing approved manual process in place.
- **Evidence that changes the choice:** signed-off rules, a representative approved dataset, an explicit authorized operator, and rollback/reconciliation evidence could justify a separately approved next stage.

### Tradeoffs

| Slice strategy | Choose it when | Cost if wrong |
|---|---|---|
| Vertical workflow slice | Need to validate user value and integration together | More coordination than a component-only prototype |
| Risk-first technical spike | A specific feasibility unknown threatens the plan | May not demonstrate workflow value unless followed by an integrated slice |
| Component milestone | Interfaces are stable and parallel ownership is clear | Can create integration surprises late |
| Defer or decline a gated request | Required evidence, authority, or safety control is absent | Opportunity cost; pair the boundary with a concrete path to revisit |

### Failure walkthrough

- **What you notice:** several components are “done,” but no user can complete a safe workflow and no one knows how to recover a partial run.
- **What to check:** no end-to-end acceptance example, duplicate/retry behavior is unknown, and downstream owners have not reviewed the output.
- **Possible cause:** tasks were sliced by component or demo appearance, not by learning and operational risk.
- **How to recover:** select one representative, reversible path; add input validation, visible outcome, reviewer step, and rerun behavior; test it with the owner.
- **How to prevent a repeat:** every slice has a question, observable evidence, safety boundary, and next decision. If approval or authority is missing, work only on approved synthetic artifacts and keep the production gate closed.

> **Common misconceptions**
>
> - “Thin slice means low-quality shortcut.” It is small in scope but still complete enough to validate a meaningful contract and recovery path.
> - “Saying no damages the relationship.” Unexplained refusal can; an evidence-based boundary with alternatives protects trust.
> - “A demo is a vertical slice.” It is only a slice if it exercises the actual workflow and acceptance boundary it claims to represent.

**Checkable artifact:** `solutions/ch03/project/decision-log.md` names the next slice, question, evidence, owner, and safe fallback; the lab checks those fields.

<details>
<summary>Interview questions and model answers — slicing and constructive boundaries</summary>

1. **How do you choose the first slice?** Rank unknowns by consequence and learning value, then choose a reversible end-to-end workflow with a clear user, input, result, acceptance owner, and recovery path.
2. **How do you say “not yet” to an unsafe request?** Acknowledge the desired outcome, state the missing approval/evidence and consequence, identify the authorized decision owner, offer a safe alternative, and define a gate to revisit.
3. **A demo works once but fails on rerun. Is it a successful slice?** Not if rerun is part of the workflow or duplicate effects are possible. Contain the output, test idempotency/recovery, and revise acceptance before making a reliability claim.

</details>

## Mid-chapter Exercises

### Exercise 4: Choose the next slice

A fictional reviewer says explanations matter more than automatic posting. Source timing, production access, and correction rules remain unknown.

- **Requirements:** propose the next thin slice, one question it tests, evidence to collect, a stop condition, an owner, and one out-of-scope action.
- **What a good answer contains:** end-to-end learning, reversible behavior, safe synthetic/read-only boundary, and a named acceptance owner or explicit gap.
- **Hint:** prioritize the decision with the greatest consequence if guessed incorrectly.
- **Difficulty:** Medium.
- **Model answer:** [Thin-slice decision exercise](../../solutions/ch03/exercise-slice.md).

## Chapter Project: Bounded Scope and Estimate Packet

### Overview and learning goals

Produce a small, decision-ready statement of work (SOW) for a fictional read-only reconciliation pilot. Practice turning discovery into goals, non-goals, measurable checks, owned assumptions and dependencies, an effort range, and a safe first step. This project teaches planning; its fictional estimate does not predict the time a real engagement will take.

### Customer context

Ledgerly Freight Finance (fictional) asks for automatic reconciliation of billing and processor data. From Unit 1–2, the analyst compares exports and tracks exceptions; billing-field semantics have a reported owner; processor export ownership, match-rule authority, acceptance authority, file-completeness behavior, and post-launch operation remain unresolved. IT/security controls access and outbound network. Use only the course synthetic world and supplied artifacts. No credentials, real data, production access, writes, or cloud resources are part of this project.

### Functional requirements

1. Write a one-page-equivalent SOW with every heading in `templates/sow.md`.
2. Separate the request from the evidenced underlying need and label statements, observations, and assumptions.
3. Define at least two goals and at least three non-goals; every goal must map to a measurable acceptance criterion and named role owner.
4. Record at least three assumptions/dependencies with owner, validation evidence, trigger, consequence, and fallback.
5. Include customer responsibilities, risks with owners/mitigations, a change-control path, decision owners, and a safe-work boundary.
6. Decompose the sample work into effort items, provide a low/high range, distinguish person-days from elapsed time, and state estimate limitations.
7. Choose a thin first slice with a question, input/output evidence, acceptance owner, stop condition, and rollback/fallback.
8. Include a decision log that says what is not yet approved and what evidence would allow reconsideration.

### Non-functional requirements

- **Reliability:** a second FDE can identify gates and next actions without oral context.
- **Security:** synthetic/local inputs only; no secrets or production access; the packet cannot imply approval for data movement or writes.
- **Performance:** no runtime service is built; numeric planning assumptions live in [low](../../calc/ch03-estimate-min.json) and [high](../../calc/ch03-estimate-max.json) estimates and are not external benchmarks.
- **Operability:** missing inputs, delayed decisions, partial work, and safe fallback are explicit.
- **Auditability:** each goal links to a check, evidence artifact, and decision owner; estimates and changes retain assumptions and rationale.

### Deliverables and exact file tree

```text
ch03-project/
├── README.md
├── sow.md
├── estimate.md
└── decision-log.md
```

| File | Responsibility and public content | Must not contain |
|---|---|---|
| `README.md` | Scenario, exact validation commands, limitations, self-review | Claims that structural checks establish customer agreement or estimate accuracy |
| `sow.md` | All SOW template sections; bounded goals, non-goals, owners, risks, criteria | Unapproved production access, writes, or unsupported outcome promises |
| `estimate.md` | Work decomposition, conditional range, uncertainty, gates, effort/calendar distinction | Unsourced benchmark or a single guaranteed delivery date |
| `decision-log.md` | First-slice decision, open gates, change options, owner and revisit evidence | Treating silence or sponsor enthusiasm as approval |

### Step-by-step guide

1. Re-read the supplied discovery and stakeholder artifacts; create a small evidence ledger before proposing a solution.
2. Write the need in workflow language, then define what the first slice will and will not prove.
3. For each goal, identify acceptance owner, input population, observable result, evidence artifact, and limitation.
4. Convert unknown facts into owned assumptions, dependencies, and risks; give each a validation trigger and fallback.
5. Decompose effort; use the supplied calculation record as an explicitly fictional planning scenario and explain why elapsed time may differ.
6. Select a reversible vertical slice that tests a high-consequence assumption; record stop/rollback conditions.
7. Describe how a material request change is assessed, authorized, and reflected in scope and estimate.
8. Run the checker and math check, inspect every warning, then perform the self-review.

### Acceptance criteria

Run from course root:

```bash
python labs/ch03-scoping/check.py solutions/ch03/project
python -m unittest discover -s labs/ch03-scoping/tests -v
python scripts/check-math.py
```

The checker must print `Scoping packet check passed: goals, criteria, owners, assumptions, estimate, and decision gate present`. The test suite must pass its reference and missing-owner negative cases. Math verification must recompute all course calculation records. These checks are structural; a human reviewer must still judge evidence quality, feasibility, tone, and whether estimates fit a real customer's constraints.

### Scoring rubric

| Criterion | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Problem and scope | Copies feature request as outcome | Need is stated but boundaries are vague | Evidence-backed need, goals, non-goals, and first slice are bounded | Every boundary traces to evidence, risk, and a revisit gate |
| Acceptance | No pass conditions or owner | Some criteria are measurable but incomplete | Each goal has observable evidence and an accountable owner | Population, limitations, reviewer method, and failure action are explicit |
| Assumptions and dependencies | Unknowns hidden | Some owners or validation steps absent | Critical unknowns have owners, triggers, consequence, and fallback | Prioritized by decision impact and linked to change options |
| Estimate | Unsupported single date | Work list or range lacks uncertainty basis | Decomposed conditional effort range with assumptions and gates | Sensitivity and evidence-driven re-estimation are clear without false precision |
| Data handling and safety | Implies unauthorized access or writes | Safe boundary stated but ambiguous | Synthetic/read-only boundary and stop conditions are explicit | Safety, rollback, approval, and audit evidence are integrated into every slice |
| Communication and change | No decision path | Change request noted without owner/options | Authorized owner, impact, alternatives, and decision log are clear | Tradeoffs protect outcome and relationship while keeping commitments traceable |
| Handover/operability | No fallback or future owner | Some operational risks identified | Missing/late input and ownership gates have safe actions | Another operator can recover or stop without relying on the author |

### Self-review checklist

- What happens when an input is empty, late, duplicated, or corrected after the estimate?
- At 3 a.m., can the operator identify whether to retry, stop, or contact the source owner?
- Has the relevant security/data owner approved the exact proposed data path, rather than a general project?
- What happens if access is lost after a partial run, and is the work reversible?
- Who can accept the result, and who owns the customer workflow after the pilot?
- Which numbers are planning assumptions, and where are they recomputed?
- What evidence would change the range or justify a scope change?

### Stretch goals

1. Add a sensitivity table showing how one named dependency changes the estimate range; keep inputs and arithmetic machine-checkable.
2. Produce sponsor and operator versions of the scope summary without changing underlying facts.
3. Create a change-request example that replaces a goal rather than only adding work, then show the estimate delta and authorization record.

### Reference solution

The matching reference packet is in `solutions/ch03/project/`. It deliberately leaves customer authority and schedule unknown where the supplied evidence does not establish them.

## Recap

- Scope an outcome and decision, not just a requested feature.
- Put goals and non-goals next to each other and make acceptance observable.
- Separate delivery checks from business-impact claims.
- Give assumptions, dependencies, and risks distinct meanings and named owners.
- Treat change control as explicit tradeoff and authorization, not silent backlog growth.
- Estimate decomposed effort as a conditional range; do not call it a calendar date.
- Spend a timebox on the unknown that most affects the next decision.
- Make the first slice end-to-end, reversible, and useful for learning.
- Pair “not yet” with a safe alternative and concrete evidence gate.

## Self-check Quiz

1. A requested feature has no confirmed owner for its business rules. What can be scoped safely?
2. Why is a passing fixture test not automatically evidence of business impact?
3. What fields make an assumption actionable rather than a note?
4. An estimate includes coding effort but excludes security review and customer acceptance. What is the main planning defect?
5. A demo succeeds once but the second run may duplicate an effect. What should happen before acceptance?

<details>
<summary>Show quiz answers</summary>

1. A conditional synthetic/read-only slice that tests a specific assumption, with production data and consequential behavior explicitly excluded until owners and approvals are confirmed.
2. It validates only the fixture behavior exercised. Business impact needs an agreed baseline, representative population, measurement method, and customer-owned interpretation.
3. A named owner, validation evidence/method, due trigger, consequence if false, and fallback or decision gate.
4. It confuses effort with elapsed delivery and omits dependencies/review gates; report remaining effort separately and ask owners about timing.
5. Stop any consequential action, inspect side effects, add and verify safe rerun/idempotency behavior, and update acceptance and recovery criteria before claiming the slice is accepted.

</details>

## Further reading

- [Statement of work template](../../templates/sow.md).
- [Assumptions log template](../../templates/assumptions-log.md).
- [Stakeholder and trust packet from Unit 2](02-stakeholders-and-trust.md).
- [Source and claim discipline](../../SOURCES.md); this chapter uses fictional planning assumptions and makes no external benchmark or vendor claims.
