# Tool-use decision record — fictional Ledgerly

## Deterministic baseline and scope

The simulator accepts only a strict summary schema and one narrow read-only invoice lookup. Application policy authorizes the invoice ID; model-generated text cannot create access. Results are bounded and errors use safe categories.

## Consequential effects

An adjustment remains disabled unless customer policy permits it. A real workflow would require a separate tool contract, exact action payload, evidence, human approval, current-state revalidation, durable idempotency, audit, and rollback owner. The local lab's in-memory `approved` flag is illustrative and is not production authorization.

## Failure handling

Malformed/unsupported output, unknown evidence, unauthorized ID, unknown tool, approval absence, or duplicate action is rejected before simulated effect. No automatic repair is configured. The fallback is the validated deterministic exception table and a human review path. The audit record stores safe IDs/outcome categories only.
