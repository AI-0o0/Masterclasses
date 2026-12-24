# Scripted Discovery Interview — Ledgerly Freight Finance (fictional)

Date in scenario: 2026-12-23. The following excerpts are invented for training. They are not real quotes or customer data. Speaker labels indicate role, not authority beyond the statement.

## Sponsor — Finance director

> “We want an AI tool that automatically reconciles payments. Month-end feels slow, and leadership would like a result before the next planning review.”

When asked what “slow” means:

> “The team says exceptions take a lot of time. I don't have the breakdown. I would call this successful if finance trusts the result and can close without carrying as many unresolved items.”

## User — Reconciliation analyst

> “I download the billing export and compare it with a spreadsheet from the processor. Some mornings the spreadsheet arrives after I start. I check the invoice number, amount, and currency, then search the processor portal when the reference doesn't line up.”

When asked about duplicates:

> “I have seen repeated rows. I remove a duplicate if it looks identical, but I don't know if the export team sends corrections in the same format.”

When asked about approval:

> “I write a note for the reviewer. I do not change the ledger myself. If an amount is off, I search a remittance note or ask the account team.”

## Data owner — Billing system analyst

> “The billing database is our source for invoice amount and invoice status. The export has a customer reference and a created timestamp. I don't own the processor spreadsheet.”

When asked about deletes and identifiers:

> “A canceled invoice may remain in the table with a status. I need to check whether the export includes that status. The invoice number should be unique inside billing, but I cannot confirm how the processor formats its reference.”

## Gatekeeper — IT/security analyst

> “Production access requires an approved request, a named data owner, and a description of fields and purpose. The production segment has restricted outbound access. There is a test environment, but the finance team has to confirm whether its data is representative.”

When asked about timeline:

> “I can tell you the access process, not promise an approval date. Security review should start before a production deployment is scheduled.”

## Interviewer observations provided in the exercise

- The transcript is not an observation of a live production workflow; it is a set of participant statements supplied as fictional training data.
- No row counts, peak-volume measures, measured close duration, or error-rate baseline are supplied.
- The sponsor's success statement has no acceptance threshold or measurement method yet.
- A human reviewer is required before any financial-record change.
- The processor spreadsheet's ownership, arrival contract, and completeness semantics are unknown.
