# Exercise answer: conditional range estimate

## Decomposition

| Work item | Low person-days | High person-days | Evidence or uncertainty |
|---|---:|---:|---|
| Confirm source contract and permitted sample | 1 | 2 | Owner availability and access approval are unknown |
| Inspect sample, pagination, and schema variation | 1 | 3 | Range depends on representative samples and interface behavior |
| Implement bounded ingestion and validation | 2 | 4 | Includes malformed/duplicate handling and traceable diagnostics |
| Add timeout, retry, and safe rerun behavior | 1 | 2 | Retryable responses and idempotency contract need confirmation |
| Reviewer acceptance and recovery notes | 1 | 2 | Review turnaround affects elapsed time, not only effort |
| **Total illustrative effort** | **6** | **13** | Planning range only; not a benchmark or commitment |

## Assumptions and dependencies

- A source owner can provide a permitted representative sample and explain corrections; owner and timing remain to be confirmed.
- Pagination and authentication behavior are documented or can be observed in an approved test environment.
- Customer review and security approval are gates with unknown elapsed duration.
- The range excludes production rollout, live-data handling, and any write behavior.

## Re-estimation evidence

Narrow the range after confirming the source contract, receiving representative samples, validating the authorization path, and agreeing on acceptance examples. Widen it or split out a discovery spike if schema drift, cursor expiry, undocumented correction behavior, or approval delays appear. Report remaining person-days separately from elapsed waiting time.

## Safe next decision

Use a disposable synthetic fixture to test parsing and reruns first. Stop before any customer connection unless the data owner and security approver authorize the exact path. Acceptance should include a second run with the same input and evidence that no duplicate downstream effect occurs.
