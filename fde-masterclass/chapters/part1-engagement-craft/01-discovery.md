# Chapter 1: Discovery — Find the Work Behind the Request

## Title and Overview

Discovery is the disciplined process of learning what work people are trying to accomplish, how they do it now, what can fail, and which constraints shape a useful solution. It is not a meeting whose purpose is to collect feature requests. The output is evidence: a workflow description, an underlying-need hypothesis, source and ownership facts, open questions, risks, and assumptions that have owners and validation plans.

This chapter focuses on discovery technique. You will practice interviewing users and gatekeepers, asking about workflow/data/volume/failure impact/ownership, observing real use, using five-whys and jobs-to-be-done prompts without treating them as scripts, spotting red flags, and producing durable notes. It is the first step in the engagement lifecycle; scoping is covered in Chapter 3.

**Fictional composite:** Ledgerly Freight Finance manually reconciles payments from a billing database, a spreadsheet export, and a payment processor. All story participants and records are fictional.

## Learning Objectives

After this chapter you can:

- Separate the customer's stated request from observations and an underlying-need hypothesis.
- Use open, neutral questions to reconstruct a current workflow and its exceptions.
- Apply five-whys and jobs-to-be-done framing as inquiry tools without leading the witness.
- Interview users, data owners, IT/security gatekeepers, and sponsors for their different evidence.
- Observe real usage safely and record what people do rather than what they say they do.
- Identify discovery red flags and turn uncertainty into owned, testable assumptions.
- Produce discovery notes and an assumptions log that another engineer can act on.

## Concept 1: Stated problem vs underlying need

### Mental model

A request is a proposed intervention. Discovery tests the problem model underneath it. The user may accurately describe pain and still propose a solution that does not address the bottleneck. Do not “correct” the customer based on intuition; gather evidence that lets both sides update their understanding.

A useful note format labels each item:

- **Statement:** what a participant said, ideally with role and context.
- **Observation:** what you directly saw in an approved environment or artifact.
- **Assumption:** a belief used to plan work that has not been validated.
- **Decision:** an authorized choice, with decision owner and date.
- **Question:** an unknown that could change scope, safety, or design.

**Diagram 1.1 — Turn the request into a testable problem model.**

```mermaid
flowchart LR
    R[Stated request] --> Q[Neutral questions]
    Q --> O[Workflow and artifact observations]
    O --> H[Underlying-need hypothesis]
    S[Statements from distinct roles] --> H
    H --> T[Validate with a small evidence test]
    T -->|supported| N[Scope candidate]
    T -->|not supported| H
    U[Unknowns and assumptions] --> T
```

#### Monday at the customer — fictional composite

The finance director says, “We need a chatbot that closes reconciliation faster.” The analyst mentions that reconciling totals takes a long time. A quick screen share, with permission, shows the analyst spends most of the morning waiting for a spreadsheet that arrives inconsistently and then manually resolving unmatched rows.

- **Tempting wrong move:** translate the director's noun (“chatbot”) into a backlog item and demo a chat interface against a hand-written sample.
- **Professional move:** ask what “closes faster” means, observe one cycle, capture when the export arrives, identify which rows require judgment, and ask the analyst what happens after an exception is found. Write a hypothesis: “The largest observed delay may be late source data and exception follow-up, not the arithmetic.” Ask the analyst and process owner to validate it using a representative cycle.
- **Evidence that changes the hypothesis:** if the export arrives on time and exceptions clear quickly, but staff spend most time searching policy documents, retrieval may be a more relevant slice. If the timing data is unavailable, do not report a quantified bottleneck; record the assumption and propose a low-cost way to measure it.

> **Rule of Thumb**
>
> Ask for the most recent concrete example before asking what “usually” happens. A specific exception reveals actors, tools, delays, and workarounds that a generic answer can hide.

### Questioning techniques

#### Current-workflow reconstruction

Ask the person to walk through a recent real or safely simulated instance from trigger to completion:

- What starts the work? How do you know it is ready?
- What do you open first? What information do you copy or compare?
- Which step requires judgment, and what evidence supports the decision?
- What happens when a value is missing, duplicated, late, or disputed?
- Who is asked for help? How long does the work wait, and where is that visible?
- What is the final output, who accepts it, and what happens next?
- What workaround do experienced people use that a new person might not know?

Avoid jumping from an answer to a solution. Reflect back the workflow in the participant's terms and ask them to correct it. Ask permission before observing screens or handling files; follow the customer's policy for recording, screenshots, and data.

