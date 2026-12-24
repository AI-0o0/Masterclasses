# Exercise model answer: assumptions log

Scenario statements are unverified: “the spreadsheet arrives each morning,” “the payment API has all transactions,” and security will “probably allow the service to call out.” Keep timing, completeness, and network approval as separate assumptions.

## Assumption ID and statement

A01 — The processor spreadsheet arrives early enough for the agreed finance workflow on each expected business day.

## Why it matters

The run schedule and any freshness commitment depend on actual delivery time, including close periods and late or missing files.

## Evidence available

A participant reports that the spreadsheet arrives “each morning,” while another says it is late on some mornings. No arrival timestamps or service expectation are available. Confidence: low.

## Owner

Processor export owner (not yet identified); sponsor assigns the owner. FDE supports measurement.

## Validation plan

For a customer-approved representative period, record expected and actual file-arrival times, business-day calendar, late/missing cases, and source batch identifiers. Compare against a finance-approved freshness target; do not infer from a single sample.

## Due date / trigger

Before setting a schedule or freshness acceptance criterion; sponsor identifies owner at the next discovery gate.

## Status and outcome

Open. If false, define a missing/late-input state, notify the owner, and defer processing rather than reporting stale output as complete.

---

## Assumption ID and statement

A02 — The payment API response includes every payment record in the agreed scope, including relevant states and corrections, within an identified lookback window.

## Why it matters

Completeness affects reconciliation results and safe replay; “all transactions” is undefined without payment states, time boundaries, pagination, and correction semantics.

## Evidence available

Only the hypothetical statement “has all transactions” is supplied. No API contract or test evidence exists. Confidence: very low.

## Owner

Payment API/data owner; sponsor assigns the accountable owner. Finance process owner defines required states.

## Validation plan

Obtain approved documentation and a safe representative fixture; define in-scope states (for example, settled, pending, refunded, reversed), pagination, updates, deletions, and backfill. Compare API results with an owner-approved control total for a bounded period.

## Due date / trigger

Before match coverage or completeness claims, and before integration scope is approved.

## Status and outcome

Open. If false or unresolved, report incomplete coverage, quarantine affected periods/states, and do not claim full reconciliation.

---

## Assumption ID and statement

A03 — The service may make the required outbound network calls from the approved customer environment.

## Why it matters

Architecture and deployment depend on allowed destinations, routing, identity, and security approval; a verbal expectation is not authorization.

## Evidence available

The scenario says security will “probably allow” outbound access; this is not a decision. Confidence: very low.

## Owner

Customer IT/security approver; customer names the decision owner. FDE provides a specific purpose and destination request.

## Validation plan

Submit the data flow, destination, protocol, fields, identity, logging, and business purpose through the customer’s security process. Wait for written approval and verify only in the authorized test environment. Never bypass network controls.

## Due date / trigger

Before any outbound connection is configured or tested.

## Status and outcome

Open. Until approved, use offline synthetic fixtures and design a supported no-network mode; if denied, reassess scope and architecture with the customer.
