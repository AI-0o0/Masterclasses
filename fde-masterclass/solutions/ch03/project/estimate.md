# Conditional estimate — fictional Ledgerly read-only slice

## Estimate basis

This is a course planning scenario, not a quote or benchmark. It assumes a small local slice with synthetic inputs, no production connectivity, no writes, and an available reviewer. Values are illustrative person-days stored in `calc/ch03-estimate-min.json` and `calc/ch03-estimate-max.json`; `python scripts/check-math.py` recomputes the endpoints.

| Work item | Low person-days | High person-days | Includes / uncertainty |
|---|---:|---:|---|
| Discovery and acceptance examples | 1 | 2 | Low assumes owner promptly reviews; high allows clarification cycle |
| Fixture ingestion and validation | 1 | 2 | Synthetic files; high allows format variation and rejection behavior |
| Read-only candidate/exception workflow | 1 | 2 | No automated posting; high allows reviewer correction |
| Negative tests and evidence | 1 | 1 | Missing, duplicate, malformed fixture behavior |
| Coordination and handover | 1 | 2 | Owner availability and documentation review |
| **Total conditional effort range** | **5** | **9** | **5–9 person-days** (5 person-days low; 9 person-days high); person-days are not calendar days |

## Assumptions and exclusions

- Task ranges assume the shared local Python environment and course fixture contract are available.
- They exclude customer access provisioning, production deployment, live-data review, SSO, procurement, and new source-system behavior.
- Reviewer turnaround is a dependency, not engineering effort. Calendar duration cannot be inferred without the participants' availability and approval queue.
- The high endpoint is not a confidence interval or guarantee; it is a planning scenario with the listed uncertainty.

## Gates and re-estimation triggers

Re-estimate if the customer adds a source, changes from synthetic to customer data, requests automated decisions/writes, changes acceptance population, or reveals late/corrected-file behavior. If the finance/source owners remain unassigned, do not convert the effort range to a delivery date; continue only with the explicitly local synthetic slice or stop pending a decision.

## Calendar and status language

Report remaining person-days separately from elapsed blocker time. A safe update is: “The local synthetic slice remains within the illustrative effort range; customer-specific acceptance and any calendar date remain unestimated until an authorized reviewer and source contract are confirmed.”