#### Five whys — a probe, not a ritual

Start from a specific pain and ask “what causes that?” repeatedly until you reach a controllable process or system condition. Five is a mnemonic, not a quota. Stop when the answer becomes speculative, repetitive, or outside the interviewee's knowledge. Find another owner rather than pressuring them to guess.

Example:

1. “Why does the close take longer than planned?” — “We wait for exceptions.”
2. “What makes an exception wait?” — “The payment reference doesn't match our invoice ID.”
3. “What do you do then?” — “Search the processor portal and email the account team.”
4. “What information helps resolve it?” — “Usually the remittance note, if it arrived.”
5. “Who owns that note and when does it arrive?” — “I'm not sure; the customer operations team may know.”

The fifth answer is not a root cause; it is a handoff to a new interview. Do not infer that adding fuzzy matching is the answer until the note ownership and identifier behavior are understood.

#### Jobs-to-be-done framing

Ask what progress a person is trying to make in a circumstance, not only which feature they want. A practical prompt is: “When [situation], I need to [progress], so I can [desired outcome], despite [barrier].” Treat this as a draft summary that the interviewee can correct, not a universal theory or a substitute for workflow observation.

For example: “When a payment cannot be linked during close, I need to see the likely invoice and the evidence behind it, so I can resolve or escalate it before approval, despite inconsistent references.” Validate each clause: situation, task, outcome, barrier, and who can accept the result.

### Interviewing users, owners, and gatekeepers

Different roles can describe different parts of the truth. Ask each role questions aligned to what they know and own.

| Interviewee | Useful questions | What not to assume |
|---|---|---|
| Frontline user | Walk me through the last case; where did you wait; what do you double-check; what do you do when the system is wrong? | That their workaround is officially supported or that they can approve a process change |
| Process owner/sponsor | Which outcome matters; who accepts it; what is the impact of delay/error; what decisions can be made this week? | That they see exception handling or have authority over IT/security |
| Data/system owner | Which system owns each field; how are deletes/updates represented; what is the supported interface; what changes without notice? | That a table name or export column fully explains business meaning |
| IT/security gatekeeper | What data classification applies; where can components run; what access path and evidence are required; what is the review lead time/process? | That security is a late-stage approver who can be “worked around” |
| Legal/privacy/compliance contact | What internal review is needed for this use and data; what commitments already apply? | That an engineer can interpret legal obligations without the authorized team |
| Operations/support owner | What alerts are actionable; who responds; what recovery and maintenance can they perform? | That a successful pilot automatically gives them capacity or ownership |

Use open prompts before leading prompts. Ask “What happens when the file is late?” before “Do you want a notification?” If a participant says “always,” “never,” or “everyone,” ask for a recent example and a counterexample. Ask permission for sensitive topics and explain why you need the information.

### Tradeoffs

| Technique | Choose it when | Cost if misused |
|---|---|---|
| Open-ended interview | You need unprompted workflow context and participant language | Can become unfocused unless you time-box and summarize decisions |
| Structured question bank | Many roles or sites must be compared consistently | Rigid questions can miss local exceptions and discourage useful stories |
| Five-whys | A concrete failure or delay has a traceable chain of causes | Repeated “why” can sound accusatory or push someone to speculate |
| Jobs-to-be-done summary | You need to synthesize desired progress and context across interviews | A polished sentence can be mistaken for validated evidence |
| Direct observation | The workflow is tacit, multi-tool, or differs from written process | Privacy, consent, observer effect, and access constraints must be handled |
| Artifact review | Schema, logs, tickets, forms, or exports can confirm behavior across time | Artifacts may be stale, selected, incomplete, or contain sensitive data |
| Survey | You need a broad signal from many users after concepts are clear | Weak for discovering a workflow or explaining why exceptions happen |

### Failure walkthrough

**What goes wrong:** the FDE interviews only the sponsor, who says all invoices use one stable identifier. The first integration run reveals several business units use different references and one spreadsheet was manually edited before upload.

**Detection:** the source-to-target mapping has values with no owner, the data sample was supplied by one person, duplicate and blank rates differ from the demo, and frontline users describe unrecorded repair steps.

**Recovery:** pause any automatic match decision. Ask for an approved, representative sample across the affected business units and an analyst walk-through. Preserve raw identifiers, label inferred mappings, quarantine ambiguous records, and have the data/process owners approve the field semantics. Update assumptions and scope before proceeding.

