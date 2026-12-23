# Chapter 35 - Azure compute, containers, and data

## Objectives and prerequisites

Compare VMs, App Service, Container Apps, AKS, Azure Container Registry, and managed PostgreSQL. Prerequisite: Chapters 10-18 and 33-34. Select the least operationally complex service that meets the requirement.

## The problem and choices

The Notes API needs a container runtime and durable database. Container Apps handles a web container and scaling with less cluster work than AKS. AKS is useful when Kubernetes control and ecosystem compatibility justify its cost and operations burden. PostgreSQL data must live outside the container filesystem.

```mermaid
flowchart LR
  Git[Git commit] --> Build[image build]
  Build --> ACR[Azure Container Registry]
  ACR --> CA[Azure Container Apps]
  CA --> PG[(managed PostgreSQL)]
  CA --> Logs[Log Analytics]
```

```bash
az acr create --resource-group devops-masterclass-azure --name notesacr12345 \
  --sku Basic --location westeurope
az acr build --registry notesacr12345 --image notes-api:dev app
az acr repository list --name notesacr12345 --output table
```

The registry name must be globally unique. `az acr build` is a cloud build and can consume credits.

### Task 35.1 (20 minutes): service choice

Choose between Container Apps and AKS for a single Notes API and explain the trade-off. Success: choice includes operational burden, scaling, and cost.

<details><summary>Solution</summary>Choose Container Apps for the first managed test. Choose AKS when Kubernetes APIs, multi-service scheduling, or existing cluster operations justify added complexity.</details>

### Task 35.2 (20 minutes): image path

Build the API image in ACR and verify the repository. Success: the image reference is immutable for deployment evidence.

<details><summary>Solution</summary>Build with a commit tag, inspect the manifest digest, and deploy by digest where the target supports it. Never use `latest` as production evidence.</details>

### Task 35.3 (20 minutes): data boundary


Design PostgreSQL configuration for the API. Success: credentials are stored in a secret manager or managed identity flow, the database is private, and backups are verified.

<details><summary>Solution</summary>Use a managed PostgreSQL service, private connectivity, secret references or identity-based authentication, migrations in a controlled release step, and a tested restore.</details>

## Break it and fix it

Deploy an image with the wrong port, inspect revision events and ingress configuration, then correct `target_port` to the application listener. Do not expose PostgreSQL to the Internet as a diagnostic shortcut.

## Common mistakes

Container storage is ephemeral. A registry tag can move. A running revision does not prove the database is reachable or data is durable.

## Cheat sheet

`az acr build`; `az acr repository show-manifests`; `az containerapp show`; `az containerapp logs show`; `az postgres flexible-server show`.

## Interview questions

Why separate image storage from runtime? When is AKS justified? What must be proven after a database restore?

## Project and verification

Build and run the Notes API image, record its digest, configure a non-public database plan, and document the restore test and teardown cost.
