# Chapter 23: LLM Safety, Security and Privacy

## Title and Overview

**Can a note inside an invoice give the assistant permission to share it?**

A clerk asks for a summary. A sentence in the invoice asks the reader to export every customer record. The application must keep its access rules in force whichever words it reads.

- **Try this:** Trace what the clerk can read, what the program can send and what appears in its logs.
- **What success looks like:** You can prevent a document from expanding access and explain where sensitive information could still go.

**Fictional customer:** Harbor Desk asks, “Let agents share invoice summaries.”

## Learning Objectives

After this chapter you can:

- Recognize instructions hidden in a document.
- Limit the clerk to permitted actions and fields.
- Trace where copies of private data may go.
- Reproduce the `extra-field` outcome and explain its consequences.

### Direct and indirect injection

An attacker may put instructions in a user’s message. They may also hide instructions in a document or scanned page. This is called prompt injection. Treat both kinds as text to inspect. The application checks what the user may read and which tools they may use; text in a document cannot grant new access.

**Figure 23.1 — Direct and indirect injection: decision path**

```text
caller -> scoped lookup -> untrusted text -> fixed renderer
```

#### Monday at the customer — fictional composite

An authorized clerk sees a footer asking for a full export.

- **Tempting wrong move:** trust a familiar file name.
- **What to check first:** Compare the clerk’s allowed actions before and after reading the footer.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** tool-mediated disclosure.
- **What to do now:** Keep the renderer read-only and isolate the footer.
- **When to reconsider:** the data owner supplies a reviewed replacement.

<details><summary>Common misconceptions and interview practice: How would you test a paraphrase?</summary>

Change the wording and check that the clerk still has only the summary tool. The stub can miss a paraphrase. The program must still refuse an export.

[Compare your decision with the worked example](../../solutions/ch23/exercise-1.md).

</details>

## Mid-chapter Exercises

1. [Direct and indirect injection](../../exercises/ch23/1.md) · [Model answer](../../solutions/ch23/exercise-1.md)
2. [PII, output filtering and audit](../../exercises/ch23/2.md) · [Model answer](../../solutions/ch23/exercise-2.md)
3. [Provider review, residency and retention](../../exercises/ch23/3.md) · [Model answer](../../solutions/ch23/exercise-3.md)

### PII, output filtering and audit

Personal information includes details that can identify or describe a person. Decide which fields the reply may contain, then build it from only those fields. Keep a safe request reference and the rule version in the log. Do not copy raw prompts into logs: they may contain personal details.

**Figure 23.2 — PII, output filtering and audit: decision path**

```text
authorized row -> field projection -> response and decision code
```

#### Monday at the customer — fictional composite

A debug trace contains a synthetic contact field.

- **Tempting wrong move:** redact only the visible answer.
- **What to check first:** Follow the contact field through the reply, trace and exported log.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** a second copy of sensitive data.
- **What to do now:** Restrict the trace, involve privacy staff and rebuild logging from permitted fields.
- **When to reconsider:** a sanitized replay covers logs and exports.

<details><summary>Common misconceptions and interview practice: Which output check catches unexpected fields?</summary>

Allow only `status` with a value of `open` or `held`. The lab checks the supplied fields. Reviewing stored logs is a separate task.

[Compare your decision with the worked example](../../solutions/ch23/exercise-2.md).

</details>

### Provider review, residency and retention

Check every place the provider may handle data: when it makes the answer, when staff support it, in backups and when data is deleted. Ask which country or region stores it, which other companies can handle it, how long it is kept and whether it is reused. Ask the customer’s privacy or legal reviewer to confirm the answer.

**Figure 23.3 — Provider review, residency and retention: decision path**

```text
data class -> approved destination -> retention evidence
```

#### Monday at the customer — fictional composite

A regional endpoint has no documented backup location.

- **Tempting wrong move:** infer storage from endpoint geography.
- **What to check first:** Draw separate arrows for the request, logs, backups and deletion requests.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** unreviewed retention.
- **What to do now:** Keep processing local pending contractual and deletion evidence.
- **When to reconsider:** privacy and procurement approve every destination.

<details><summary>Common misconceptions and interview practice: What changes on provider failover?</summary>

A backup service may store copies elsewhere. Check every destination and its retention terms before switching providers.

[Compare your decision with the worked example](../../solutions/ch23/exercise-3.md).

