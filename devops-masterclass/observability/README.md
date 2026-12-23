# Observability starter

`prometheus.yml` scrapes the API's `/metrics` endpoint. `alert-rules.yml` pages when the five-minute 5xx ratio exceeds 1% for ten minutes. The `example.invalid` runbook URL must be replaced with the real runbook before production use.

The capstone requires a Grafana dashboard and Loki plus Alloy configuration. Those deployment-specific files are intentionally documented in Chapter 8 rather than applied here; no monitoring stack is installed or run in this environment.
