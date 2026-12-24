# Alert matrix — fictional pipeline

| Condition | Evidence | Owner | First safe action |
|---|---|---|---|
| Failed run | Run ID, failed task, input range, last committed checkpoint | Pipeline operator | Stop retries at budget; preserve state and inspect failure class |
| Stale data | Last validated checkpoint and owner-approved freshness rule | Data consumer owner + pipeline operator | Mark output stale and notify consumers; do not claim current |
| Missing expected run | Expected source marker/schedule and last arrival | Source owner | Confirm schedule exception or investigate delivery; keep previous data labeled stale |

Thresholds and schedules require customer owner approval. Silence does not mean success.
