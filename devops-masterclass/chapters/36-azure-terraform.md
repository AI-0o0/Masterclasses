# Chapter 36 - Azure infrastructure with Terraform

## Objectives and prerequisites

Use the AzureRM provider, variables, state, plans, outputs, and lifecycle boundaries. Prerequisite: Chapters 19-20 and `infra/azure/README.md`. Terraform declares desired state; Azure performs the API operations.

## The problem and workflow

Manual portal clicks are difficult to review and repeat. Terraform turns the Azure lab into a plan that can be reviewed, applied, and destroyed. State is sensitive operational data and must be protected, backed up, and excluded from Git.

```mermaid
flowchart LR
  HCL[Terraform HCL] --> Init[init/provider]
  Init --> Plan[reviewed plan]
  Plan --> Apply[apply]
  Apply --> Azure[Azure resources]
  Azure --> State[(remote state)]
```

```bash
terraform -chdir=infra/azure init
terraform -chdir=infra/azure fmt -check
terraform -chdir=infra/azure validate
terraform -chdir=infra/azure plan -var="subscription_id=$AZURE_SUBSCRIPTION_ID" -out=tfplan
terraform -chdir=infra/azure apply tfplan
```

Do not put a subscription ID or ordinary resource names in a secret variable. Do not commit `tfplan` if it contains sensitive planned values.

### Task 36.1 (15 minutes): plan reading

Read the starter plan and list every resource, region, ingress setting, and retention setting. Success: no apply occurs before review.

<details><summary>Solution</summary>Expect a resource group, Log Analytics workspace, Container Apps environment, and Container App. Confirm external ingress, CPU/memory, replica bounds, and log retention.</details>

### Task 36.2 (20 minutes): state design

Design a remote-state approach for a team. Success: state has locking, encryption, restricted access, and separate environments.

<details><summary>Solution</summary>Use an Azure Storage backend with a dedicated state account/container, RBAC, encryption, versioning/retention, and separate state keys for staging and production.</details>

### Task 36.3 (15 minutes): safe teardown

Create a teardown checklist that protects data and proves deletion. Success: backups and evidence are handled before destroy.

<details><summary>Solution</summary>Export outputs and logs, verify backup/restore evidence, review destroy, run it once, inspect the resource group, and check cost resources in the portal.</details>

## Break it and fix it

Change the location or image and compare the plan. If Terraform proposes replacement, explain why before applying. Use `terraform state list` for diagnosis; do not edit state by hand.

## Common mistakes

A successful plan is not an applied resource. Local state is not team state. Terraform destroy can remove data and billable infrastructure.

## Cheat sheet

`terraform fmt`; `init`; `validate`; `plan -out`; `apply`; `output`; `state list`; `destroy`.

## Interview questions

Why review a saved plan? Why protect state? What is the difference between drift and a code change?

## Project and verification

Run the starter only after cost review, save the plan and outputs without secrets, verify the URL, and destroy the lab with evidence.
