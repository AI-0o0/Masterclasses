# Chapter 37 - Azure delivery with GitHub OIDC

## Objectives and prerequisites

Build a secure Azure deployment workflow using federated identity, immutable images, environments, and revision verification. Prerequisite: Chapters 15-16, 28, and `AZURE.md`.

## The problem and pipeline

CI needs Azure permissions without a long-lived password in GitHub. OIDC lets GitHub present a short-lived identity token that Azure validates against repository and environment claims.

```mermaid
flowchart LR
  PR[Pull request] --> CI[test scan build]
  Main[approved main] --> OIDC[GitHub OIDC token]
  OIDC --> Login[azure/login]
  Login --> Update[Container App revision]
  Update --> Verify[URL and health checks]
```

The starter workflow in `.github/workflows/azure-cd.yml` expects repository or environment variables `AZURE_CLIENT_ID`, `AZURE_TENANT_ID`, and `AZURE_SUBSCRIPTION_ID`. Configure the federated credential to match the `azure-production` environment.

### Task 37.1 (20 minutes): OIDC trust

Write the claims that the Azure federated credential should restrict. Success: another repository cannot use the identity.

<details><summary>Solution</summary>Restrict issuer to GitHub, subject to this repository and protected environment or branch, and audience to Azure's token exchange audience. Add environment reviewers.</details>

### Task 37.2 (20 minutes): promotion

Design staging-to-production promotion by image digest. Success: production does not rebuild source code.

<details><summary>Solution</summary>Build and scan once, record the immutable digest, deploy the same digest to staging, verify health and telemetry, then approve the protected production environment.</details>

### Task 37.3 (20 minutes): rollback

Define rollback for a bad Container Apps revision. Success: the previous image digest and verification commands are recorded.

<details><summary>Solution</summary>Redeploy the previous known-good digest or activate its revision, wait for readiness, run health and representative API checks, then record the incident and cause.</details>

## Break it and fix it

Temporarily use a workflow from an untrusted branch and observe OIDC denial. Fix the subject/environment condition; do not broaden the identity to subscription Owner.

## Common mistakes

OIDC does not make broad permissions safe. A tag is mutable. Deployment success without an application health check is incomplete.

## Cheat sheet

`azure/login@v2`; `id-token: write`; `az containerapp update`; `az containerapp revision list`; `az containerapp logs show`.

## Interview questions

How does OIDC avoid static secrets? Why protect environments? Why deploy the same digest across stages?

## Project and verification

Configure the workflow with least privilege, run it against the sample app or a reviewed image, verify the revision and endpoint, and test rollback.
