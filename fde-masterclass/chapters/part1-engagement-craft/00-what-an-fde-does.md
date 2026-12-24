# Chapter 0: What an FDE Does

## Title and Overview

A Forward Deployed Engineer (FDE) works with customers to build software they can use and maintain.

**What does a Forward Deployed Engineer (FDE) actually do?**

A finance team copies payment records between a spreadsheet and a billing system. The engineer watches the work, builds a small improvement and helps the team run it without help.

- **Try this:** Ask the analyst to show a payment they could not match. Find out who can change the matching rule and who checks the result.
- **What success looks like:** You can explain the job in terms of the problem solved, the person who owns the result and the limits of your role.

**Fictional composite:** Ledgerly Freight Finance is the made-up business used throughout the examples.

## Learning Objectives

After this chapter you can:

- Explain the FDE role as a customer-facing engineering function with delivery and product-learning responsibilities.
- Distinguish FDE work from software engineering, solutions architecture, sales engineering, consulting, and support without treating the boundaries as universal.
- Describe a forward-deployed model as a working arrangement and explain why an organization might choose it, without making unsupported claims about its origin.
- Map a customer request into an evidence-seeking build/deploy/feedback loop.
- Recognize engagement success beyond “the demo worked” and identify early signals of failure.
- Produce a role charter and decision log that make ownership, boundaries, and next actions explicit.

## Concept 1: The FDE role and adjacent roles

### Mental model

Follow one payment from the analyst’s screen to the final report. The analyst explains the problem. The data owner explains the record. A developer builds the change. An operator keeps it running. The FDE helps these people agree on the work and checks that the customer can use it safely.

An FDE is still an engineer. They do not replace the customer's decision-makers, security owners, product managers, legal team, or service operators. Their authority comes from technical judgment and an agreed scope, not from being physically present or having a customer badge.

**Diagram 0.1 — FDE work crosses customer workflow, deployed software, and product learning.**

```mermaid
flowchart LR
    U[Customer users and workflow] -->|evidence and constraints| F[FDE]
    P[Product and platform team] -->|supported capabilities| F
    F -->|design and implementation| S[Working software]
    S -->|validated in environment| U
    F -->|repeatable patterns and gaps| P
    G[Customer security and operations] -->|access, controls, ownership| F
    F -->|runbooks and transfer| G
```

#### Monday at the customer — fictional composite

Ledgerly's finance director says, “We need an AI reconciliation tool by quarter end.” The FDE is invited to the first meeting with a developer laptop and a prototype notebook.

- **Tempting wrong move:** accept the AI request as a solution requirement, ask for a database dump, and begin building a matching model before confirming who reconciles what, what “correct” means, or which data the security team permits.
- **Professional move:** ask to observe the current reconciliation workflow, identify the people who approve adjustments, request a synthetic or approved sample, map data owners and access approval, and write a one-page problem hypothesis with explicit unknowns. Then propose a thin end-to-end slice that proves one invoice can be traced from source to review without changing records.
- **Evidence that changes the plan:** if the customer already has a trusted matching engine and the real bottleneck is a manual export approval, prioritize integration and workflow visibility rather than a new model. If the security owner says no production data can leave the customer's network, design around a customer-controlled environment before promising a hosted prototype.

> **Customer Moment**
>
> Finance director: “Can you just make it match the payments automatically?”  
> FDE: “I can test where matching is safe. Before anything changes a record, let's agree what evidence counts as a match, who approves exceptions, and how we can verify the result against your current process.”

### Comparison: adjacent roles

These are common patterns, not universal job descriptions. A small company may combine roles; a large one may split them across several teams. Ask who owns each decision rather than relying on titles.

