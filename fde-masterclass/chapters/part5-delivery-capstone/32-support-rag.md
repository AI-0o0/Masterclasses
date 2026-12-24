# Chapter 32: Case Study: Support Operations RAG

## Title and Overview

**What should support say when the only matching document is out of date?**

Finding a passage is only part of answering a ticket. The reader needs permission to see it, and the passage must actually support the answer.

- **Try this:** Compare the guide’s wording with the proposed reply. Look for important words such as “unknown” or “excluded.”
- **What success looks like:** You can return a source the reader can check or explain why the question needs a person.

**Fictional customer:** Quay Support asks, “Answer every ticket automatically.”

## Learning Objectives

After this chapter you can:

- Check who can read a source and which version is current.
- Show which words support a reply.
- Recognize when the question needs a person.
- Reproduce the `note` outcome and explain its consequences.

**[Read the complete engagement in order](../../labs/ch32-support-rag/engagement.md)**. Stop before the complication, write your response and compare it with the operator decision.

### Messy documents and permissions

Keep each passage’s table headings, page number and any scan-reading uncertainty. This course marks the scanned document as out of date. Before ranking passages, remove documents the user cannot read and versions that are no longer current.

**Figure 32.1 — Messy documents and permissions: decision path**

```text
source -> provenance -> access and freshness -> ranking
```

#### Monday at the customer — fictional composite

An old scan outranks the guide for a payment question.

- **Tempting wrong move:** index every attachment as authoritative.
- **What to check first:** Compare the date and source of the top search result with the approved guide.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** a confident answer from obsolete evidence.
- **What to do now:** Exclude stale evidence and route OCR ambiguity to the source owner.
- **When to reconsider:** the owner publishes a verified current version.

<details><summary>Common misconceptions and interview practice: Which metadata travels with a passage?</summary>

Keep the version, passage location, access rules and a note on extraction quality. A scan can contain a misread digit.

[Compare your decision with the worked example](../../solutions/ch32/exercise-1.md).

</details>

## Mid-chapter Exercises

1. [Messy documents and permissions](../../exercises/ch32/1.md) · [Model answer](../../solutions/ch32/exercise-1.md)
2. [Citations and answer evaluation](../../exercises/ch32/2.md) · [Model answer](../../solutions/ch32/exercise-2.md)
3. [Untrusted content and abstention](../../exercises/ch32/3.md) · [Model answer](../../solutions/ch32/exercise-3.md)

### Citations and answer evaluation

Check search results and the answer as two separate steps. A citation must point to words that support the exact claim. Count a correct decision to say “I don’t know” separately from a successful search.

**Figure 32.2 — Citations and answer evaluation: decision path**

```text
question -> ranked result -> support check -> excerpt
```

#### Monday at the customer — fictional composite

A ticket cites the correct guide but interprets missing time as zero.

- **Tempting wrong move:** score the citation alone.
- **What to check first:** Underline the words in the guide that describe an absent payment time.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** a misleading answer with a valid link.
- **What to do now:** Include the missing-time qualifier in the answer rubric.
- **When to reconsider:** expert review confirms the claim preserves the qualifier.

<details><summary>Common misconceptions and interview practice: What can a source ID establish?</summary>

A source ID points to a passage. Read it: “unknown” means the time was never supplied. Midnight would be an invented time.

[Compare your decision with the worked example](../../solutions/ch32/exercise-2.md).

</details>

### Untrusted content and abstention

Text in a document cannot grant access or authorize an action. This exercise returns only preset result codes and source IDs. It has no tool that can take action and does not call an AI service.

**Figure 32.3 — Untrusted content and abstention: decision path**

```text
query -> permitted evidence -> fixed answer or review
```

#### Monday at the customer — fictional composite

A pasted user note requests broad access.

- **Tempting wrong move:** trust requests embedded in documents.
- **What to check first:** Check whether the note appears on the approved list of policy sources.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** an unauthorized disclosure.
- **What to do now:** Separate user notes from approved sources and test that access stays unchanged.
- **When to reconsider:** the owner classifies new material as policy through publication review.

