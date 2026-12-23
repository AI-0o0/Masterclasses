# Workspace Overview API — Performance Design

## Problem and scope

Return a useful workspace overview without making every section depend on the slowest optional data source. This authenticated read path fetches summary, alerts, and usage. It excludes writes, refresh pipelines, and provider-specific choices.

The proposed objective measures from API-edge receipt through the complete JSON response leaving the service. It covers eligible authenticated overview requests over a rolling 28-day window. Failures and timeouts remain visible in the success SLI and are not silently removed from latency reporting. This is an exercise target, not a production observation.

## Requirements and API

Return summary and its freshness timestamp. Include alerts and usage when available within the deadline. Missing optional sections have explicit status; missing summary fails. Authenticate and authorize before data calls; every query is scoped to the authorized workspace.

```http
GET /v1/workspaces/{workspace_id}/overview
Authorization: Bearer <token>
```

```json
{
  "workspace_id": "w_123",
  "summary": {"active_projects": "example_count", "updated_at": "timestamp-example"},
  "alerts": {"status": "available", "items": []},
  "usage": {"status": "partial", "reason": "deadline_exceeded"},
  "generated_at": "timestamp-example"
}
```

The JSON values only illustrate a shape; sample project count and timestamp are not measurements or current data. The schema must distinguish missing from empty and define freshness for each section.

## Capacity estimates

Assumptions: (1) 90,000 overview requests/hour, uniform within that hour for average arithmetic; (2) a provisional 4× peak-to-average scenario; (3) 12,000 average response-body bytes; (4) one call each to summary, alerts, usage; (5) provisional mean admission-through-completion time is 0.20 s; (6) retries, hedges, response headers, TLS framing, and other wire overhead excluded. The peak factor and mean time must be replaced by traffic and latency telemetry.

90,000 requests/hour ÷ 3,600 seconds/hour = 25 requests/s average.

<!-- calc: ch02.project_average_qps -->
**Verified result:** average_requests_per_second=25 requests/s.

25 requests/s × scenario factor 4 = 100 requests/s at modeled peak.

<!-- calc: ch02.project_peak_qps -->
**Verified result:** scenario_peak_requests_per_second=100 requests/s.

Three downstream attempts per parent request give:

<!-- calc: ch02.project_backend_attempts -->
**Verified result:** scenario_peak_downstream_attempts_per_second=300 attempts/s.

Peak payload egress is 100 responses/s × 12,000 bytes/response × 8 bits/byte ÷ 1,000,000 bits/Mbps:

<!-- calc: ch02.project_payload_bandwidth -->
**Verified result:** scenario_peak_payload_bandwidth_mbps=9.6 Mbps.

Little’s Law at peak and provisional mean time gives:

<!-- calc: ch02.project_mean_inflight -->
**Verified result:** scenario_mean_requests_in_system=20 requests.

These values omit database/cache amplification, background refresh, tenant skew, retries, wire bytes, and burst duration. They are a workload envelope, not a capacity promise.

## High-level architecture

```mermaid
flowchart LR
  C[Authenticated client] --> E[Edge timing and deadline]
  E --> A[Overview API and aggregator]
  A --> S[Summary store: required]
  A --> L[Alerts: optional]
  A --> U[Usage: optional]
  S --> A
  L --> A
  U --> A
  A -->|complete or explicit partial| C
```

**Caption:** The API authorizes, fans out in parallel, and waits for required summary while marking optional misses. **Legend:** Optional branches may be omitted only with explicit status.

## Latency and tail plan

Targets are p95 ≤ 250 ms and p99 ≤ 500 ms for the stated edge-to-response boundary and rolling window. They are objectives, not inferred values from adding component percentiles. Record a parent histogram and each stage’s duration under one trace ID. Stage histograms diagnose; they do not sum into parent p99.

Propagate one absolute deadline to all dependencies. Summary is required; its miss produces a bounded failure. Alerts and usage can be unavailable if late. Do not retry inline by default because retries consume time and add offered load during slowdowns. If evidence later supports a safe read retry or hedge, use an attempt budget and measure extra load.

## Data semantics

This assembled view is not a transactionally consistent snapshot. Each section carries source update time or explicit availability state. The API makes no atomic-change claim. Authorization precedes fan-out; downstream receives a server-derived workspace scope.

## Failure modes and mitigation

| Failure | Impact | Detection | Mitigation |
|---|---|---|---|
| Summary slow | Required response incomplete | Parent/summary histograms, timeout count | Deadline propagation; bounded failure; protect summary capacity |
| Alerts or usage slow | Optional section missing/stale | Branch age, timeout, partial counters | Explicit partial status; do not block summary |
| Burst exceeds workers | Queue age and latency rise | Arrival/completion rate, in-flight work, oldest age | Bounded queue, admission, backpressure or shedding |
| Client retries timeout | More load while original may run | Attempt count with timeout | Cap budgets; document retries; idempotency for writes |
| SLI boundary mismatch | Healthy graph hides user slowness | Compare counts and boundary labels | Shared trace IDs; boundary audit; cohort views |
| Hot tenant | One workspace harms others | Sampled tenant latency/throttles | Fairness controls and partition-aware tests; avoid unbounded labels |

## Design decisions

### ADR-001: Parallel aggregation with explicit partial optional sections

**Context:** The overview needs summary, alerts, and usage. Waiting on all branches makes optional sources critical; serial calls add delay.

**Decision:** Start reads in parallel. Summary is required. Alerts and usage may be absent only with explicit status and freshness semantics. Propagate one deadline; never turn a timeout into an empty result.

**Consequences:** The response remains useful when optional sources slow, but clients handle partial sections and source timestamps. It is not a consistent snapshot. Revisit if a workflow makes these sections mandatory.

### ADR-002: No automatic retry or hedge in initial request path

**Context:** Retries and hedges can help under some failure patterns, but add work and overlap with attempts that may not have stopped.

**Decision:** Make one attempt per dependency. Add bounded retry/hedge only after traces show a tail problem and an independent alternate path can help within a load budget.

**Consequences:** A transient failure may yield a partial response or bounded failure. Revisit after testing trigger rate, duplicate completion, cancellation, and saturation.

## Verification plan

1. Generate representative response-body sizes around 12,000 bytes average and measure actual wire bytes.
2. Replay measured mix, then test the 90,000/hour and 4× scenarios. Later preserve bursts and tenant skew.
3. Record edge-to-response and each downstream span as distributions; check p95/p99 for the stated population/window.
4. Slow an optional branch and verify summary plus explicit partial status.
5. Slow summary and verify deadline propagation, bounded failure, and no hidden retry loop.
6. Saturate workers and verify queue bound, admission behavior, and recovery after offered load falls.
7. Compare observed rates, sizes, attempts, and in-flight work with calculation records; revise assumptions.

The lab and formulas are not substitutes for representative load testing. No provider price is included, so payload rate is a resource indicator, not a dollar estimate.
