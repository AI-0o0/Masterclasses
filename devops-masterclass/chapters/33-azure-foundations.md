# Chapter 33 - Azure foundations and the student subscription

## Objectives and prerequisites

Understand tenants, subscriptions, resource groups, regions, tags, Azure CLI, and credit guardrails. Prerequisite: Chapters 0-19 and `AZURE.md`. A tenant is an identity boundary; a subscription is a billing and resource boundary; a resource group is a lifecycle boundary.

## The problem and concept

Cloud work fails when identity, billing, and resources are mixed together. Treat the student subscription as a lab account: one resource group, predictable names, tags, a budget, a reviewed plan, and a teardown record.

```mermaid
flowchart TB
  Tenant[Microsoft Entra tenant] --> Sub[Azure for Students subscription]
  Sub --> Budget[budget and credit alerts]
  Sub --> RG[devops-masterclass-azure resource group]
  RG --> App[Container Apps]
  RG --> Logs[Log Analytics]
```

```bash
az account show --output table
az group list --query "[].{name:name,location:location}" --output table
az resource list --resource-group devops-masterclass-azure --output table
```

Expected: the selected subscription and only the resources you recognize. `--output table` is for readable output; JSON is better for scripts.

### Task 33.1 (10 minutes): account boundary

Run `az account list --output table` and identify the active subscription. Success: you can explain tenant ID, subscription ID, and subscription name.

<details><summary>Solution</summary>Use `az account show` for the active subscription. The subscription ID selects billing and authorization scope; the tenant ID identifies the Entra directory.</details>

### Task 33.2 (15 minutes): resource inventory

Create a resource-group inventory command that prints names, types, and locations. Success: it does not expose tokens or secrets.

<details><summary>Solution</summary>`az resource list -g devops-masterclass-azure --query "[].{name:name,type:type,location:location}" -o table`.</details>

### Task 33.3 (15 minutes): cost boundary

Write a lab checklist before creating a resource. Success: it contains budget, region, tags, owner, plan review, and teardown.

<details><summary>Solution</summary>Confirm credit and expiry, choose a region, set a budget alert, tag resources, inspect the plan, record outputs, and schedule resource-group deletion.</details>

## Break it and fix it

Select the wrong subscription with `az account set`, observe the resource-group lookup fail, then select the correct subscription and retry. Never create resources to test which subscription is active.

## Common mistakes

Credits are not a guarantee that every service is free. A budget warns but does not enforce a hard stop. Resource groups do not automatically include resources created elsewhere.

## Cheat sheet

`az login`; `az account set --subscription ID`; `az group create`; `az resource list`; `az group delete`.

## Interview questions

Why use a resource group? How do tags support operations? What does a subscription control? Why is a budget alert insufficient for cost protection?

## Project and verification

Produce an Azure lab inventory with subscription, region, resource group, tags, budget evidence, and a teardown command. Do not include tokens or screenshots containing personal data.