**Prevention:** interview at least one user, one accountable process owner, the data owner, and the security/IT gatekeeper when the work touches their domains. Review samples from more than one relevant time or business unit if the workflow varies; do not assume a sample is representative without evidence.

> **Common misconceptions**
>
> - “Five whys always finds the root cause.” It finds a candidate chain; each answer may be incomplete or owned by another role.
> - “The sponsor is the user.” A sponsor can authorize priorities while frontline users understand exceptions.
> - “A transcript is discovery.” A transcript is evidence. Discovery also requires synthesis, validation, ownership, and decisions.
> - “Ask what feature they want.” Ask what they are trying to accomplish, what they do now, and what evidence would make the result acceptable.
> - “Observation means screen recording.” Observation can be a consented walkthrough, a sanitized artifact, or a live demonstration without recording.
> - “More interviews always mean better discovery.” Interviews without a hypothesis, diverse roles, or a decision path can consume time without reducing uncertainty.

**Lab:** [Scripted discovery interview lab](../../labs/ch01-discovery/README.md). Extract needs, facts, unknowns, risks, and assumptions from the supplied transcript. Compare your findings with the [discovery notes](../../solutions/ch01/project/discovery-notes.md) and [decision](../../solutions/ch01/project/discovery-decision.md).

### Interview questions — discovery framing

<details>
<summary>Show model answers</summary>

1. **A director asks for an LLM assistant. What is your first move?**  
   Ask for a recent workflow example and observe or reconstruct it with a user. Capture the request as a statement, identify the outcome and failure cost, and test whether the proposed assistant addresses the observed bottleneck.

2. **When should you stop asking five-whys questions?**  
   When the next answer is outside the interviewee's knowledge, speculative, repetitive, or points to a different owner. Record the open question and interview the person who can validate it rather than forcing a root-cause story.

3. **What distinguishes a statement from an observation?**  
   A statement is what a participant reports; an observation is what the FDE directly saw in a workflow or artifact. Both are useful but have different provenance and confidence.

4. **The data owner cannot provide a production sample. How do you proceed?**  
   Ask for approved synthetic/sanitized data, schema, a test environment, or specific logs. Build a local reproducer and state what it does not prove. Do not request a control bypass or claim production validation.

</details>

## Mid-chapter Exercises

### Exercise 1: Write the next five questions

A fictional analyst says: “The processor export is always wrong, so I fix it in Excel and then send it to accounting.” Draft five neutral follow-up questions that discover the most recent example, what “wrong” means, how a fix is made, who owns the rule, and how accounting accepts the result.

- **Requirements:** at least one question about the artifact/data, one about an exception, one about ownership, one about impact, and one about acceptance. Avoid leading language that presupposes a defect or solution.
- **A good answer contains:** concrete episode first; clear separation of report vs fact; no blame; an explicit next owner if the analyst does not know.
- **Hint:** Ask them to show a safe, approved example and talk through the last edit.
- **Difficulty:** Easy.
- **Model answer:** [Discovery follow-up questions](../../solutions/ch01/exercise-questions.md).

## Concept 2: Data, volume, failure cost, ownership, and red flags

### Mental model

A discovery conversation is incomplete until you know what data moves, how often, at what scale, who owns its meaning, and what happens when it is late or wrong. “Volume” does not need an exact number on day one, but an estimate must name its source and uncertainty. “Failure cost” is not only money: it may be delayed close, duplicate work, incorrect approval, audit burden, or loss of user trust. Ask the customer to characterize impact; do not invent a dollar value.

**Diagram 1.2 — A small set of evidence dimensions exposes hidden dependencies.**

```mermaid
flowchart TD
    W[Workflow and trigger] --> D[Data sources and fields]
    D --> V[Volume, cadence, variation]
    V --> F[Failure modes and consequence]
    F --> O[Owners and decision rights]
    O --> C[Constraints and approvals]
    C --> A[Assumptions and validation plan]
    A --> W
```

### A practical discovery question bank

Use only questions relevant to the engagement. Note answers, source, confidence, and follow-up owner.

**Workflow and users**
- What event starts the process? What makes work “ready”?
- Who does each step? What work is manual or duplicated?
- What does a new or backup operator find difficult?
- Which exceptions require judgment, and what evidence is consulted?
- What final decision or artifact is produced? Who accepts it?

