# Exercise answer: acknowledgment under duplicate and outage

1. Verify signature and freshness against the exact raw request bytes; reject invalid or stale requests without exposing credential material.
2. Validate the event schema and stable event ID.
3. In one durable transaction, record the event ID and either apply the repeat-safe change or enqueue it durably. A duplicate returns the agreed duplicate acknowledgment without applying the change again.
4. If the database and durable queue are unavailable, do not acknowledge successful durable acceptance. Return the documented retryable outcome, alert the operator, and preserve a sanitized request ID/status. Do not claim business completion.
5. After durable acceptance, acknowledge according to the source contract; downstream completion remains observable through the processing status and checkpoint.

Exact HTTP response codes and sender retry behavior must be confirmed from the provider contract.
