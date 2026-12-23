# Chapter 27 - Logs, traces, and alerting with Loki, Alloy, OpenTelemetry

## Objectives and prerequisites

Collect structured logs, correlate traces, route alerts, and avoid noisy signals. Prerequisite: Chapters 26 and 22-25. A log is an event record; a trace follows one request; a span is one operation in a trace; OpenTelemetry is a vendor-neutral telemetry framework; Alloy is a collector; Loki stores labeled logs.

## Problem, analogy, concept, internals

Metrics show symptoms but not request detail. Analogy: dashboard gauges, security camera footage, and a parcel tracking number answer different questions. Alloy receives/parses/forwards telemetry; Loki indexes labels and stores chunks; trace IDs connect spans and logs.

```mermaid
flowchart LR
  API --> Metrics
  API --> Logs --> Alloy --> Loki
  API --> Traces --> OTel[collector/backend]
  Metrics --> Alertmanager
```

Use low-cardinality Loki labels (`app`, `env`) and parsed metadata for request IDs; use traces for cross-service latency; do not index every unique value. Trade-off: correlation improves diagnosis while collectors and storage need operation.

## Worked example

```text
log: {"level":"error","app":"notes-api","env":"staging","trace_id":"abc","message":"db timeout"}
LogQL: {app="notes-api",env="staging"} |= "db timeout"
```

Expected query returns matching event without making `trace_id` a label. Not run here.

### Task 27.1 (15 minutes): correlation

Add a trace ID to a log and explain how to find the trace. Success: ID is structured, not a stream label.

<details><summary>Solution</summary>Include `trace_id` in JSON/structured metadata, capture it in the tracing backend, and query logs by app/env then parsed ID.</details>

### Task 27.2 (10 minutes): alert route

Define severity, owner, runbook, and notification for 5xx. Success: actionable route exists.

<details><summary>Solution</summary>Page only on user-impact threshold; route to on-call; include runbook and dashboard link; notify lower-severity alerts asynchronously.</details>

### Task 27.3 (15 minutes): noise test

Create a log spike and decide whether to alert on rate or sample. Success: signal has a threshold and response.

<details><summary>Solution</summary>Alert on sustained error rate or user impact, then use logs for evidence; avoid paging on every line.</details>

## Break it and fix it

Send logs with a high-cardinality label, observe stream growth, remove the label, and query parsed metadata instead.

## Common mistakes, cheat sheet, interview

Metrics trend; logs explain events; traces explain path and latency. Loki labels define streams; Alloy collects; LogQL queries logs; Alertmanager routes. Alert fatigue is an availability risk.

## Project

Add JSON logs, Alloy/Loki pipeline, OpenTelemetry trace context, Grafana log query, and one routed alert.

Verification: logs searchable; trace ID correlates; labels are bounded; alert fires/resolves and has runbook.
