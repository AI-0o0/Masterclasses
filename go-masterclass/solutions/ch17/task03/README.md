# Task 3 reference — Retry classification

Retry only transient failures such as timeouts and selected 5xx statuses. A 409 conflict is a business result, not a transient failure. Apply capped exponential backoff with jitter in production and honor the request deadline.
