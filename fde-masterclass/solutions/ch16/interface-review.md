# Interface review — fictional Ledgerly billing system

## Observed in the course fixture

The synthetic world includes a fixed-width ledger file with the fixture layout `ID[0:6], amount[6:14], date[14:22], status[22:23]`. This observation applies only to the fixture.

## Unknown in the customer scenario

Supported API/export/EDI route, transaction or partner-map version, encoding, control totals, field permissions, custom-field exposure, rate limits, sandbox-production parity, upgrade notice process, and named application/partner operator are unknown. No production access or direct database connection is authorized; explicit customer approval is required before any such access.

## Owner questions and gate

Ask the application owner which integration surface is supported and where its current contract lives. Confirm limits, pagination/file completion, custom-field metadata and permissions, business acknowledgments, correction/replay rules, support escalation, and change windows. Compare sandbox observations with production only through owner-approved evidence. If no supported route or owner is identified, hold external work and continue with synthetic fixtures or an approved sanitized export.