| Role | Main job | How it overlaps with an FDE | What can go wrong if mixed up |
|---|---|---|---|
| Product or software engineer | Build and maintain software for many users | Writes, tests and fixes production code | A customer-only patch may be left with no product owner. A product engineer may also be expected to lead a customer handoff without enough context. |
| Solutions architect | Plan how systems should fit together | Maps systems and explains design choices | A diagram does not prove the software was built, tested or handed over. |
| Sales engineer | Help a potential customer understand and try the product | Asks technical questions and gives demos | A sales conversation may promise more than the product supports. Check the agreed scope before building. |
| Consultant | Study a problem and recommend or deliver changes | Talks with stakeholders and explains findings | A recommendation alone does not give anyone responsibility for running the software. |
| Support engineer | Diagnose and fix an existing service | Reproduces failures and improves instructions | A new integration may need design and approval that a support ticket does not cover. |
| Forward Deployed Engineer | Work with a customer to build and check a bounded solution | Combines parts of the jobs above | The FDE must not take over sales, security approval, business decisions or the customer’s ongoing support job. |

**A quick responsibility check:** for each task, write who decides, who does the work, who checks the result and who supports it later. If the same person appears in every place, ask whether the team needs another owner or backup.

### Tradeoffs

| Operating choice | Choose it when | Cost if wrong |
|---|---|---|
| FDE embedded with one customer team | Workflow details, approvals, or data meaning are hard to understand remotely, and close collaboration is authorized | More context switching and travel/access overhead; over-embedding can make the engineer a proxy employee or hide reusable product needs |
| FDE shared across several accounts | Work is bounded, customers have capable counterparts, and shared patterns make asynchronous support effective | Slow response and shallow discovery if each engagement needs daily workflow observation |
| Dedicated product engineer with an FDE interface | The solution mostly uses supported product capabilities and customer-specific work is limited to configuration/integration | A handoff between teams can lose context or make the customer repeat discovery unless the artifacts and ownership are explicit |
| FDE personally builds every component | A thin proof is needed quickly and the code is intended to be replaced or upstreamed under an agreed path | “Temporary” glue may become a permanent fork with no tests, security review, or maintainer |

### Failure walkthrough

**What goes wrong:** the FDE starts coding against an assumed CSV export, obtains a one-time sample, and demonstrates a perfect-looking result. In deployment week, IT reveals the real export is SFTP-only, the column order changes by business unit, and finance requires an approval record for each adjustment.

**Detection:** the demo used a hand-selected sample rather than a representative export; no source owner validated the schema; no acceptance criterion described the approval record; the security review was scheduled only after implementation.

**Recovery:** stop expanding the prototype. Document the difference between agreed scope and newly discovered constraints. Ask the data owner for an approved representative sample and a stable interface contract; ask finance to define the approval evidence; ask security/IT to name the deployment and access path. Re-slice the work into ingestion, traceability, and review-only output. Submit a change request if the new requirements change effort or acceptance.

**Prevention:** include user observation, source samples, security/operations review, a vertical slice, and a scope-change path in the engagement plan. A prototype is evidence about a hypothesis, not proof of production readiness.

> **Common misconceptions**
>
> - “FDE means consultant who codes.” The differentiator is not the language used; it is sustained engineering responsibility across customer context, deployed behavior, and product feedback.
> - “The customer asked for it, so it is the requirement.” The request is evidence, not a complete problem definition.
> - “Being embedded means bypassing process.” Embedding should improve understanding of the customer's process, not bypass it.
> - “FDE owns every customer outcome.” The FDE owns agreed engineering work and communication; business decisions, security approval, and ongoing operation have named customer owners.
> - “A working demo is success.” A demo is one piece of evidence. Acceptance, safe deployment, usable workflow, support ownership, and maintainability still matter.

**Lab/artifact:** complete `labs/ch00-role-charter/README.md` and submit `role-charter.md`; validate required headings with `python labs/ch00-role-charter/check.py role-charter.md`.

### Interview questions — role and boundaries

<details>
<summary>Show model answers</summary>

1. **How do you explain an FDE to a product engineer?**  
   An FDE is an engineer who works close to customer workflows and remains involved through discovery, implementation, deployment, and operational learning. The engineer still uses product-quality practices; the extra responsibility is to validate the solution in the customer's actual constraints and feed repeatable needs back to product.

2. **A sales engineer promised a feature that the product does not support. What do you do?**  
   I would not treat the statement as an accepted commitment without checking the signed scope and decision owners. I would capture what the customer understood, what is supported, the impact, and viable alternatives; align with the engagement sponsor and product owner; then communicate the gap and change options early. I would not quietly build an unsupported permanent fork.

