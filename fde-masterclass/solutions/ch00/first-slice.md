# Exercise 2 — First Slice Proposal

## Proposed slice

Read one approved, synthetic invoice/payment sample and return a review table with source IDs, normalized amount/currency fields, match or exception reason, and lineage to the original rows. The output is review-only; no financial record is modified and no model is required to establish the data path.

## Evidence and owners

- Billing system owner: confirm schema, active/deleted record semantics, and source identifier.
- Finance process owner: decide which source owns each field and what a reviewer considers actionable.
- IT/security owner: approve data sample, identity, and environment boundary.
- Reviewer role: check a small agreed sample and confirm reasons are useful.

## Assumptions to validate

1. The spreadsheet is a recurring supported source. Owner: finance process owner. Validation: confirm schedule, maintenance, and authority.
2. Timestamps can be interpreted using an agreed timezone. Owner: source owner. Validation: document timezone and compare with a known event; until then, preserve raw values and mark unknown.

## Acceptance evidence

For every sampled output, the reviewer can trace the original source rows and see why it was matched or held for review. Finance signs off the mapping and exception categories before any later write-capable feature is considered.

## Why no automatic write

The authority of the sources, match semantics, and approver process are unresolved. An automated write would convert uncertain data interpretation into a consequential change without an agreed decision rule. Reconsider only after owners approve mappings, acceptance evidence, authorization, and a tested rollback/recovery process.
