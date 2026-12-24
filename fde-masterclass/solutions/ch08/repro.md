# Minimal reproduction packet — fictional Ledgerly omission

## Symptom and observed facts

A synthetic batch appears to omit one payment from a local report. This is a course scenario, not a customer incident. Facts to record: batch ID, client version, input/output counts, timestamps, exact command, and whether the same input reproduces the result.

## Safe reproduction

Use a generated fixture with one deliberately missing row and a known-good control batch. Record the fixture hash and expected count. No customer data, credentials, network access, or full log bundle is needed.

## Hypotheses and evidence

1. Pagination stopped before the terminal page; compare page markers and counts.
2. Source correction changed the input; compare approved fixture hashes.
3. Client filtering excluded the row; run the control through the same version and inspect the filter diagnostic.

## Diagnostic request

Request the batch ID, UTC time window, client version, request IDs, response status classes, page/terminal markers, and sanitized error codes through the approved workspace. Redact tokens, headers, personal data, and payload values not required for the hypothesis. Retention is limited to the approved review period; then delete through the owner.

## Containment, recovery, and verification

Keep the existing approved report authoritative; do not publish the incomplete result. If the operation is confirmed repeat-safe, rerun once within the attempt budget. Verify source row count, output count, duplicate count, and terminal pagination before releasing. If side effects are ambiguous, stop and escalate to the data owner.

## Handover

The customer operator is to be assigned, with a named backup. The operator can use the fixture and run note to repeat the safe check. Escalate access, integrity, or security concerns through the customer's approved process.