3. **When should an FDE say “not yet”?**  
   When a dependency needed for safe or meaningful acceptance is unresolved—for example, no approved data sample, no accountable approver for consequential actions, or no deployment owner. I would name the specific dependency, why it gates progress, the owner and validation plan, and a safe alternative slice that can proceed.

4. **What does an FDE not own by default?**  
   Customer policy decisions, legal interpretations, identity approvals, business acceptance, and post-handover operations do not transfer merely because an FDE is present. The engagement must name the customer owners and define how decisions and support are escalated.

</details>

## Mid-chapter Exercises

There are two exercises in this chapter, placed between concept sections. Complete each before moving to the chapter project; model answers are kept separately under `solutions/ch00/`.

## Mid-chapter Exercise 1: Draw the responsibility boundary

**Description:** A fictional operations sponsor asks you to approve a production service account because the IT queue is slow. The team also expects you to be on call after launch.

**Requirements:** Write a short response that separates your engineering responsibilities from customer approvals and post-launch ownership. State what evidence or named owner is needed to proceed and propose a useful task you can complete while approvals are pending.

**What a good answer contains:** a respectful refusal to bypass the approval process; the least-privilege access request and business justification; a named customer approver; explicit post-launch support boundaries; and a safe offline or synthetic-data task that advances the work.

**Hint:** “I can own the technical request and its test plan; I cannot authorize access on your organization's behalf.”

**Difficulty:** Easy.  
**Model answer:** [Exercise 1 response](../../solutions/ch00/responsibility-boundary.md).

## Concept 2: The forward-deployed model, its rationale, and the build/deploy/feedback loop

### Mental model

“Forward deployed” means working close to the customer’s real problem. It does not always mean working at the customer’s office. The job follows a loop:

1. **Learn:** watch the work and write down what you saw and what you still need to check.
2. **Agree:** choose one useful result, name what is out of scope and say who will check it.
3. **Build:** make a small working part and test it.
4. **Check:** try it in an approved place. If that is not possible, use approved sample data and state the limit.
5. **Hand over:** let the customer try running and recovering it.
6. **Share:** tell the product team what may help other customers and what is specific to this one.

New evidence may send the team back to an earlier step. Agree any change to the work before making it.

This course describes how the FDE role can work today. It does not claim when the role began or which company began it. The exercises use one fictional customer; real job titles and responsibilities vary by organization.

**Diagram 0.2 — Evidence narrows scope; field results inform both customer operations and product.**

```mermaid
flowchart TD
    A[Observe workflow and systems] --> B[Record facts and assumptions]
    B --> C[Agree thin slice and acceptance]
    C --> D[Build with tests and diagnostics]
    D --> E{Approved environment available?}
    E -->|Yes| F[Deploy and validate]
    E -->|No| G[Use approved artifacts and local reproduction]
    F --> H[Train owner and prove recovery]
    G --> H
    H --> I[Record product pattern and customer-specific constraint]
    I --> A
```

#### Monday at the customer — fictional composite

Ledgerly's integration analyst shows that payment reconciliation currently involves exporting a spreadsheet, manually filtering a void status, and emailing a reviewer. The system owner is not in the room. The sponsor asks for an automated agent.

- **Tempting wrong move:** build the requested agent using the spreadsheet and demo a successful write-back.
- **Professional move:** first map what the analyst does, verify which system owns the invoice and payment facts, confirm what “void” means with the data owner, and identify who approves any adjustment. Produce a review-only slice that reads synthetic records, shows sources and unmatched reasons, and records no change. Ask the customer owner to validate the mapping before adding real access.
- **Evidence that changes the plan:** if the customer confirms the spreadsheet is an approved daily source with a named maintainer and the system-of-record API is unavailable, use the spreadsheet as an explicitly bounded input and design provenance. If it is an informal workaround with no owner, prioritize an approved source and do not normalize it into a permanent interface without a decision.

### Why organizations may use this model

This working style can help when a customer’s process is hard to explain in a meeting, systems need to connect in a special way or a product team needs to learn from real use. It does not guarantee success. The product team must act on useful lessons. Both teams must agree who approves access and who supports the result.

