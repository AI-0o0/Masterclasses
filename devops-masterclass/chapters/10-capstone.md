# Chapter 10 — Capstone: monitored production Notes API

This capstone combines Chapters 0–9. AWS deployment is optional and billable. Do not apply cloud infrastructure until you have read the plan, set a budget alert, and accepted the teardown step.

## Deliverable

Containerize `app/`, test and scan it in GitHub Actions, publish an immutable ECR image, deploy a small ECS/Fargate service with Terraform and the CD workflow, expose HTTPS through an AWS load balancer, collect metrics and logs, alert on 5xx rate, test rollback, simulate an incident, and document decisions. The repository includes the CI workflow, CD workflow, ECR/log-group Terraform starter, and ECS task-definition contract; the full AWS network/service/database resources must be completed and reviewed before apply.

```mermaid
flowchart LR
  Git --> Actions[Test, build, scan]
  Actions --> ECR[(ECR immutable image)]
  Terraform --> VPC --> ALB[HTTPS load balancer]
  ECR --> ECS[ECS/Fargate service]
  ECS --> RDS[(managed PostgreSQL)]
  ECS --> Alloy --> Loki
  ECS --> Prometheus --> Grafana
  Prometheus --> Alert
```

## Acceptance criteria

1. `docker compose -f app/compose.yaml config` exits 0, and the API image runs as non-root. This is not executable in the current environment because Docker is unavailable.
2. `python -m pytest -q app/test_main.py` passes health, create, list, and validation tests in CI.
3. A GitHub Actions run visibly tests, builds, and scans the image; high/critical scan failures fail the run.
4. The published ECR image is addressed by commit SHA and digest; production uses that digest, never `latest`.
5. `terraform fmt -check`, `terraform validate`, and a reviewed `terraform plan` pass; AWS resources are created only after cost review.
6. HTTPS reaches the API through the load balancer; the database is private and its security group accepts traffic only from the API.
7. A dashboard shows request rate, 5xx rate, p95 latency, and health; Grafana can query centralized Loki logs.
8. `NotesApiHigh5xx` is configured with an owner and runbook, and a controlled failure produces a visible firing/resolved alert.
9. A rollback from digest B to digest A is executed and `/health` plus a representative note request succeed afterward.
10. A simulated incident has a timeline, impact, detection, mitigation, root cause, and owned follow-up actions.
11. Documentation contains the architecture diagram, deployment/rollback runbook, cost and teardown instructions, and decisions with trade-offs.

## Self-check mapped to criteria

- [ ] 1: compose config output and non-root evidence saved.
- [ ] 2: CI log shows all tests green.
- [ ] 3: Actions run URL shows test/build/scan jobs.
- [ ] 4: registry digest and deployment task definition agree.
- [ ] 5: plan artifact reviewed by a second person or recorded self-review.
- [ ] 6: HTTPS curl succeeds; database endpoint is not public.
- [ ] 7: dashboard screenshot and Loki query saved.
- [ ] 8: alert fires and resolves during the drill.
- [ ] 9: rollback command, old digest, and post-rollback checks saved.
- [ ] 10: postmortem linked to incident evidence.
- [ ] 11: `capstone/` contains runbook, diagram, decisions, and teardown.

## Runbook

### Deploy

```sh
terraform -chdir=infra plan -out=tfplan
terraform -chdir=infra apply tfplan
aws ecs wait services-stable --cluster notes --services notes-api --region us-east-1
curl --fail https://YOUR_HOSTNAME/health
```

Replace placeholders through environment variables or a secret store; do not commit them. The commands are documented, not tested here because Terraform, AWS CLI, Docker, and AWS credentials are unavailable.

### Roll back

```sh
aws ecs update-service --cluster notes --service notes-api \
  --task-definition notes-api:PREVIOUS_REVISION --force-new-deployment \
  --region us-east-1
aws ecs wait services-stable --cluster notes --services notes-api --region us-east-1
curl --fail https://YOUR_HOSTNAME/health
```

Verify the running task definition references the previous image digest and test a note request. If database schema is incompatible, stop and follow the migration rollback plan rather than blindly switching code.

### Incident

Declare the incident, assign incident commander and communications owner, check alert/dashboard/logs, mitigate with rollback or flag disablement, verify user checks, communicate recovery, and write the postmortem within one business day.

### Teardown

Export evidence and required data first. Then run `terraform -chdir=infra destroy` and review every deletion. Confirm ECS, load balancer, NAT gateways, ECR retention, log groups, and database resources are gone. This is destructive and may not remove every separately created resource.

## Grading rubric

| Area | 0 | 1 | 2 |
|---|---|---|---|
| App and container | absent | runs locally | tested, non-root, health-gated |
| CI/CD | absent | partial pipeline | tested, scanned, immutable promotion and rollback |
| Infrastructure | absent | unreviewed plan | pinned, reviewed, private DB, teardown |
| Observability | absent | one signal | dashboard, logs, actionable alert |
| Security/reliability | absent | checklist only | least privilege, SLO, incident drill, postmortem |
| Documentation | absent | commands only | architecture, decisions, runbook, evidence |

Target: 10/12 with no zero in CI/CD, infrastructure, or observability.

## Stretch goals

- Use GitHub OIDC with a narrowly scoped AWS role and protected environment.
- Add managed RDS with encrypted backups and a restore rehearsal.
- Add canary analysis using 5xx and p95 gates.
- Add OpenTelemetry traces and a trace-to-log correlation ID.
- Add policy-as-code to reject public database security groups and unpinned images.