**Data and systems**
- Which systems and exports are involved? Who owns each source?
- Which identifier links records? Is it stable across sites, time, and corrections?
- How are missing values, corrections, duplicates, deletes, and late records represented?
- Can we see an approved representative example, schema, and failure example?
- What data classification and retention rules apply? Which team confirms them?

**Volume and timing**
- How many records or files are typical and peak? Over what period?
- How often does each source change? What is the latest acceptable freshness?
- What is the largest backfill or replay expected?
- Do volumes vary by close, site, business unit, or season?
- If the answer is unknown, who can measure a sample and by when?

**Failure cost and recovery**
- What is the last failure or delay? How was it detected?
- What decision is delayed or wrong when this fails? Who is affected?
- What is reversible? What requires approval or formal correction?
- How do operators recover, reconcile, or replay safely today?
- Which failure is most important to detect before the next run?

**Ownership and constraints**
- Who approves business rules, access, deployment, and production changes?
- Who can provide data definitions and confirm source authority?
- What approval chain, change window, and test environment exist?
- Where can data and services run? Is outbound internet restricted?
- Who owns operations, alerts, secrets, upgrades, and support after handover?

### Red flags: signals to pause and validate

| Signal | Why it matters | Next discovery move |
|---|---|---|
| “We need it to be 100% accurate” with no definition of correct | No measurable acceptance exists for ambiguous cases | Ask for case categories, acceptable review path, and who decides correctness |
| No one can name the system-of-record owner | Mapping and reconciliation authority are unclear | Ask sponsor to assign a decision owner; keep output read-only |
| Only a polished sample is available | Happy-path bias can hide defects | Request an approved representative and failure sample; label sample-selection limits |
| “Security will sign off later” | Deployment boundary may invalidate the design | Introduce gatekeeper now and ask for review sequence and data classification owner |
| User workaround changes source records with no audit | Existing process may have hidden side effects | Observe with permission, preserve raw evidence, ask process owner what record is authoritative |
| No operator or support owner after launch | A deployed system can become abandoned or unsafe | Make ownership and support a scope dependency; propose training and transfer criteria |
| Customer asks for broad credentials or a policy bypass | Unsafe access and unclear accountability | Decline bypass; request the least privilege through approved process and continue with allowed evidence |
| Different roles give conflicting definitions | Multiple workflows or unrecorded policy differences | Write each definition with provenance; facilitate an explicit decision rather than averaging |

### Observation and artifact review

Observe the task as close to reality as policy allows. Request consent, agree what may be viewed or retained, and avoid capturing sensitive data unless explicitly approved and necessary. You can learn from a screen-share walk-through, a redacted export, a test environment, a sample schema, or a sequence of timestamps. Record your own inference separately from the artifact.

When observing, note:

- What is the starting state and the completion signal?
- Which tool/window or file is used at each step?
- Where does a human copy, transform, retry, or ask another person?
- What does the user check before trusting the result?
- What changes if the source is missing, late, duplicated, or inconsistent?
- What did the written procedure omit?

Do not record screen or audio by default. Follow customer policy and obtain explicit consent. If you cannot observe, state that the workflow model comes from interview/artifact evidence and identify the uncertainty.

### Assumptions log and discovery notes

An assumption is not a fact with cautious wording. It is an explicit risk to the plan, with someone responsible for validating it. Every assumption must include:

- ID and clear statement.
- Why it matters and what decision depends on it.
- Evidence already available and confidence.
- Named owner (a role is acceptable when a person is not yet assigned).
- Validation action and acceptable evidence.
- Due date or trigger and current status.
- Consequence and fallback if the assumption is false.

Use the supplied templates: [`templates/discovery-notes.md`](../../templates/discovery-notes.md) and [`templates/assumptions-log.md`](../../templates/assumptions-log.md). Write one idea per item. Avoid vague assumptions such as “data is good”; use “payment export includes a stable invoice reference for each settled row; owner: processor integration owner; validate by profiling an approved sample and tracing exceptions.”

### Tradeoffs

