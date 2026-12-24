# Chapter 0 Model Answer — Role Charter Project

## Engagement

Ledgerly Freight Finance — fictional composite; kickoff planning date: 2026-12-23.

## Purpose

Test whether a read-only, traceable review slice can reduce uncertainty in manual reconciliation. This charter does not authorize use of production data or changes to financial records.

## FDE owns

- Observe and document the approved workflow.
- Request the minimum approved synthetic or sanitized sample and schema needed for a local reproduction.
- Implement a tested read-only slice after the data owner validates the mapping.
- Record assumptions, decisions, risks, and product feedback; provide a runbook draft.

## FDE does not own

- Declaring which system is authoritative for finance.
- Approving a service identity, production access, or a change to customer controls.
- Approving a financial adjustment or accepting business results.
- Taking ongoing operations ownership after the agreed handover.

## Customer decision owners

| Decision | Owner role | Evidence needed |
|---|---|---|
| Business acceptance and workflow value | Finance director or delegated process owner | Reviewer confirms the traceable output supports a defined review task |
| Field meaning and source authority | Billing data owner with finance analyst | Approved mapping and sample comparison |
| Identity, access, and deployment | Customer IT/security owner | Approved access request and environment boundary |
| Adjustment approval | Named finance reviewer | Recorded human approval before any change |
| Ongoing operation | Service owner and named backup | Runbook walkthrough and recovery exercise |

## Workflow boundaries

- **Customer statement:** sponsor requests “an AI tool that automatically reconciles payments.”
- **Scenario observation:** finance compares a spreadsheet export with a billing database and a reviewer must approve record changes.
- **Assumption:** the spreadsheet may be a regular input but its authority is not confirmed. Owner: finance process owner. Validation: compare an approved sample with the billing owner and record which system wins for each field.

## First slice

Read an approved synthetic or sanitized invoice/payment sample, preserve source identifiers and lineage, and produce a review-only list of matched/unmatched records with reasons. This slice is read-only and makes no production write. Finance reviews a small agreed sample and confirms that each output can be traced to its source before scope expands.

## Access and deployment boundary

Request a read-only identity limited to the approved test source and required fields, through the customer's access process. If access is delayed, proceed with generated fixtures, an approved schema, and sanitized diagnostic artifacts; clearly state that local tests do not prove production connectivity or policy compliance. Do not request broad credentials or ask anyone to bypass IT/security.

## Escalation

If data authority, security boundary, or approval owner remains unresolved at the next scheduled weekly review, the FDE documents the blocked decision, impact, and safe alternatives and asks the sponsor to assign a decision owner. Any suspected unauthorized access or financial change is escalated immediately through the customer's incident/security contact.

## Handover

The customer service owner is the primary operator; the billing system owner is the technical backup for source failures. Handover requires a runbook, known limitations, redacted diagnostic procedure, a demonstrated replay/recovery using synthetic data, and a named support boundary. The FDE provides agreed implementation support during the engagement but does not become the permanent on-call owner.

## Evidence categories

- **Statement:** sponsor asked for automatic AI reconciliation.
- **Observation:** analyst compares two sources and a human reviewer is required for financial changes.
- **Assumption:** the spreadsheet is a supported recurring source. Owner: finance process owner. Validation: confirm schedule, authority, and maintenance responsibility in discovery before building its adapter.

## Review trigger

If the spreadsheet is formally governed with a named owner and stable schema, include it as an approved input with lineage. If it is an informal workaround, prioritize an approved source or a customer-owned export contract. Finance process owner and billing data owner review the evidence at the scope checkpoint.
