# Exercise answer: choose the next thin slice

## Decision

Run one local, read-only slice using a generated synthetic batch. Produce a candidate/exception file with source-row references and a short explanation for each candidate. Do not post, update a ledger, schedule processing, or connect to production.

## Question to test

Can the finance reviewer understand why a candidate was proposed and identify when it should be rejected or escalated?

## Evidence to collect

- Input fixture identity and deterministic run command.
- Output rows linked to their source rows, including explicit exception reasons.
- Reviewer feedback on a small agreed set of examples, with unresolved cases recorded.
- A second run showing whether output is reproducible and whether any external state changes.

## Owner and stop condition

The finance process owner/reviewer is the proposed acceptance owner and must be assigned before any customer-specific acceptance claim. Stop if provenance is unclear, source rows cannot be traced, the run attempts network access or a write, or the reviewer asks for an unapproved consequential action.

## Fallback and reconsideration

Discard generated output and reset the local fixture; the existing manual workflow remains unchanged. Reconsider a larger pilot only after the source owner confirms completeness/correction behavior, the reviewer approves examples and criteria, and IT/security approves any proposed data path. Treat automatic posting as a separate scope requiring explicit authorization and rollback evidence.
