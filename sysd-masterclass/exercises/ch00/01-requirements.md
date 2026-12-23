# Model answer: Requirements for order-status webhooks

## Functional requirements

1. A producer can submit an order-status event with a stable event ID and tenant ID.
2. The service durably records an accepted event and returns an acknowledgment only after that durable boundary.
3. The service attempts delivery to each enabled merchant endpoint and records attempts and outcomes.
4. A merchant can inspect and manually replay a failed event during the retention window.
5. Delivery attempts include a signature and stable event ID so the receiver can detect duplicates.

## Provisional non-functional targets

- At assumed peak ingress of 2,000 events/s, 99.9% of valid events are durably accepted within 500 ms over a rolling 30-day window.
- The system retains accepted event and attempt metadata for seven days. Payload retention is not assumed beyond this window.
- Merchant delivery is at-least-once: a timeout may cause a duplicate attempt. The receiver deduplicates using the event ID.
- Events for one order are delivered in order if the product confirms that requirement; until then, ordering is an open question and the initial design promises only per-event retry.

## Clarifying questions

1. Does a payment/order API need to wait for merchant receipt, or only for durable event acceptance?
2. Is order strict per event, per order, per merchant, or unnecessary?
3. What is the retry horizon, and may operators replay after it expires?

## Scope boundary

In scope: acceptance, durable handoff, delivery, retry, signatures, attempt history and replay. Out of scope: endpoint onboarding UI and arbitrary merchant-side payload transformations.

## Architecture-changing assumption

The model assumes delivery can be asynchronous and at-least-once. If the product requires synchronous proof of merchant receipt before confirming an order transition, the API and transaction boundary must change, and the merchant becomes a critical-path dependency.
