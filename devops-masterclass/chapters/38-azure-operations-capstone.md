# Chapter 38 - Azure operations and capstone deployment

## Objectives and prerequisites

Deploy, observe, recover, and tear down the Notes API on Azure. Prerequisite: Chapters 26-32 and Azure chapters 33-37. Success means evidence for delivery, health, security, cost, and recovery.

## Target architecture

Use Azure Container Apps for the first managed deployment, Azure Container Registry for images, managed PostgreSQL with private access for production design, Log Analytics for platform logs, and GitHub OIDC for delivery. AKS is an optional equivalent for the Kubernetes capstone.

```mermaid
flowchart LR
  Git --> Actions[CI and OIDC]
  Actions --> ACR[Container Registry]
  ACR --> App[Container Apps]
  App --> DB[(PostgreSQL)]
  App --> Logs[Log Analytics]
  Logs --> Alert[alert and runbook]
  Alert --> Restore[rollback or restore]
```

### Task 38.1 (30 minutes): deployment evidence

Deploy the sample first, then the Notes API image. Success: evidence includes image digest, revision, URL, health response, and resource inventory.

<details><summary>Solution</summary>Run the Terraform plan/apply, build the image, update the app, query the active revision, curl health and a representative endpoint, and save redacted outputs.</details>

### Task 38.2 (30 minutes): incident rehearsal

Deploy an intentionally invalid image in a disposable revision, observe failure, roll back, and write a timeline. Success: the healthy revision is restored without SSH access.

<details><summary>Solution</summary>Update to an invalid image, inspect revision state and logs, activate or redeploy the known-good digest, run health checks, and record detection, mitigation, impact, and follow-up.</details>

### Task 38.3 (30 minutes): cost and teardown

Collect evidence, destroy the lab, and verify no unexpected resource remains. Success: the student credit balance and resource inventory are checked after teardown.

<details><summary>Solution</summary>Export logs and outputs, run reviewed Terraform destroy or delete the dedicated group, inspect the portal for residual registry/log/network resources, and record the final cost view.</details>

## Break it and fix it

Test a failed health probe, a missing registry image, and a denied OIDC login in separate disposable runs. For each, inspect the relevant revision, workflow, or authorization evidence before changing configuration.

## Common mistakes

Observability can consume credits. Logs do not replace backups. Deleting an application does not necessarily delete a separately managed database or registry.

## Cheat sheet

`az containerapp show`; `az containerapp revision list`; `az containerapp logs show`; `az monitor activity-log list`; `az group delete`; `terraform destroy`.

## Interview questions

What is the Azure equivalent of a deployment pipeline trust boundary? How would you prove recovery? Which resources would you inspect after teardown?

## Project and verification

Complete an Azure deployment report with architecture, OIDC trust, cost guardrails, digest, health evidence, alert/runbook, rollback, restore plan, and teardown confirmation. This is an optional cloud implementation of the main capstone.
