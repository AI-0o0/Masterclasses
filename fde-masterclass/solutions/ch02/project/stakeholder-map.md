# Stakeholder map — Ledgerly Freight Finance (fictional)

## Engagement and date

Discovery simulation, 2026-12-23. Evidence source: `labs/ch01-discovery/transcript.md`; role claims below are limited to that scripted transcript.

## Stakeholder register

| Role label | Role | Decision(s) / influence hypothesis | Desired outcome / concern | Evidence and confidence | Trust-building action and owner | Cadence / channel | Escalation path |
|---|---|---|---|---|---|---|---|
| Finance director | Sponsor | High influence over priority; acceptance authority is not established | Fewer unresolved items and trusted finance results | Direct transcript statement; medium confidence on goal, low on measure | Return a one-page evidence summary; ask sponsor to assign missing owners / FDE | Weekly written update; confirm preferred channel | Sponsor routes priority conflict to finance leadership |
| Reconciliation analyst | User | High workflow knowledge; formal rule authority unknown | Less manual searching and clear reviewer evidence | Direct report of steps; no live observation | Ask for a safe walkthrough of a recent approved example and validate summary / FDE | Focused working session plus notes | Process owner to resolve rule conflict |
| Billing system analyst | Data owner | Authority for billing fields likely; finance meaning needs confirmation | Correct invoice amount/status interpretation | Direct transcript statement about billing database; medium confidence | Share field questions and ask for status lifecycle/schema evidence / FDE | Technical follow-up note | Sponsor names finance process owner if semantics conflict |
| IT/security analyst | Gatekeeper | Controls production access and network review; final approval authority should be confirmed | Access request follows approval path; outbound boundaries preserved | Direct transcript statement; high confidence on stated process | Provide purpose, fields, data path, and least-privilege request / FDE | Early written review before any live access | Follow customer's documented security escalation |
| Finance reviewer | Acceptance / approver (referenced) | Approves financial changes per analyst; acceptance criteria unknown | Traceable evidence and safe exception decisions | Analyst statement; not interviewed directly, low confidence | Sponsor introduces reviewer; ask what evidence is sufficient / sponsor | Review session before acceptance definition | Finance sponsor assigns accountable approver |
| Processor export owner | Data owner (unidentified) | Unknown | Delivery, correction, and completeness semantics need an owner | Transcript explicitly says billing owner does not own this export | Ask sponsor to assign owner; then request approved sample and delivery contract / sponsor | Discovery interview after introduction | Sponsor assigns owner; do not infer from file receipt |
| Customer operator | Operations (unidentified) | Unknown | Safe monitoring, missing-input response, recovery, and support boundary | No operator appears in transcript | Identify primary and backup before production planning / sponsor + IT | Handover planning after operator named | Scope gate if no accountable operator exists |

## Power-interest assessment

Working hypotheses only: sponsor has high priority influence; IT/security has high access influence; the analyst has high workflow knowledge and interest; billing has source-field influence. Influence is decision-specific. No claim is made that the sponsor approves security or that the analyst defines finance policy. Revisit after role interviews and decision evidence.

## Role (sponsor, champion, user, gatekeeper, blocker, other)

Confirmed from transcript: sponsor (finance director), user (reconciliation analyst), billing data owner (billing system analyst), and gatekeeper (IT/security analyst). Finance reviewer is referenced, not interviewed. No champion or blocker is confirmed. Processor export owner, finance process owner, and operator are unresolved roles; describe these as ownership gaps, not people blocking progress.

## Desired outcome and concern

Sponsor seeks fewer unresolved items and trusted results but has no measurement breakdown. Analyst wants to resolve mismatched references with evidence. Billing owner controls invoice amount/status semantics but not the processor file. IT/security needs an approved request and restricted outbound access respected. Reviewer needs acceptable evidence; operator needs recovery instructions. The latter two needs require direct confirmation.

## Evidence and confidence

The source is a fictional scripted interview, not a live observation or production artifact. Direct participant statements are identified above; influence assignments and unconfirmed needs are hypotheses. No volumes, acceptance threshold, export contract, or security approval is supplied.

## Trust-building action and owner

- FDE: send a neutral workflow summary for analyst correction; keep reported facts separate from assumptions.
- Sponsor: assign the finance process owner, processor export owner, reviewer, and primary/backup operator.
- FDE: provide IT/security a concise purpose and field-level data-flow description before requesting any access.
- Billing owner: validate invoice status and field meaning using approved documentation or a safe sample.

## Communication cadence and channel

Propose one concise weekly status update with completed evidence, next actions, decisions needed, risk owners, and triggers. Confirm the customer's approved channel and confidentiality rules. Use focused technical follow-ups for source semantics and a separate user session for workflow validation.

## Escalation path

Access or outbound questions follow the customer's documented security process; no tunnel or bypass is proposed. Source/business-rule disagreement goes to the named billing and finance process owners, with sponsor routing if the process owner is missing. Priority conflicts go to the sponsor. Missing operator ownership is a release-planning gate. A suspected incident follows the customer's incident process.
