# Exercise answer: failure classification

| Failure | Action | Reason |
|---|---|---|
| Timeout on repeat-safe read | Retry within budget/deadline | Transient candidate; still bounded |
| 401 | Stop and request approved access/config correction | Permanent until identity changes |
| 503 | Bounded retry, then escalate | Fixture documents transient service failure |
| Malformed row | Quarantine with source reference | Data decision is not transport retry |
| Conflicting duplicate | Stop/quarantine and ask owner | Silent dedupe could change meaning |