| Discovery method | Choose it when | Cost if wrong |
|---|---|---|
| Observe live workflow | Approved access and the user can demonstrate safely | Privacy exposure or observer bias if consent and data boundaries are ignored |
| Review redacted artifacts | Live access is restricted or historical evidence matters | Redaction may remove relationships needed to understand behavior |
| Ask for synthetic representative data | Real data is prohibited or not yet approved | Synthetic examples may not preserve dirty edge cases; confirm which constraints were retained |
| Interview multiple roles | Rules or handoffs cross team boundaries | Scheduling overhead; without a clear question, interviews can become repetitive |
| Start a pilot with explicit measurement | The hypothesis is sufficiently bounded and reversible | A poorly selected cohort or no baseline produces inconclusive results |
| Pause for an owner decision | The unknown affects correctness, access, or consequential action | Schedule delay; mitigate by continuing safe tasks and setting a decision date |

### Failure walkthrough

**What goes wrong:** the analyst says there are “about a few thousand” rows, so the FDE designs a daily full reload. Later, a month-end file contains far more rows, contains corrections to previous dates, and arrives after the scheduled job. The job times out and misses late records without alerting.

**Detection:** no one asked for peak and backfill size; the watermark was based on event date rather than arrival/update time; the system only alerts on process failure, not on missing expected input.

**Recovery:** stop claiming completeness. Capture the source batch identifier and arrival times; compare processed and delivered counts; replay from an agreed safe boundary using idempotent logic; report the exact period and records still under review. Ask the source owner to confirm correction/late-arrival behavior and agree a completeness signal.

**Prevention:** ask for typical and peak volume, cadence, retention, backfill, late data, and silence expectations; if figures are estimates, record owner and validation plan. Instrument for both failure and absence of expected data.

> **Common misconceptions**
>
> - “A rough number is good enough.” It may be enough to begin, but design decisions must preserve uncertainty and include a way to validate peaks and replay.
> - “Failure cost is only a dollar figure.” Delayed decisions, staff rework, audit effort, and customer trust are also consequences; ask the owner to characterize them.
> - “The most senior person knows the workflow.” Senior stakeholders often know goals and constraints; users and operators know exceptions and recovery.
> - “Conflicting answers mean one person is wrong.” They may describe different business units, times, permissions, or meanings. Preserve the difference until an owner resolves it.
> - “Assumptions are just project-manager paperwork.” An assumption without an owner can silently become an implementation fact.

**Lab:** use the transcript set to produce a discovery note, assumptions log, and risk list; see the lab README and its deterministic checks. The lab uses fictional text only and no model.

### Interview questions — evidence, data, and risk

<details>
<summary>Show model answers</summary>

1. **What questions do you ask before sizing a data integration?**  
   Source/interface owner, fields and identifiers, typical/peak volume and cadence, update/delete/correction semantics, late arrivals, allowed backfill, failure detection/recovery, security classification, and who accepts completeness. Unknown numbers become owned measurements, not guessed commitments.

2. **How do you handle two stakeholders who disagree about a system of record?**  
   Record each position with role and evidence, identify which fields and decisions are disputed, avoid silently choosing a winner, and ask the accountable process/data owner to decide. Keep the slice read-only or quarantine affected fields until the decision is explicit.

3. **A customer will not share a real export. Is discovery blocked?**  
   Not necessarily. Ask for approved schemas, synthetic or redacted examples, a test tenant, counts, or a guided walkthrough. State which properties the substitute does not preserve and which production claims remain unverified.

4. **What makes an assumption actionable?**  
   It is specific, tied to a decision, owned by a named role/person, has a validation step and due date/trigger, and includes a fallback if false.

</details>

### Exercise 2: Convert unknowns into an assumptions log

The customer says the finance spreadsheet “arrives each morning,” the payment API has “all transactions,” and the security team will “probably allow the service to call out.” Write three separate assumptions. For each, name its owner role, validation plan, due date/trigger, and what changes if false.

- **Requirements:** do not present the three statements as verified facts. Make the data completeness assumption distinct from the timing assumption; name the security decision owner rather than deciding for them.
- **A good answer contains:** measurable validation evidence, source ownership, a safe interim behavior, and a trigger before an acceptance promise depends on the assumption.
- **Hint:** “All transactions” needs a definition: settled, pending, refunded, reversed, or something else?
- **Difficulty:** Medium.
- **Model answer:** [Assumptions log response](../../solutions/ch01/assumptions-log.md).

## Chapter Project: Discovery Packet from a Scripted Interview

### Overview and learning goals

Turn the supplied fictional transcript into an evidence-grounded discovery packet. Show how you would move from stated request to a testable need hypothesis without turning guesses into requirements.

### Customer context

