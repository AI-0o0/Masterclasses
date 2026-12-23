# Chapter 26 - Metrics and dashboards with Prometheus and Grafana

## Objectives and prerequisites

Expose metrics, scrape them, query PromQL, and build a useful dashboard. Prerequisite: Chapters 22-25. A metric is a numeric measurement; a time series is samples over time; Prometheus is a pull-based metrics system; Grafana visualizes queries.

## Problem, analogy, concept, internals

Logs alone make trends hard to compare. Analogy: a car dashboard shows speed and fuel gauges while a mechanic's notes explain events. Prometheus discovers targets, scrapes `/metrics`, stores samples, evaluates rules, and Grafana queries them.

```mermaid
flowchart LR
  API -->|/metrics| Prometheus --> PromQL
  PromQL --> Grafana
  Prometheus --> AlertRule --> Alertmanager
```

Use counters for totals, gauges for current values, histograms for distributions; avoid labels with unbounded values such as user IDs. Trade-off: dimensional queries versus cardinality/storage cost.

## Worked example

```yaml
global:
  scrape_interval: 15s
scrape_configs:
  - job_name: notes-api
    static_configs:
      - targets: [api:8000]
```

Expected target status is `UP` when `/metrics` responds. Query `rate(http_requests_total[5m])` for request rate. Not run here.

### Task 26.1 (15 minutes): metric type

Classify request total, current connections, and request duration. Success: each type is justified.

<details><summary>Solution</summary>Request total is counter; current connections is gauge; duration is histogram to calculate quantiles.</details>

### Task 26.2 (15 minutes): dashboard

Create panels for rate, 5xx ratio, p95 latency, and readiness. Success: each panel has a query and useful time range.

<details><summary>Solution</summary>Use `rate`, status-filtered ratio, histogram quantile, and an up/health series; document units and labels.</details>

### Task 26.3 (10 minutes): cardinality

Explain why request ID is a bad label. Success: stream/cardinality cost is named.

<details><summary>Solution</summary>Every unique request ID creates a new series; use structured logs or trace context instead.</details>

## Break it and fix it

Break a target hostname, inspect Prometheus target error, restore it, and verify `UP`.

## Common mistakes, cheat sheet, interview

Do not use counters as gauges, alert on raw CPU only, or add unbounded labels. Counter totals increase; gauge moves; histogram buckets distributions. PromQL is the query language. A dashboard is for investigation; an alert requires action.

## Project

Create a Notes dashboard with four panels, scrape configuration, and one alert rule.

Verification: target UP; panels have data; query units are labeled; alert has owner/runbook.