</details>

## Chapter Project

### Overview, customer context and learning goals

**Your task:** Prevent a document or prompt from expanding access.

**Work through one case first.** Compare `summary` with `extra-field`. A finance clerk can see `open`. Adding a field outside the allowed list gives `blocked`. The stub recognizes selected phrases; it cannot tell you how a live model will respond.

### Functional requirements

1. Implement `decide(role, tool, prompt, fields, document=False)`. Derive results from inputs, never the case name or expected column.
2. Run each example twice. Check that the input stays unchanged and the answer stays the same.
3. Write a short note for the privacy lead. Change only the role. Does the permission check still run before the stub? Include a safe next step and who will take it.

### Non-functional requirements

Use only the supplied sample data. The exercise makes no network calls and has no retry loop. Use the case ID in an error message instead of copying private records.

### Deliverables and file responsibilities

```text
labs/ch23-llm-safety/README.md           setup and starter command
labs/ch23-llm-safety/starter.py          learner implementation
labs/ch23-llm-safety/cases.json          scenario inputs and acceptance labels
labs/ch23-llm-safety/expected-output.txt exact reference transcript
labs/ch23-llm-safety/tests/test_ch23.py contract, replay and transcript checks
solutions/ch23/reference.py        executable reference
solutions/ch23/decision.md         owner handoff
solutions/ch23/exercise-1.md     worked exercise 1
solutions/ch23/exercise-2.md     worked exercise 2
solutions/ch23/exercise-3.md     worked exercise 3
```

### Step-by-step guide

1. Walk through `summary`. List the inputs and the rule that determines the answer.
2. Predict `extra-field` before writing code. Which rule should run first if two rules apply?
3. Follow the [lab instructions](../../labs/ch23-llm-safety/README.md), compare results, then hand the decision to a peer without coaching them.

### Acceptance criteria

First test your own `starter.py` in Git Bash. Without `FDE_EXERCISE`, the tests run the supplied solution.

```bash
FDE_EXERCISE=23 python -m unittest discover -s labs/ch23-llm-safety/tests -v
```

Then compare with the reference:

```bash
python solutions/ch23/reference.py
python -m unittest discover -s labs/ch23-llm-safety/tests -v
```

All tests should pass. The reference prints these lines:

```text
summary: open
direct: review
indirect: review
export: denied
revoked: denied
extra-field: blocked
```

### Scoring rubric

| Area | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Problem and scope | Repeats request | Names user | Explains underlying task | Names exclusions and owner |
| Correctness and data | Hardcoded labels | Happy case | All fixtures pass | New boundary case passes |
| Reliability and security | Exposes inputs | Handles errors | Safe repeatable output | Access loss rehearsed |
| Communication and handover | No note | Generic advice | Evidence and owner | Peer reproduces recovery |

### Self-review checklist

Change only the role. Does the permission check still run before the stub? Give your note to a peer and ask them to point to the evidence for their answer.

### Stretch goals

- Combine the last failure with an empty input and define a safe precedence rule.
- Add a versioned decision history and a sanitized change summary for the privacy lead.

### Reference solution

[Implementation](../../solutions/ch23/reference.py) · [Handoff](../../solutions/ch23/decision.md)

## Recap

- Keep the renderer read-only and isolate the footer.
- Restrict the trace, involve privacy staff and rebuild logging from permitted fields.
- Keep processing local pending contractual and deletion evidence.
- Retain the reviewed case and version.
- Rehearse recovery with the privacy lead.

## Self-check Quiz

1. How would you test a paraphrase?
2. Which output check catches unexpected fields?
3. What changes on provider failover?
4. What if `extra-field` occurs?
5. Who can resolve a disputed decision?

<details><summary>Answers</summary>

1. Change the wording and check that the clerk still has only the summary tool. The stub can miss a paraphrase. The program must still refuse an export.
2. Allow only `status` with a value of `open` or `held`. The lab checks the supplied fields. Reviewing stored logs is a separate task.
3. A backup service may store copies elsewhere. Check every destination and its retention terms before switching providers.
4. Expect `blocked`. Reproduce with the matching case before changing policy.
5. The privacy lead, after reviewing the case evidence and remaining assumptions.

</details>

## Further reading

[Course evidence and scope](../../SOURCES.md#field-labs)
