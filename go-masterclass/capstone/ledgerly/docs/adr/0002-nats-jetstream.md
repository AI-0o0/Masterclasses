# ADR 0002 — NATS JetStream for event delivery

Status: accepted for the capstone.

## Context

Database commit and broker publish cannot share one atomic transaction. The service needs recoverable asynchronous events and a local Compose broker.

## Decision

The API writes an outbox row with each business transaction. The worker publishes to a JetStream stream using the outbox UUID as Nats-Msg-Id, then records publication. JetStream uses a bounded duplicate window. Consumers still deduplicate because retries can occur outside that window.

## Consequences

Delivery is at least once. Operators monitor unpublished age, worker health, broker storage, and consumer lag. The outbox is retained as an audit aid according to retention policy. Broker unavailability does not roll back committed transfers.
