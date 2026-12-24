# Discovery notes — Ledgerly Freight Finance (fictional)

## Engagement and date

Discovery exercise; scenario date 2026-12-23. Source: `labs/ch01-discovery/transcript.md`.

## Participants and roles

- Finance director — sponsor; wants reduced unresolved items and a faster close.
- Reconciliation analyst — frontline user; compares billing export and processor spreadsheet and resolves exceptions.
- Billing system analyst — billing data owner for invoice amount and status.
- IT/security analyst — gatekeeper for access and production-network controls.
- Finance reviewer — referenced by analyst as approver; not directly interviewed in supplied transcript.

## Customer statements

- **Sponsor:** requests automatic AI reconciliation; reports month-end feels slow; has no breakdown of delay; wants finance to trust results and carry fewer unresolved items.
- **Analyst:** downloads billing export and processor spreadsheet; some mornings spreadsheet arrives late; compares invoice number, amount, currency; searches processor portal for mismatched references; has seen repeated rows and removes rows that look identical; does not know whether exports contain corrections; writes a reviewer note and does not change the ledger.
- **Billing data owner:** billing database owns invoice amount and status; export includes customer reference and created timestamp; canceled invoice may remain with status; uniqueness is expected inside billing but processor reference formatting is unknown.
- **IT/security gatekeeper:** production access requires approved request, named data owner, and field/purpose description; production segment has restricted outbound access; test environment exists but representativeness is unconfirmed; security review should start before deployment planning.

## Direct observations

No live workflow, production system, or real artifact was observed. The supplied transcript is a fictional set of statements. This limitation is important: reported behavior is not presented as independently verified operation.

## Current workflow

Reported path: analyst downloads billing export and processor spreadsheet; compares invoice number, amount, and currency; searches processor portal when references differ; looks for remittance note or asks account team when amount differs; writes a reviewer note; reviewer approves any financial change. File arrival may be late. Exact frequency, correction behavior, rejection path, and completion signal remain unknown.

## Stated problem

Sponsor requests an AI tool that automatically reconciles payments and reports a slow month-end close without a measured breakdown.

## Underlying need hypothesis

A likely need is to help finance resolve and review payment exceptions with traceable evidence so unresolved work can be reduced safely. This is a hypothesis: the transcript does not establish whether exception investigation, delayed source delivery, or another task dominates the close.

## Five-whys / jobs-to-be-done evidence

- Reported delay → analyst says some files arrive late and mismatched references require portal searches.
- Why files are late, which exceptions dominate, and how much time each step consumes are unknown; follow up with source owner and analyst.
- Draft job: “When a payment reference does not match during close, I need to see the relevant invoice and supporting evidence so I can resolve or route it for approval, despite inconsistent references.” Validate each part with analyst and reviewer.

## Data and systems discussed

Billing database (invoice amount/status and customer reference); processor spreadsheet (ownership/completeness unknown); processor portal (manual lookup); remittance notes (availability and owner unknown); finance reviewer notes/approval (recording mechanism unknown). Required fields, identifiers, deletion/adjustment semantics, retention, and source-specific update behavior need confirmation.

## Volume and frequency

Analyst reports morning downloads, but “some mornings” may arrive late. There are no row counts, peak volumes, measured duration, error rates, backfill limits, or freshness target. Do not size a production pipeline from this transcript alone. Ask data owners to provide a count/arrival sample from an approved period and identify peak/close variation.

## Failure cost and impact

Sponsor reports a slow close and unresolved items; no quantified cost is provided. Analyst describes manual portal searches and reviewer notes. Potential consequences include delayed review and rework, but severity and frequency require finance-owner confirmation. Do not report a monetary estimate.

## Owners and decision rights

- Finance director: sponsor and priority/escalation owner; acceptance authority must be confirmed.
- Finance process owner: to be assigned; owns field-level business meaning and success measurement.
- Billing system analyst: billing schema and invoice status semantics.
- Processor export owner: unknown; must be identified for delivery/completeness semantics.
- IT/security analyst: access process and network controls; final approval authority must be confirmed.
- Finance reviewer: approves financial-record changes; identity and approval evidence mechanism are unknown.
- Customer service operator: not identified; required before production handover.

## Constraints and approval path

Production access needs an approved request, named data owner, and field/purpose description. Production outbound network is restricted. A test environment exists, but representative data is unverified. No production access or outbound exception is assumed. Start with generated/sanitized fixtures and an approved local or test environment.

## Red flags and open questions

- “Slow” has no baseline or defined measurement.
- Processor spreadsheet has no identified owner in the transcript.
- Duplicate removal is based on visual similarity; export correction semantics are unknown.
- Invoice number uniqueness is only asserted inside billing; processor references may differ.
- Canceled invoices may remain with status; exact active-record rule is not documented.
- Security approval lead time and test-environment representativeness are unknown.
- Reviewer role is referenced but not interviewed; acceptance and audit evidence need confirmation.
- No customer operator or post-launch support owner is named.

## Assumptions referenced

A01–A06 in `assumptions-log.md`.

## Decisions and next actions

1. Keep first slice read-only and use only synthetic or approved sanitized/test artifacts. Owner: FDE; done when provenance can be demonstrated locally.
2. Ask finance process owner and reviewer to define acceptable exception reasons and sign-off evidence. Owner: sponsor; before acceptance criteria are agreed.
3. Ask billing and processor data owners for field-level authority, correction/duplicate semantics, and a representative approved sample. Owner: sponsor to assign processor contact.
4. Submit least-privilege access request with exact fields and purpose after data owner is named. Owner: FDE drafts; customer security approves.
5. Measure input counts and arrival times for an approved representative period before estimating production throughput or freshness.
