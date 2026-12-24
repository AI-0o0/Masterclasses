# Exercise answer: inspect the mock contract

The mock supports `GET /v1/payments`, bearer authorization with the training-only token, and a page size capped at two. Responses contain `items`, `next_page`, and `schema_version`; v2 renames `amount_minor` to `amount_cents`. A 401 is an authorization/configuration failure and should stop with a redacted diagnostic. A 503 is explicitly transient in this fixture and can receive a small bounded retry; exhaustion remains a visible failure.
