# Chapter 32 - Capstone: Notes API production platform

## Objectives and prerequisites

Combine every chapter into a reproducible, observable, recoverable deployment. Prerequisite: Chapters 0-31 and all Part milestone projects. This is a portfolio project; AWS and managed Kubernetes are optional and billable.

## The problem and architecture

A production service needs code, infrastructure, security, delivery, telemetry, and recovery to agree. The final system uses one tested image, Terraform-managed AWS infrastructure, Kubernetes workload manifests packaged by Helm, Argo CD reconciliation, Prometheus/Grafana metrics, Loki/Alloy logs, OpenTelemetry traces, alerts, rollback, restore, and incident documentation.

```mermaid
flowchart LR
  Dev[developer] --> Git[Git main]
  Git --> CI[Actions: test scan build]
  CI --> Registry[ECR digest]
  Git --> EnvRepo[GitOps manifests]
  EnvRepo --> Argo[Argo CD]
  Argo --> EKS[EKS/Kubernetes]
  EKS --> API[Notes API]
  API --> DB[(private database)]
  API --> Metrics --> Prom[Prometheus] --> Grafana
  API --> Logs --> Alloy --> Loki
  API --> Traces --> OTel[OpenTelemetry]
  Prom --> Alert
```

Use kind for the complete local rehearsal and AWS only after cost review. EKS, load balancers, NAT, public IPs, database, logs, and storage can incur charges; inspect current AWS pricing and destroy after evidence collection.

## Required implementation

1. Source includes API, database schema/migrations, tests, health/readiness, metrics, structured logs, trace context, Dockerfile, Compose, Helm chart, and no real secrets.
2. CI runs format/lint, unit/integration tests, image build, secret/dependency/IaC/image scans, and publishes an immutable ECR digest only after gates pass.
3. Terraform owns AWS network, IAM, registry, Kubernetes cluster, database, logging, and required outputs. State is encrypted, locked, backed up, and never committed.
4. GitOps repository/path contains Helm values for staging and production. Argo CD reports Healthy/Synced and is the application-state owner.
5. Kubernetes has requests/limits, readiness/liveness/startup probes, Service, ingress or Gateway API, HPA, PodDisruptionBudget, namespace, ServiceAccount, and least-privilege RBAC.
6. Observability includes request rate, error ratio, p95 latency, saturation, dashboard panels, centralized logs, trace-to-log correlation, and one actionable alert.
7. Runbook covers deploy, verify, rollback by digest/Git revert, database migration, restore, alert response, and teardown.

## Worked sequence

```bash
python -m compileall -q app
docker compose -f app/compose.yaml config
docker compose -f app/compose.yaml up --build -d
curl --fail http://localhost:8000/health
pytest -q app/test_main.py
kind create cluster --name notes
helm lint deploy/chart
kubectl apply -f deploy/namespace.yaml
argocd app get notes
```

Expected: each command exits 0, API health is 200, tests pass, kind exists, chart lint passes, and Argo reports health/sync. These commands are not claimed as tested in this Windows workspace because Docker, pytest dependencies, kind, Helm, kubectl, and Argo CD are unavailable.

### Task 32.1 (20 minutes): evidence map

Map each requirement below to a command, URL, screenshot, or document. Success: no criterion has “trust me” as evidence.

<details><summary>Solution</summary>Use CI run URL, image digest, Terraform plan, `kubectl get` output, Argo status, dashboard screenshot, alert event, rollback transcript, restore transcript, and postmortem.</details>

### Task 32.2 (20 minutes): failure rehearsal

Deploy a bad image in kind, observe rollout/readiness failure, roll back, and save evidence. Success: service returns healthy after rollback.

<details><summary>Solution</summary>Update image digest/tag to a known invalid value, inspect `kubectl rollout status`, `describe`, and events, run `kubectl rollout undo` or revert Git, wait, and curl health.</details>

### Task 32.3 (20 minutes): incident defense

Simulate database unavailability, fire the alert, mitigate, restore, and write a postmortem. Success: timeline contains observed timestamps and owners.

<details><summary>Solution</summary>Disable dependency only in staging, acknowledge alert, assign roles, rollback/restore, verify API, communicate, and document impact, cause, controls, and actions.</details>

## Acceptance criteria

1. `python -m compileall -q app` exits 0 and source contains no real secret.
2. `docker compose -f app/compose.yaml config` exits 0; image is non-root; health and database checks are configured.
3. CI visibly passes formatting/lint, tests, build, scans, and produces an immutable image digest.
4. Terraform `fmt`, `validate`, and reviewed `plan` pass; state uses encrypted locking; cost alert and teardown are recorded.
5. AWS network keeps database private and allows only documented security-group paths.
6. kind rehearsal deploys API/database with probes, resources, Service, and Helm-rendered manifests.
7. Argo CD reports the application Healthy and Synced from Git; manual drift is repaired or documented as intentionally manual.
8. Production Kubernetes has RBAC, requests/limits, HPA, PodDisruptionBudget, and ingress/Gateway routing.
9. Dashboard shows rate, 5xx, p95, and saturation; logs are centralized; trace ID correlates an API log and span.
10. At least one alert fires and resolves with an owner and runbook.
11. Rollback from version B to A is tested by digest/Git revert and health plus representative request pass afterward.
12. Backup restore is tested with data and API verification; RTO/RPO evidence is recorded.
13. Simulated incident has impact, detection, timeline, mitigation, root cause, and owned follow-ups.
14. Architecture, pipeline, runbook, decisions, costs, and teardown are documented.

## Self-check

- [ ] 1 source and compile evidence
- [ ] 2 Compose/image/health evidence
- [ ] 3 CI run and digest
- [ ] 4 Terraform plan/state/cost/teardown
- [ ] 5 private network evidence
- [ ] 6 kind/Helm/kubectl output
- [ ] 7 Argo Healthy/Synced and drift result
- [ ] 8 RBAC/scaling/route manifests
- [ ] 9 dashboard/log/trace evidence
- [ ] 10 alert firing/resolution
- [ ] 11 rollback transcript
- [ ] 12 restore transcript and RTO/RPO
- [ ] 13 postmortem
- [ ] 14 documentation review

## Grading rubric

| Area | 0 | 1 | 2 | 3 |
|---|---|---|---|---|
| Foundations | absent | commands copied | explains decisions | diagnoses failures independently |
| Build/ship | absent | partial CI | tested immutable delivery | secure promotion and rollback |
| Infrastructure | absent | unreviewed plan | reproducible local/cloud plan | safe state, IAM, network, teardown |
| Kubernetes/GitOps | absent | manifests only | healthy local deployment | reconciled, secure, scalable production design |
| Operations | absent | one signal | dashboard/log/alert | correlated metrics/logs/traces and response |
| Reliability | absent | narrative | incident and restore plan | tested rollback, restore, SLO, postmortem |
| Documentation | absent | commands | runbook and diagram | clear ADRs, evidence, costs, ownership |

Target at least 15/21 with no zero in Build/ship, Infrastructure, or Operations.

## Teardown

For local: `kind delete cluster --name notes` and `docker compose -f app/compose.yaml down -v`. For AWS: export evidence/data, run reviewed `terraform destroy`, delete GitHub Codespaces, verify ECR/log groups/load balancers/NAT/database/EKS and inspect billing. Destruction is not claimed tested here.

## Optional stretch goals

Add OIDC with repository/environment conditions, signed/provenance-attested images, managed RDS restore rehearsal, canary analysis, Gateway API, OpenTelemetry collector, policy-as-code, multi-account promotion, and a platform template with adoption metrics.