There are costs too. Travel takes time. Meetings can interrupt the work. Two teams may build the same fix. A quick customer-specific change may become hard to maintain. Share clear examples with the product team so they can tell a common need from a one-time request.

### Tradeoffs

| Approach | Use it when | Watch out for |
|---|---|---|
| Product team meets customers on a schedule | Most customers use the same product features and connections | A rare but important workflow problem may be missed. |
| FDE works closely with one customer | The team needs to see the real work, data or approval steps | Travel, interruptions and one-off fixes can take over. |
| Partner helps with setup | The customer already has an approved implementation partner | The product team may not hear what happened after delivery. |
| FDE, product owner and customer operator work together | A shared product feature also needs customer-specific setup | Agree who makes each decision, or work can stall. |

### Failure walkthrough

**What goes wrong:** an FDE writes a quick script to translate a customer’s account codes. The pilot works, so the team keeps the script. Later the customer changes a code. Two accounts now appear to be one, and nobody knows who owns the script.

**How to notice:** there is no written mapping, test, owner or change record. The customer rule is mixed into shared code, and nobody watches for a sudden change in match results.

**How to recover:** stop using the risky rule and keep the original records. Tell the customer owner what may be affected. Check the affected results. Write down the mapping and add a test. Ask the product team whether the rule belongs in a shared feature or in a separate customer setting.

**How to prevent it:** label customer-only rules, test them, name an owner and share repeated needs with the product team.

> **Common misconceptions**
>
> - “Forward deployed means always on-site.” The operating model is about proximity to the real workflow; approved remote observation and artifacts can provide that proximity.
> - “This model guarantees product-market fit.” It can improve feedback quality; it does not guarantee that leaders act on feedback or that a local solution generalizes.
> - “Every customer customization is technical debt.” Some are legitimate extensions. The decision should use repeatability, ownership, security, upgradeability, and product direction—not aesthetics.
> - “If a customer has a spreadsheet, it is the source of truth.” A spreadsheet may be evidence or a temporary workflow. Confirm ownership, timing, and authority.
> - “Fast field code can skip normal engineering.” Temporary code still needs an explicit boundary, data handling, tests appropriate to risk, and a removal or productization plan.

**Lab/artifact:** run the role charter exercise and produce an engagement-loop decision log using `labs/ch00-role-charter/README.md`. The exercise is checkable by required headings and explicit ownership of decisions.

### Interview questions — forward-deployed model

<details>
<summary>Show model answers</summary>

1. **Why might a company put engineers close to customers?**  
   To shorten the evidence loop where workflow, data, environment, and policy constraints are hard to infer from a distance. It is valuable only if the work produces a tested outcome and reusable learning; otherwise it can become expensive bespoke consulting.

2. **How do you prevent an FDE team from creating permanent forks?**  
   Keep customer-specific behavior behind documented interfaces or configuration, test it with synthetic fixtures, record an owner and revisit trigger, and send recurring patterns through a product decision process. Define whether a customer adapter is temporary, customer-owned, or supported before handover.

3. **The customer cannot grant production access. How do you continue?**  
   Ask what approved artifacts are available—sanitized logs, schema, sample exports, test tenant, or a minimal reproduction. Build a local reproducer and mark what it cannot prove. Continue discovery and contract testing without asking the customer to bypass controls.

4. **What is an FDE success signal beyond a successful demo?**  
   Agreed acceptance evidence is met, intended users can complete the workflow, failure states are visible and recoverable, a named customer owner can operate the service, and product has a precise reusable learning artifact. The appropriate evidence depends on the scope.

</details>

## Mid-chapter Exercise 2: Choose the first slice

**Description:** A fictional customer requests a “smart” assistant to identify duplicate freight payments. Their source has duplicate rows and unknown time zones; no one has agreed whether the spreadsheet or billing database is authoritative.

**Requirements:** In one page, state the first slice, explicit non-goals, evidence you need, named decision owners by role, and one observable acceptance check. Explain why an automatic write is excluded from this first slice.

**What a good answer contains:** a review-only vertical slice; source identity and row-level lineage; one approved representative input; a human owner for data semantics; explicit assumption about time zone that must be validated; no unsupported accuracy promise; and a follow-on decision gate.

**Hint:** Prove that one source record can be traced to a reviewer decision before optimizing match coverage.