Ledgerly Freight Finance (fictional) is exploring ways to reduce manual payment reconciliation. The scripted transcript includes a finance sponsor, analyst, data owner, and security/IT gatekeeper. The transcript is intentionally incomplete and includes inconsistent stakeholder statements. Use no external company data or credentials.

### Functional requirements

1. Produce discovery notes with separate customer statements, direct observations, assumptions, decisions, and open questions.
2. Reconstruct the current workflow, including trigger, steps, exception handling, approval, and completion signal.
3. State an underlying-need hypothesis and list evidence that supports and could disprove it.
4. Record at least five assumptions, each with an owner role, validation plan, trigger/date, and fallback.
5. Identify at least four risks, each with an owner and mitigation.
6. Recommend a first discovery slice and list explicit non-goals; do not specify an unapproved production write.
7. Create a stakeholder map with role, concern, influence/interest, next trust-building action, and communication route.

### Non-functional requirements

- **Reliability:** another engineer can follow the packet without asking the author to decode shorthand.
- **Security:** only the provided fictional transcript is used; no raw secrets or real data.
- **Performance:** not applicable to a written discovery packet; do not invent target throughput.
- **Operability:** every proposed next action has an owner role and a completion signal.
- **Auditability:** each important claim records its source (speaker/time or artifact); assumptions remain visibly unvalidated until evidence is added.

### Deliverables and exact file tree

```text
ch01-discovery-project/
├── README.md
├── discovery-notes.md
├── assumptions-log.md
├── stakeholder-map.md
└── discovery-decision.md
```

| File | Responsibility and required content | Must not contain |
|---|---|---|
| `README.md` | Context, exact validation command, and self-review checklist | External claims not sourced in course or credentials |
| `discovery-notes.md` | Use every heading from `templates/discovery-notes.md`; cite transcript speaker/turn label for statements | Assumptions stated as observations or fabricated customer quotes |
| `assumptions-log.md` | Use every heading from `templates/assumptions-log.md` for each assumption, with owner and validation | Assumptions without an accountable owner or unsupported certainty |
| `stakeholder-map.md` | Use every heading from `templates/stakeholder-map.md`; distinguish actual role evidence from inferred power/interest | Personal information beyond fictional role labels |
| `discovery-decision.md` | Need hypothesis, supporting/disconfirming evidence, first slice, non-goals, risks with owners/mitigations, and next decision gate | Scope promises without acceptance owner or authority |

### Step-by-step guide

1. Read the full transcript and annotate each claim with speaker role and whether it is a statement, observation, or assumption.
2. Reconstruct the current workflow in the order events occur. Mark any step not evidenced in the transcript as unknown.
3. Identify where the sponsor, user, data owner, and gatekeeper agree and where their accounts differ.
4. Write a one-sentence underlying-need hypothesis. Add at least one fact that supports it and one observation/question that could disprove it.
5. Build the assumptions log. Make each assumption testable by a named role and a concrete artifact, observation, or decision.
6. Build the stakeholder map and choose a communication action for each role.
7. Recommend a safe first slice and state non-goals. Identify what must be decided before any write capability or performance promise.
8. Run the lab checker, then conduct a peer review using the rubric. Revise unclear claims before treating the packet as complete.

### Acceptance criteria

Run from course root:

```bash
python labs/ch01-discovery/check.py solutions/ch01/project
python -m unittest discover -s labs/ch01/tests -v
```

Expected output:

```text
Discovery packet check passed: required artifacts and ownership fields present
```

Tests must pass for both a complete model packet and a deliberately incomplete assumption. The checker validates headings and ownership field presence; a peer must separately verify that each assumption's plan can actually produce evidence. No production access or external research is required.

### Scoring rubric

| Criterion | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Problem understanding | Repeats requested solution | Names workflow but presents a guess as fact | Separates request, evidence, hypothesis, and unknowns | Includes disconfirming evidence and updates the recommended slice accordingly |
| Scope and ownership | No boundary or decision owner | Some goals/roles named but acceptance or non-goals unclear | First slice and non-goals are explicit; decision owners are named | Gate criteria and fallback path prevent unresolved assumptions becoming commitments |
| Correctness and evidence | Claims unsupported or fabricated | Source labels incomplete | Important claims trace to transcript roles/turns | Confidence, contradiction, and evidence limits are explicit and useful |
| Data handling | Ignores source semantics | Mentions sources but not completeness/late/error behavior | Captures source owners, identifiers, timing, exceptions, and authority questions | Proposes validation that distinguishes data defect from workflow/policy disagreement |
| Reliability | No recovery or missing-input consideration | Notes failure but no detection or owner | Records failure consequence, detection, mitigation, and owner | Identifies silence/late-data risks and a safe continuation/recovery plan |
| Security | Assumes permission or asks to bypass | Mentions gatekeeper but too late or vaguely | Gatekeeper and approved access path are included in discovery | Work can proceed with approved artifacts and explicitly bounded claims while access is pending |
| Communication | Blaming or ambiguous | Readable but lacks decisions/actions | Neutral, concise, owner/date/action oriented | Adapts next action to each stakeholder and surfaces bad news early |
| Handover quality | No future owner | Names an operator but no operational needs | Captures service owner, backup, support boundary, and training questions | Validates that the operator can recover and maintain the future system before expanding scope |

