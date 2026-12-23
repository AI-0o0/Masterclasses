# Ledgerly runbook

## Readiness failure

Check `/ready`, API logs by `x-request-id`, PostgreSQL capacity, and NATS connectivity. Do not restart every API instance for a shared dependency outage. Restore the dependency, then confirm readiness and error-rate recovery.

## Stale outbox

Inspect pending rows, lease expiry, attempts and `dead_at`. A lease expiry is safe to retry because event IDs are stable. Never manually delete an event to clear an alert.

## Reconciliation discrepancy

Freeze automated correction. Save the report, compare projections with postings and audit records, identify the first divergent event, and apply a reviewed compensating transaction. Never update or delete a posting.

## Webhook failures

Check destination DNS/egress, status distribution, attempt count and secret version. Rotate the secret according to policy, replay only with the stable event ID, and inspect dead deliveries after bounded retries.

## Shutdown

Mark unready, stop intake/claims, drain, then close pools and NATS. If forced termination occurs, wait for leases and verify no duplicate financial effect through idempotency and reconciliation.
