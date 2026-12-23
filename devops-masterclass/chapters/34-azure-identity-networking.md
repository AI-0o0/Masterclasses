# Chapter 34 - Azure identity, networking, and secure access

## Objectives and prerequisites

Use Microsoft Entra identity, RBAC, managed identity, virtual networks, private endpoints, and secure VM access. Prerequisite: Chapter 33. RBAC grants actions to identities at a scope; a network controls reachability.

## The problem and architecture

An SSH key solves one VM login problem and creates a secret-handling problem. Managed services can avoid VM administration. When a VM is required, Azure Run Command or Bastion lets the operator work without handing a private key to an agent.

```mermaid
flowchart LR
  User[student az login] --> Entra[Microsoft Entra]
  Entra --> RBAC[least privilege RBAC]
  CI[GitHub OIDC] --> Entra
  VNet[virtual network] --> Private[private endpoint]
  App[Container App] --> Private
  VM[VM lab] --> Run[Run Command or Bastion]
```

```bash
az role assignment list --assignee "$(az ad signed-in-user show --query id -o tsv)" --all -o table
az vm run-command invoke --resource-group lab --name notes-vm \
  --command-id RunShellScript --scripts 'uname -a'
```

The Run Command example is for a VM that already exists and requires permission. Do not place passwords or private keys in `--scripts`.

### Task 34.1 (15 minutes): scope a role

Choose the narrowest scope for a deployment identity that only updates one resource group. Success: subscription-wide Owner is rejected.

<details><summary>Solution</summary>Use a resource-group scope and a role appropriate to the deployment action. Separate infrastructure provisioning from application deployment identities.</details>

### Task 34.2 (15 minutes): access design

Design access for the student, CI, and a VM operator without sharing SSH private keys. Success: each identity and boundary is explicit.

<details><summary>Solution</summary>Student uses interactive `az login`; CI uses GitHub OIDC federated credentials; VM operator uses Bastion or Run Command. Use managed identity for Azure-to-Azure calls.</details>

### Task 34.3 (20 minutes): network review

Draw public and private paths for the API and database. Success: the database has no public ingress in the production design.

<details><summary>Solution</summary>Public HTTPS reaches the app gateway or Container Apps ingress; app traffic reaches a private database endpoint through approved network integration; unrelated ingress is denied.</details>

## Break it and fix it

Use an identity with read-only permissions to run a write command, record the authorization error, then use the reviewed deployment identity. Do not solve an authorization error by granting Owner.

## Common mistakes

RBAC is not a firewall. A private endpoint is not an identity grant. A federated credential must restrict repository and branch or environment claims.

## Cheat sheet

`az role assignment list`; `az ad signed-in-user show`; `az vm run-command invoke`; `az network vnet list`; `az network private-endpoint list`.

## Interview questions

What is the difference between RBAC and network security? Why prefer managed identity? Why is OIDC safer than a client secret for CI?

## Project and verification

Write an access-control matrix for the Azure lab. Verify no private key, token, or client secret appears in the repository or workflow.