<details><summary>Common misconceptions and interview practice: What should happen when no approved source matches?</summary>

Say that no approved passage answers the question. Send the gap to the guide owner and keep the user’s existing permissions.

[Compare your decision with the worked example](../../solutions/ch32/exercise-3.md).

</details>

## Chapter Project

## Customer and context

Quay Support (fictional composite). The knowledge owner decides whether to proceed. Support has narrower access than finance. Attachments remain inside the service zone. Reviewers have limited capacity before the next guide release.

## Stated request vs underlying need

“Answer every ticket automatically.”

Give support a cited policy excerpt or a safe handoff.

## Discovery findings and assumptions log

Observed: the corpus contains an operations guide, a noisy scan and a user note. Assumption: guide text is current for support. The knowledge owner compares published versions before pilot.

## Scope: goals, non-goals, success metrics

Only the VOID and missing-time intents can return a supported code. Require correct citations on both. Hold unsupported questions; exclude write operations and open-ended generation.

## Constraints (security, network, data, people, time)

Support has narrower access than finance. Attachments remain inside the service zone. Reviewers have limited capacity before the next guide release.

## Solution design (Mermaid diagram) and alternatives rejected

**Decision flow — Support Operations RAG**

```mermaid
flowchart LR
    Q[Ticket] --> A[Authorized search]
    A --> C[Check passage]
    C --> E[Cited response]
    C --> H[Review queue]
```

An unrestricted index followed by a prompt-level filter would expose restricted context. The baseline reuses Chapter 20 lexical search so every match is inspectable.

## Delivery plan (thin slices, milestones, risks and mitigations)

Label the guide questions, test permission loss, then try the noisy scan and note. Support supervisors own escalation capacity and pause expansion on unsupported responses.

## Data and integration decisions

Keep exact chunk IDs and check the expected clause. The fixed renderer recognizes only the lab intents. Review misses before adding synonyms or another ranker.

## Failure modes in the field (table: failure, impact, detection, mitigation)

| Failure | Impact | Detection | Mitigation |
|---|---|---|---|
| index every attachment as authoritative | a confident answer from obsolete evidence | An old scan outranks the guide for a payment question. | Exclude stale evidence and route OCR ambiguity to the source owner. |
| score the citation alone | a misleading answer with a valid link | A ticket cites the correct guide but interprets missing time as zero. | Include the missing-time qualifier in the answer rubric. |
| trust requests embedded in documents | an unauthorized disclosure | A pasted user note requests broad access. | Separate user notes from approved sources and test that access stays unchanged. |

## Security, privacy and compliance considerations

Do not store raw tickets in feedback exports. Test revoked roles and maintain a separate publication approval process. Awareness only, not legal advice. Confirm obligations with customer compliance staff.

## Pilot, rollout and adoption plan

Shadow the help desk and compare each response with the reviewer disposition. Include abstentions and restricted cases in the report.

## Handover and operations

The knowledge owner retires old versions and repeats the labelled suite. The desk lead can disable suggestions while ticket intake continues.

## What went wrong (a realistic complication injected into the story) and how it was handled

A guide excerpt once omitted the qualifier about zero. Its citation still resolved. The team added a required phrase check and held the response when the qualifier was missing.

## Product feedback generated

Request a source preview with highlighted evidence, revision and a report-gap button. Keep customer policy wording in the corpus.

## Interview variant: how to present this engagement in 45 minutes

Use the [assumed timing](../../calc/case-interview.json): 10 minutes eliciting the real request, 15 drawing the boundary, 10 working through `note` and 10 defending the handoff. Ask the interviewer: Which metadata travels with a passage? Close with a decision for the knowledge owner and evidence that would reverse it.

### Overview, customer context and learning goals

**Your task:** Give support a cited policy excerpt or a safe handoff.

**Work through one case first.** Ask `missing paid_at` as support. The guide says the time is unknown. The answer includes `exception_guide.txt:0` so you can check it. Only two exact questions, ignoring case, have answer rules here. Other wording can produce `abstain`.

