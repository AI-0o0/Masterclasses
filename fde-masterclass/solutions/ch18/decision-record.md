# Decision record — optional Ledgerly exception summary

## Task and deterministic baseline

The business need is a readable explanation of already validated invoice exceptions. Counts, amounts, currencies, source IDs, and reconciliation status remain produced by deterministic code/SQL. A template may be sufficient and is the preferred initial option until a language-specific benefit is demonstrated.

## Conditional model role

Only consider a bounded summary of an approved, minimized evidence packet. The model cannot calculate totals, change records, choose source authority, grant access, or approve a financial action. Output must be schema/citation checked and displayed as a draft with uncertainty; a reviewer owns acceptance.

## No-model condition and fallback

Remove the model if a deterministic template meets the task, evidence cannot be approved for the provider, citations cannot be verified, or evaluation does not show an agreed improvement. On timeout, quota, malformed output, or missing evidence, show the validated deterministic exception table and state that no model summary was produced.

## Required owner decisions

Customer data/security owner approves evidence and provider path; finance owner defines acceptance and error cost; procurement verifies current terms; operations owner accepts budget, timeout, rate-limit, monitoring, and fallback behavior. The included scenario inputs are assumptions only, not a provider quote.