**Difficulty:** Medium.  
**Model answer:** [Exercise 2 first-slice proposal](../../solutions/ch00/first-slice.md).

## Chapter Project: FDE Role Charter and Engagement Loop

### Overview and learning goals

Produce a role charter and a small decision log for a fictional first-week engagement. Demonstrate that you can define what the FDE owns, identify adjacent-role boundaries, and choose a safe first slice based on evidence rather than the customer's solution wording.

### Customer context

Ledgerly Freight Finance wants “an AI tool that automatically reconciles payments.” The finance analyst currently compares a spreadsheet export to an old billing database. The finance director sponsors the work. The billing system owner has not yet confirmed the schema. IT/security controls access to the environment. A reviewer must approve changes to financial records. The production zone is not yet known to permit outbound internet. Use only `world/generated/` synthetic data and the local mock API. Do not use real credentials or connect to real systems.

### Functional requirements

1. Create a role charter that defines FDE responsibilities, decision boundaries, customer owners, escalation route, and handover expectation.
2. Record at least one customer statement, one observation from the supplied scenario, and one assumption as distinct evidence categories.
3. Propose a read-only first slice with data provenance and an explicit acceptance method.
4. Record one product feedback question that distinguishes a reusable product need from a customer-specific constraint.
5. Include a recovery action for unavailable access or a contradictory source-of-truth claim.

### Non-functional requirements

- **Reliability:** the charter remains understandable if the original FDE is absent; include a backup owner and escalation path.
- **Security:** no real data or secrets; no production write; least-privilege access request is described.
- **Performance:** not applicable to this judgment artifact; do not invent a latency target.
- **Operability:** a customer counterpart can identify who runs the next step and what evidence to gather.
- **Auditability:** decisions and assumptions have a date or trigger, owner, and validation path.

### Deliverables and exact file tree

```text
ch00-project/
├── README.md
├── role-charter.md
└── decision-log.md
```

| File | Responsibility and required public content | Must not contain |
|---|---|---|
| `README.md` | Project context, command to validate, and a concise submission checklist | Secret values, customer data, or claims that validation proves real-world correctness |
| `role-charter.md` | Sections: engagement, purpose, FDE owns, FDE does not own, customer decision owners, workflow boundaries, first slice, access/deployment boundary, escalation, handover, evidence categories, review trigger | Unapproved authorization, implied production write access, or personal data |
| `decision-log.md` | Dated decisions, alternatives, evidence, owner, validation, and reconsideration trigger | Decisions presented as facts without an owner or evidence |

### Step-by-step guide

1. Read the fictional context and list what is stated versus observed versus unknown.
2. Identify the customer roles needed for business acceptance, source semantics, security approval, and ongoing operation.
3. Draw the ownership boundary: FDE execution, customer decisions, product decisions, and operations after handover.
4. Choose the smallest read-only slice that can test traceability and reviewer usefulness.
5. Write the charter in direct, decision-oriented language; name owners by role if a fictional individual is not specified.
6. Record the conditions that would change your approach, such as the spreadsheet being formally governed or production access being disallowed.
7. Run the lab checker against `role-charter.md`; fix every missing section and ask a peer to review whether ownership is unambiguous.

### Acceptance criteria

Run from the course root:

```bash
python labs/ch00-role-charter/check.py ch00-project/role-charter.md
python -m unittest discover -s labs/ch00-role-charter/tests -v
```

Expected output for the validator is `Role charter check passed: required sections and boundaries present`. The test command must exit successfully. The decision log must show separate statement/observation/assumption entries; a human reviewer checks this distinction because wording alone cannot prove the evidence source. No production data, credentials, or write action may appear.

### Scoring rubric

