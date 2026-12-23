# Part milestone projects

These milestones make the 33-chapter course cumulative. Complete each before starting the next Part and keep the evidence in a private lab journal or repository `evidence/` directory that contains no secrets.

## Part 1 - Linux operator milestone

Build a command-line operations toolkit for the Notes API. It must include a Bash health script, a Python JSON report, a Linux service checklist, a network request diagram, a Git repository with three focused commits, and a short-lived branch merged through review.

Verification: the scripts return non-zero on failure; the report contains target/status/error; Git history is readable; no key or password is tracked.

## Part 2 - build-and-ship milestone

Run the Notes API and PostgreSQL with Compose, place Nginx in front, add tests and quality checks, run CI, publish an image by commit digest, and demonstrate a staging rollback.

Verification: health and create/list requests succeed; CI has green test/build/scan jobs; staging and rollback records contain immutable digests; configuration and secrets are separated.

## Part 3 - infrastructure milestone

Create a reviewed AWS design and a local kind cluster. Provision only after cost review, package the API with Helm, apply least-privilege RBAC, install Argo CD, and deploy from Git desired state.

Verification: Terraform plan is reviewed; database is private; kind workload is Ready; Helm lint passes; Argo reports Healthy/Synced; manual drift is repaired or explained.

## Part 4 - operations milestone

Add Prometheus/Grafana metrics, Loki/Alloy logs, OpenTelemetry traces, security scans, SLOs, alerts, a rollback, a restore rehearsal, and an incident postmortem. Write the architecture, pipeline, runbook, and ADRs.

Verification: dashboard has rate/error/p95/saturation; a trace ID joins a log and span; alert fires and resolves; restore verifies data and API behavior; postmortem has impact, timeline, cause, and owners.

## Cost boundary

Part 1, local Compose, and kind can be run without AWS. Part 3 AWS and Part 4 managed observability may incur charges. Before cloud work, configure billing notifications, inspect Terraform plan, record resources, and run the reviewed teardown after evidence collection.