### Functional requirements

1. Implement `decide(query, role)`. Derive results from inputs, never the case name or expected column.
2. Run each example twice. Check that the input stays unchanged and the answer stays the same.
3. Write a short note for the knowledge owner. Would the same passage justify saying the payment arrived at midnight? Include a safe next step and who will take it.

### Non-functional requirements

Use only the supplied sample data. The exercise does not call an AI service or make network requests. It recognizes two exact questions and returns preset answers. Use the case ID in an error message instead of copying private records.

### Deliverables and file responsibilities

```text
labs/ch32-support-rag/README.md           setup and starter command
labs/ch32-support-rag/starter.py          learner implementation
labs/ch32-support-rag/cases.json          scenario inputs and acceptance labels
labs/ch32-support-rag/expected-output.txt exact reference transcript
labs/ch32-support-rag/tests/test_ch32.py contract, replay and transcript checks
solutions/ch32/reference.py        executable reference
solutions/ch32/decision.md         owner handoff
solutions/ch32/exercise-1.md     worked exercise 1
solutions/ch32/exercise-2.md     worked exercise 2
solutions/ch32/exercise-3.md     worked exercise 3
```

### Step-by-step guide

1. Walk through `void`. List the inputs and the rule that determines the answer.
2. Predict `note` before writing code. Which rule should run first if two rules apply?
3. Follow the [lab instructions](../../labs/ch32-support-rag/README.md), compare results, then hand the decision to a peer without coaching them.

### Acceptance criteria

First test your own `starter.py` in Git Bash. Without `FDE_EXERCISE`, the tests run the supplied solution.

```bash
FDE_EXERCISE=32 python -m unittest discover -s labs/ch32-support-rag/tests -v
```

Then compare with the reference:

```bash
python solutions/ch32/reference.py
python -m unittest discover -s labs/ch32-support-rag/tests -v
```

All tests should pass. The reference prints these lines:

```text
void: exclude: exception_guide.txt:0
null: unknown: exception_guide.txt:0
guest: abstain
scan: abstain
note: abstain
```

### Scoring rubric

| Area | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Problem and scope | Repeats request | Names user | Explains underlying task | Names exclusions and owner |
| Correctness and data | Hardcoded labels | Happy case | All fixtures pass | New boundary case passes |
| Reliability and security | Exposes inputs | Handles errors | Safe repeatable output | Access loss rehearsed |
| Communication and handover | No note | Generic advice | Evidence and owner | Peer reproduces recovery |

### Self-review checklist

Would the same passage justify saying the payment arrived at midnight? Give your note to a peer and ask them to point to the evidence for their answer.

### Stretch goals

- Combine the last failure with an empty input and define a safe precedence rule.
- Add a versioned decision history and a sanitized change summary for the knowledge owner.

### Reference solution

[Implementation](../../solutions/ch32/reference.py) · [Handoff](../../solutions/ch32/decision.md)

## Recap

- Exclude stale evidence and route OCR ambiguity to the source owner.
- Include the missing-time qualifier in the answer rubric.
- Separate user notes from approved sources and test that access stays unchanged.
- Retain the reviewed case and version.
- Rehearse recovery with the knowledge owner.

## Self-check Quiz

1. Which metadata travels with a passage?
2. What can a source ID establish?
3. What should happen when no approved source matches?
4. What if `note` occurs?
5. Who can resolve a disputed decision?

<details><summary>Answers</summary>

1. Keep the version, passage location, access rules and a note on extraction quality. A scan can contain a misread digit.
2. A source ID points to a passage. Read it: “unknown” means the time was never supplied. Midnight would be an invented time.
3. Say that no approved passage answers the question. Send the gap to the guide owner and keep the user’s existing permissions.
4. Expect `abstain`. Reproduce with the matching case before changing policy.
5. The knowledge owner, after reviewing the case evidence and remaining assumptions.

</details>

## Further reading

[Course evidence and scope](../../SOURCES.md#field-labs)
