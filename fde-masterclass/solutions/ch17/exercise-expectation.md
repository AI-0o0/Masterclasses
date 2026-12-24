# Exercise answer: quality expectations

- `currency is present and in the approved code set` at payment-row grain; blocking integrity severity; evidence includes source ID and raw value; finance data owner; hold the row and do not assume a default.
- `event_id is unique within source and delivery scope`; blocking duplicate-effect severity; evidence includes all colliding source IDs/run IDs; integration owner; exact re-delivery can be handled idempotently, while conflicting payload goes to owner review.

Scope and authority must be confirmed against the source contract before blocking production work.
