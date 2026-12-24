# Stakeholder map — Ledgerly Freight Finance (fictional)

## Engagement and date

Discovery simulation; 2026-12-23.

## Stakeholder register

| Role label | Role | Power / interest (working hypothesis) | Desired outcome / concern | Evidence and confidence | Trust-building action / owner | Communication cadence / channel | Escalation path |
|---|---|---|---|---|---|---|---|
| Finance director | Sponsor | High decision influence / high interest; validate with customer | Fewer unresolved items and trusted close; wants progress before planning review | Transcript statement; medium confidence about goals, low confidence about measures | Share a concise evidence summary and ask them to assign process/data decision owners / FDE | Weekly written update and decision review | Sponsor assigns owner or resolves priority conflict |
| Reconciliation analyst | User | Medium formal power / high daily interest; confirm local authority | Less manual portal searching; reviewer-ready evidence | Transcript statement about current steps; workflow not observed live | Ask to walk through a recent approved example and reflect the workflow back / FDE | Short working session and written notes | Escalate a blocked process decision to process owner, not around analyst |
| Billing system analyst | Data owner | Medium-to-high technical influence / medium interest; confirm | Correct invoice status and schema interpretation | Transcript statement; medium confidence for billing, no processor data | Send field-level questions and approved sample request / FDE | Technical note and discovery follow-up | Sponsor helps identify a finance decision owner if authority conflicts |
| IT/security analyst | Gatekeeper | High access/deployment influence / medium interest; validate formal authority | Controlled access and restricted network maintained | Transcript statement about process; high confidence that approval is needed | Provide exact purpose, fields, data path, and least-privilege request / FDE | Early design review and written request | Follow documented security escalation; no bypass |
| Finance reviewer | User/approver | High decision influence on adjustments / unknown interest | Clear evidence and safe exception process | Referenced by analyst only; low confidence | Request interview and ask what evidence/audit record is required / sponsor | Review session after owner introduction | Sponsor identifies accountable approver |
| Processor export owner | Data owner (unidentified) | Unknown power and interest | Delivery/completeness semantics unknown | Not identified in transcript | Sponsor assigns owner; ask about cadence, corrections, and batch identity / sponsor | Discovery interview once identified | Sponsor resolves missing ownership |
| Customer service operator | Future operator (unidentified) | Unknown power / unknown interest | Needs safe operations and support transfer | No operator named | Identify role before deployment planning / sponsor and IT | Handover planning session | Scope gate until owner and backup exist |

## Power-interest assessment

The sponsor and IT/security gatekeeper are likely high-influence roles for priorities and deployment, respectively. The analyst and reviewer have high workflow/acceptance insight even if they have less formal authority. These are discovery hypotheses, not an org-chart claim; validate influence by asking who makes each decision and observing the approval path.

## Role (sponsor, champion, user, gatekeeper, blocker, other)

Sponsor: finance director. User: reconciliation analyst. Gatekeeper: IT/security analyst. Data owner: billing system analyst; processor export owner unknown. Approver: finance reviewer, referenced but not interviewed. Champion and blocker are not confirmed; do not assign these labels without evidence.

## Desired outcome and concern

Sponsor wants trusted finance results and fewer unresolved items; analyst wants to resolve unmatched references and obtain remittance evidence; billing owner wants correct status/field interpretation; security gatekeeper needs an approved access path and controlled outbound behavior. Reviewer and operator needs require direct interviews.

## Evidence and confidence

Confidence describes transcript evidence only. No live observation or production artifact was provided. Conflicting or missing claims remain questions rather than settled facts.

## Trust-building action and owner

- FDE: return a neutral workflow summary for correction; keep “said/observed/assumed” distinctions visible.
- Sponsor: assign processor data owner, finance process owner, reviewer, and operator roles.
- FDE: engage security early with purpose, fields, local test plan, and network boundaries.
- Analyst: validate that the described sequence and exception handling match their work.

## Communication cadence and channel

Propose a weekly written status update with progress, decisions needed, risks, and named owners; hold focused working sessions with the analyst and data owner. Confirm the customer's preferred channel and confidentiality rules before sending sensitive details.

## Escalation path

Access/security blockers follow the customer's documented security path. Conflicting data semantics go to the named finance process owner and system owner. Priority conflicts go to the sponsor. Safety incidents or suspected unauthorized access use the customer's incident contact immediately. The FDE does not bypass any approval route.
