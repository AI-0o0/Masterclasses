# Chapter 26: Security and Compliance in Practice

## Title and Overview

**How do you answer a security question you cannot prove?**

A buyer asks if production backups stay in an approved region. You have a diagram of the test system. The buyer needs evidence about a different system.

- **Try this:** Write down the exact claim, which system the document covers and who can check the missing part.
- **What success looks like:** You can give an honest answer and route legal or compliance decisions to the right people.

**Fictional customer:** Slate Benefits asks, “Answer yes to the entire questionnaire.”

## Learning Objectives

After this chapter you can:

- Match each claim to the system its evidence covers.
- Identify who can review legal and security questions.
- Explain what is still missing before a change can proceed.
- Reproduce the `no-window` outcome and explain its consequences.

**Awareness only.** This chapter is not legal advice. Confirm decisions with customer legal and compliance staff. See the [official reading list](../../SOURCES.md#security-and-compliance-awareness). The lab models a fictional review queue; the Boolean inputs represent decisions already made by accountable people.

### Classification and questionnaires

List the data fields, why the service needs them, where they go and who can see them. Ask the data owner to mark how sensitive they are. When answering a security form, say which system and environment the evidence covers, its date and its limits. Let the authorized owner provide the evidence.

**Figure 26.1 — Classification and questionnaires: decision path**

```text
field inventory -> classification -> control evidence -> response
```

#### Monday at the customer — fictional composite

A backup diagram covers test while procurement asks about production.

- **Tempting wrong move:** reuse the test diagram as proof.
- **What to check first:** Read the environment name, date and backup destinations on the diagram.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** unsupported contractual assurance.
- **What to do now:** Answer unknown for production and request a scoped diagram.
- **When to reconsider:** the production owner validates coverage and date.

<details><summary>Common misconceptions and interview practice: How do you answer a yes/no form with partial evidence?</summary>

Say “Production location unknown.” Attach the test evidence with its limits and name the production owner who can answer.

[Compare your decision with the worked example](../../solutions/ch26/exercise-1.md).

</details>

## Mid-chapter Exercises

1. [Classification and questionnaires](../../exercises/ch26/1.md) · [Model answer](../../solutions/ch26/exercise-1.md)
2. [Assurance boundaries and processing agreements](../../exercises/ch26/2.md) · [Model answer](../../solutions/ch26/exercise-2.md)
3. [Change approval and finding follow-up](../../exercises/ch26/3.md) · [Model answer](../../solutions/ch26/exercise-3.md)

### Assurance boundaries and processing agreements

If you receive a SOC 2 report, check which service, dates and exclusions it covers. For ISO/IEC 27001, ask which parts of the organization are in scope. Ask qualified legal and compliance reviewers whether HIPAA, PCI DSS or GDPR applies to the data and service. Have legal review the data processing agreement (DPA), including purpose, other companies involved, deletion and incident contacts. This chapter does not decide which laws apply.

**Figure 26.2 — Assurance boundaries and processing agreements: decision path**

```text
data flow -> applicability questions -> legal review -> scoped evidence
```

#### Monday at the customer — fictional composite

An assurance document names a different hosting operation.

- **Tempting wrong move:** treat a badge as universal coverage.
- **What to check first:** Find the service name, dates and exclusions in the report.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** misstated coverage.
- **What to do now:** Map the actual service to the report and record exclusions.
- **When to reconsider:** the assurance owner verifies the deployment is in scope.

<details><summary>Common misconceptions and interview practice: Who decides which obligations apply?</summary>

The customer’s legal and compliance reviewers decide which obligations apply. Give them the actual data flow and service names.

[Compare your decision with the worked example](../../solutions/ch26/exercise-2.md).

</details>

### Change approval and finding follow-up

Some customers use a change advisory board (CAB) to review a planned change. Follow the customer’s process for its scope, timing and rollback plan. Track each security finding by a safe reference, an owner, a due date and evidence that an authorized reviewer checked the fix. A developer saying “fixed” is not enough to close the finding.

**Figure 26.3 — Change approval and finding follow-up: decision path**

```text
finding ID -> owner -> closure evidence -> CAB decision
```

#### Monday at the customer — fictional composite

The remediation ticket says fixed but lacks review evidence.

- **Tempting wrong move:** close a penetration-test finding on a developer comment.
- **What to check first:** Look for an independent review record that names the finding and the release it covers.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** unresolved risk at rollout.
- **What to do now:** Keep the change on hold and request the authorized assessor’s closure record.
- **When to reconsider:** the change owner records the reviewed disposition.

<details><summary>Common misconceptions and interview practice: Can a change ticket settle a compliance question?</summary>

A change ticket can show who approved a release. Legal and risk decisions need their own evidence.

[Compare your decision with the worked example](../../solutions/ch26/exercise-3.md).

</details>

## Chapter Project

### Overview, customer context and learning goals

**Your task:** Map claims to dated evidence and route gaps for review.

**Work through one case first.** In `wrong-zone`, the proof covers the wrong environment. Write “unknown” next to production and request the correct document. Even `ready-for-owner-review` leaves the final decision with a person.

### Functional requirements

1. Implement `decide(classified, scope, proof, agreement, closed, cab)`. Derive results from inputs, never the case name or expected column.
2. Run each example twice. Check that the input stays unchanged and the answer stays the same.
3. Write a short note for the security lead. Which dated document would resolve the gap? Who can confirm its scope? Include a safe next step and who will take it.

### Non-functional requirements

Use only the supplied Boolean examples. The exercise makes no network calls and does not inspect security evidence. Use the case ID in an error message instead of copying private records.

### Deliverables and file responsibilities

```text
labs/ch26-security-review/README.md           setup and starter command
labs/ch26-security-review/starter.py          learner implementation
labs/ch26-security-review/cases.json          scenario inputs and acceptance labels
labs/ch26-security-review/expected-output.txt exact reference transcript
labs/ch26-security-review/tests/test_ch26.py contract, replay and transcript checks
solutions/ch26/reference.py        executable reference
solutions/ch26/decision.md         owner handoff
solutions/ch26/exercise-1.md     worked exercise 1
solutions/ch26/exercise-2.md     worked exercise 2
solutions/ch26/exercise-3.md     worked exercise 3
```

### Step-by-step guide

1. Walk through `scoped`. List the inputs and the rule that determines the answer.
2. Predict `no-window` before writing code. Which rule should run first if two rules apply?
3. Follow the [lab instructions](../../labs/ch26-security-review/README.md), compare results, then hand the decision to a peer without coaching them.

### Acceptance criteria

First test your own `starter.py` in Git Bash. Without `FDE_EXERCISE`, the tests run the supplied solution.

```bash
FDE_EXERCISE=26 python -m unittest discover -s labs/ch26-security-review/tests -v
```

Then compare with the reference:

```bash
python solutions/ch26/reference.py
python -m unittest discover -s labs/ch26-security-review/tests -v
```

All tests should pass. The reference prints these lines:

```text
scoped: ready-for-owner-review
wrong-zone: evidence-gap
unsigned: legal-review
unresolved: hold-change
no-window: hold-change
```

### Scoring rubric

| Area | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Problem and scope | Repeats request | Names user | Explains underlying task | Names exclusions and owner |
| Correctness and data | Hardcoded labels | Happy case | All fixtures pass | New boundary case passes |
| Reliability and security | Exposes inputs | Handles errors | Safe repeatable output | Access loss rehearsed |
| Communication and handover | No note | Generic advice | Evidence and owner | Peer reproduces recovery |

### Self-review checklist

Which dated document would resolve the gap? Who can confirm its scope? Give your note to a peer and ask them to point to the evidence for their answer.

### Stretch goals

- Combine the last failure with an empty input and define a safe precedence rule.
- Add a versioned decision history and a sanitized change summary for the security lead.

### Reference solution

[Implementation](../../solutions/ch26/reference.py) · [Handoff](../../solutions/ch26/decision.md)

## Recap

- Answer unknown for production and request a scoped diagram.
- Map the actual service to the report and record exclusions.
- Keep the change on hold and request the authorized assessor’s closure record.
- Retain the reviewed case and version.
- Rehearse recovery with the security lead.

## Self-check Quiz

1. How do you answer a yes/no form with partial evidence?
2. Who decides which obligations apply?
3. Can a change ticket settle a compliance question?
4. What if `no-window` occurs?
5. Who can resolve a disputed decision?

<details><summary>Answers</summary>

1. Say “Production location unknown.” Attach the test evidence with its limits and name the production owner who can answer.
2. The customer’s legal and compliance reviewers decide which obligations apply. Give them the actual data flow and service names.
3. A change ticket can show who approved a release. Legal and risk decisions need their own evidence.
4. Expect `hold-change`. Reproduce with the matching case before changing policy.
5. The security lead, after reviewing the case evidence and remaining assumptions.

</details>

## Further reading

[Course evidence and scope](../../SOURCES.md#field-labs) · [Compliance references](../../SOURCES.md#security-and-compliance-awareness)
