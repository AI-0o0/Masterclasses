# Case Study: Support Operations RAG — fictional composite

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
