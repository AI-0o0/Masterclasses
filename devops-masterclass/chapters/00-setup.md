# Chapter 0 — Setup, costs, and course workflow

## Learning objectives and prerequisites

- Install and check Git, Python 3.12, Docker with Compose v2, and Terraform 1.11.x.
- Explain what the course runs locally and what may create a bill.
- Prerequisites: basic shell navigation, files, and Git commits.

If Docker or Terraform is not installed, use [the browser-Linux guide](../INSTALL.md). Complete the Markdown, Git, Python, CI, and planning work in Codespaces first; run Docker and Terraform there only after checking the environment and cost limits.

## Problem

A command copied from an old tutorial may use removed syntax or create a cloud resource that continues billing after the terminal closes. Establish a known local baseline first.

## Concepts

A **runtime** executes a program. A **container** is an isolated process packaged with its dependencies. **Infrastructure as code (IaC)** describes infrastructure in files that tools can plan and apply. Use official installers and check installed versions:

```sh
git --version
python --version
docker --version
docker compose version
terraform version
```

Expected: Git responds with a version; Python reports `3.12.x`; Docker reports an Engine version and Compose reports `v2.x`; Terraform reports `v1.11.x`. Exact patch releases change: follow official release pages and pin versions in project files.

A **cloud resource** is a provider-operated service such as a load balancer or database. AWS charges vary by region, usage, data transfer, and current pricing. This course's ECS/Fargate, load balancer, ECR, logs, and networking can all cost money. Budget alerts notify; they do not stop spending.

### Task 0.1 (10 minutes): baseline
Record the five command outputs above and the date. Success check: another learner can reproduce your tool versions.

<details><summary>Solution</summary>Run each command in a terminal and save its exact output in a private lab journal. Do not paste account identifiers or secrets.</details>

### Task 0.2 (15 minutes): cost guardrail
Write down the AWS region you would use, the services you expect to create, and the teardown command. Success check: your plan explicitly includes a cost alert and `terraform destroy`.

<details><summary>Solution</summary>Use one region, inspect a Terraform plan before apply, set an AWS Budget notification, and destroy resources after the lab. The budget notification is not a cap.</details>

## Worked example

From repository root, validate the Compose model without starting services:

```sh
docker compose -f app/compose.yaml config
```

Expected: normalized YAML containing `api`, `db`, and `notes-data`; exit code 0. This validates syntax, not runtime health.

## Common mistakes and debugging

- `docker` not found: install Docker Desktop/Engine and reopen the terminal.
- Wrong Compose command: use `docker compose` (space), the v2 plugin.
- Terraform version mismatch: run `terraform version`; install a supported pinned release before init.
- Assuming budget alerts cap spend: they only notify.

## Project

Create a lab journal with tool versions, selected region, potential billable services, and teardown steps.

Verification: all version commands have recorded outputs; `docker compose ... config` succeeds; the journal says cloud apply is optional and billable.

## References

[Docker Compose install](https://docs.docker.com/compose/install/), [Terraform install](https://developer.hashicorp.com/terraform/install), [AWS Budgets](https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-managing-costs.html).