| Criterion | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Problem understanding | Repeats “build AI reconciliation” | Mentions workflow but assumes its meaning | Separates stated request, observed workflow, and unknowns | Identifies decision-changing evidence and explains how it changes the slice |
| Scope and ownership | No boundaries or owners | Some roles named, decisions unclear | FDE/customer/product/operations boundaries are explicit | Escalation and handover are designed to work when the FDE is absent |
| Correctness and evidence | Assumptions stated as facts | Evidence categories exist but are mixed | Statements, observations, assumptions and validation are distinct | Decisions include confidence, owner, and revisit condition |
| Data and reliability | Proposes automatic write or ignores lineage | Mentions read-only but not traceability | First slice is read-only and traceable with a recovery path | Failure and contradictory-source handling are observable and reviewable |
| Security | Requests broad access or includes secret material | Says “follow security” without a request plan | Least-privilege request and approval owner are named | Work can proceed using approved synthetic/artifact evidence while access is pending |
| Communication | Vague or blame-oriented | Understandable but no action owner | Concise, respectful, decision-oriented | Adapts message to users, sponsor, security, and product with clear next actions |
| Handover quality | FDE remains sole owner | Names an operator but no backup | Customer owner, backup, escalation and evidence are recorded | Includes a transfer/recovery check and explicit support boundary |

### Self-review checklist

- What would the finance analyst be able to do on day one with this charter?
- What happens at 3 a.m. if the FDE is unavailable and a source is missing?
- Who can approve access, who can approve a financial adjustment, and who accepts the outcome?
- What would the customer's security lead ask first?
- Can the work continue safely if production access is delayed?
- Have I labelled the spreadsheet as a source only if an owner confirms its authority?
- Is the first slice useful even if no LLM is used?
- Could another engineer understand the decision log without asking me what I meant?

### Stretch goals

1. Add a stakeholder map showing power/interest and one trust-building action for each role.
2. Draft a short executive update explaining why the first slice is read-only and what decision unblocks the next phase.
3. Write an ADR comparing a customer-hosted deployment with a locally tested prototype; cite only verified constraints from the fictional scenario.

### Reference solution

The exact required project tree is reproduced in `solutions/ch00/project/`. Compare the artifact content and reasoning, not merely the wording; alternative choices are acceptable when they preserve safe boundaries and explain their evidence.

## Recap

- An FDE is accountable for agreed engineering outcomes across customer context and deployed behavior, not every decision in the customer's organization.
- Titles overlap; determine decision owner, executor, accepter, and operator for each task.
- Customer requests are discovery evidence, not complete requirements.
- Close customer proximity is valuable when it improves evidence and validation; it is costly when it produces isolated one-off systems.
- A demo proves only what its data, environment, and acceptance checks actually exercise.
- No production access is not permission to bypass controls; use approved artifacts and label limitations.
- A read-only, traceable first slice can reduce uncertainty before consequential automation.
- Field learning must be routed to product with evidence and a reuse hypothesis.

## Self-check Quiz

1. A sponsor says “build the AI” but the finance reviewer cannot explain what counts as a match. What should the FDE do next?
2. What are four distinct ownership questions to answer for an engagement task?
3. What makes a customer-proximate FDE model useful, and what cost should the team watch?
4. The mock demo works, but production access is delayed. What can you validate, and what must remain unclaimed?
5. A deployed customer-specific mapping has no test and merges two customers. What signals help detect the defect, and what is the first recovery priority?

<details>
<summary>Show quiz answers</summary>

1. Observe and document the workflow, identify the data and business decision owner, record the match rule as unknown, and propose a read-only slice until acceptance is defined.
2. Who is accountable for the decision, who executes, who accepts the outcome, and who operates it after handover.
3. It can shorten the evidence loop when workflow, data, approvals, or deployment constraints are hard to infer remotely. Watch context-switching, one-off forks, and the cost of embedding.
4. Validate against approved synthetic or sanitized artifacts, local reproductions, and contract tests. Do not claim production integration, access controls, operational behavior, or customer acceptance that were not observed.
5. Detect through missing mapping provenance/tests, changed match counts, reconciliation differences, or customer reports. First stop or isolate the unsafe behavior, preserve evidence, assess affected outputs, and communicate with the named owner before replaying corrected data.

</details>

## Further reading

- [SOURCES.md — FDE role and history](../../SOURCES.md#fde-role-and-history): no origin chronology is asserted in this chapter. The sources section explains the verification requirement before adding historical claims.
- [STYLE.md — case-study and source discipline](../../STYLE.md): course-wide standards for evidence, scenarios, and sourcing.
- [World interface v1](../../world/README.md): synthetic fixture and local mock-service contract.
