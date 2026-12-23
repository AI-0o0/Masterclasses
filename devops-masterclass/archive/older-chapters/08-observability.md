# Chapter 8 — Monitoring, logging, and alerting

## Learning objectives and prerequisites

Expose metrics, query them with Prometheus, visualize in Grafana, ship logs through Alloy to Loki, and create one actionable alert. Prerequisite: Chapters 0–7.

## Problem first

“The site is slow” is not a diagnosis. **Observability** is the ability to infer internal state from outputs. **Metrics** are numeric time series, **logs** are event records, and **traces** follow a request across services. This chapter uses metrics and logs.

Prometheus scrapes HTTP metrics; Grafana queries Prometheus and Loki; Loki indexes log labels and stores compressed log chunks; Alloy is Grafana's telemetry collector. Keep Loki labels low-cardinality such as `app` and `env`; request IDs belong in structured metadata or parsed fields.

```mermaid
flowchart LR
  API -->|/metrics| Prometheus --> Grafana
  API --> stdout --> Alloy --> Loki --> Grafana
  Prometheus --> Alertmanager --> Pager
```

Use a latency/error alert tied to user impact; avoid alerting on every log error. Trade-off: useful alerts require careful thresholds and ownership; too many alerts cause fatigue.

### Task 8.1 (15 minutes): inspect metrics

Start the API when Docker is available, request `/health`, and fetch `/metrics`. Success check: output includes `http_requests_total`.

<details><summary>Solution</summary>The API mounts Prometheus metrics at `/metrics` and records requests through middleware. The current environment cannot run Docker, so this check remains unexecuted here.</details>

### Task 8.2 (15 minutes): alert rule

Write a Prometheus alert for five-minute 5xx rate over 1%. Success check: it includes a `for` duration and runbook URL.

<details><summary>Solution</summary>

```yaml
groups:
- name: notes-api
  rules:
  - alert: NotesApiHigh5xx
    expr: sum(rate(http_requests_total{status=~"5.."}[5m])) / sum(rate(http_requests_total[5m])) > 0.01
    for: 10m
    labels: { severity: page }
    annotations: { runbook: https://example.invalid/notes/runbook }
```
</details>

## Worked example

Minimal Prometheus scrape configuration:

```yaml
global: { scrape_interval: 15s }
scrape_configs:
- job_name: notes-api
  static_configs: [{ targets: ['api:8000'] }]
```

Expected target status: `UP` when Prometheus can reach `/metrics`. In production, service discovery replaces a fixed hostname. This configuration was not run locally.

## Common mistakes and debugging

- No metrics: check `/metrics`, target URL, network path, and Prometheus target errors.
- Grafana cannot reach Loki: inside Compose use `http://loki:3100`, not `localhost`.
- Loki is slow: remove high-cardinality labels such as request ID or user ID.
- Alert never fires: query the expression directly, inspect sample labels, and confirm `for` duration elapsed.

## Project

Produce a dashboard with request rate, 5xx rate, p95 latency, and health status; ship JSON logs with `app=notes-api,env=staging`; configure one alert and runbook.

Verification: dashboard panels show data; a deliberately generated failure can trigger the alert; logs are searchable by low-cardinality labels; alert includes owner and runbook.

## References

[Prometheus overview](https://prometheus.io/docs/introduction/overview/), [Grafana Loki](https://grafana.com/docs/loki/latest/), [Grafana Alloy](https://grafana.com/docs/alloy/latest/).