### Self-review checklist

- Which items are direct observations versus stakeholder statements?
- What fact would disprove my need hypothesis?
- Whose account of the workflow is missing?
- Does every assumption have an owner and validation plan?
- Did I ask for peak/late/backfill behavior, or only average volume?
- Who confirms the data's meaning and the source of truth?
- What happens when the export is empty, delayed, duplicated, or incomplete?
- What would the security team ask before granting access?
- What can proceed if access is denied or delayed?
- Which decisions are explicitly not made by the FDE?

### Stretch goals

1. Add a discovery interview plan for the next two roles, with purpose, 6–8 neutral questions, and the decision each interview informs.
2. Turn a contradictory stakeholder statement into an ADR candidate with two options and a decision owner.
3. Create a test-data request that asks for enough variation to expose known dirty-data categories without requesting unnecessary sensitive fields.

### Reference solution

The reference packet is in `solutions/ch01/project/` and matches the file tree above. It is one plausible answer; preserve the reasoning and evidence boundaries rather than copying wording.

## Recap

- A customer's requested feature is a hypothesis about a solution, not proof of the underlying need.
- Reconstruct the last real workflow, including exceptions, handoffs, approval, and completion.
- Five-whys and jobs-to-be-done prompts guide inquiry; they do not mechanically prove root cause.
- Ask users, owners, gatekeepers, and operators about the decisions they can actually observe or make.
- Volume, cadence, peak, late-arrival, and backfill details shape feasible integration design.
- Failure cost includes operational, decision, audit, and trust impact; ask the customer to characterize it.
- Statements, observations, assumptions, decisions, and questions have different provenance.
- Every assumption needs an owner, validation evidence, trigger, and fallback.
- Security, data, and operations discovery starts before deployment week.

## Self-check Quiz

1. The sponsor says “we need a chatbot,” while the analyst says the biggest delay is waiting for a file. What evidence do you gather before proposing the first slice?
2. When does a five-whys conversation become counterproductive, and what should you do next?
3. The API owner reports that all payments are included, but the analyst says refunds are missing. How do you record and resolve this conflict?
4. A daily file is absent, but the import job exits successfully. What discovery question should have exposed this risk, and what signal should the future pipeline provide?
5. What fields make an assumption log item actionable?

<details>
<summary>Show quiz answers</summary>

1. Observe/reconstruct the current cycle with the analyst, inspect an approved representative file and arrival timing, learn how exceptions are resolved, and ask the process owner what outcome is accepted. Then test a bounded hypothesis; do not assume chatbot or file ingestion is already the answer.
2. Stop when the next answer is speculative, repetitive, or outside the interviewee's authority. Record the gap and interview the relevant owner with a concrete artifact or example.
3. Keep both claims with role/source, define “payment” and the relevant lifecycle states, inspect an approved sample or test endpoint, and ask the accountable data/process owner to confirm completeness. Keep disputed records out of automatic decisions meanwhile.
4. Ask whether an input is expected on every schedule and how silence is detected, who owns delivery, and what late/empty means. The service should report expected-vs-arrived batch status and alert an owner when an expected file does not arrive by its agreed threshold.
5. Specific statement, why it matters, current evidence/confidence, owner, validation plan and evidence, due date/trigger, status, and fallback if false.

</details>

## Further reading

- [Discovery notes template](../../templates/discovery-notes.md).
- [Assumptions log template](../../templates/assumptions-log.md).
- [Sources and claim discipline](../../SOURCES.md); this chapter introduces no unsourced historical or vendor behavior claims.
- [World interface v1](../../world/README.md) for deterministic fictional integration fixtures.
