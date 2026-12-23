# Chapter 5 — Continuous delivery, environments, and rollback

## Learning objectives and prerequisites

Promote an immutable image across environments, manage secrets, use health checks, and roll back by image digest. Prerequisite: Chapters 0–4.

## Problem first

Building on one server and rebuilding on another creates two unknown binaries. **Continuous delivery (CD)** keeps a tested artifact ready for controlled deployment. An **environment** is a named configuration and infrastructure boundary such as staging or production. A **secret** is sensitive data that must be access-controlled and excluded from source control.

## Concept and patterns

Build once, tag with the commit SHA, scan, deploy the same digest to staging, verify, then promote to production. Use separate AWS accounts when possible; for a beginner lab, separate ECS services and protected GitHub environments are a lower-cost boundary. Trade-off: account separation is stronger but more setup.

**Rollback** restores a known-good version. Use image digests and a one-command deployment record; avoid rebuilding `main` because dependencies may have changed. Trade-off: rollback is fast, but database migrations must be backward-compatible.

**GitOps** treats a Git repository as the desired-state record and a reconciler applies it. Use it with Kubernetes or a team already operating a reconciler; do not add it to a single ECS service just for fashion. Trade-off: auditability and drift correction versus another system and delayed failure feedback.

```mermaid
flowchart LR
  Commit --> Build --> Scan --> Registry
  Registry --> Staging --> Verify --> Production
  Production -->|failed health| PreviousDigest
```

### Task 5.1 (15 minutes): design configuration

Classify `DATABASE_URL`, log level, feature flag, and API code as code, ordinary config, or secret. Success check: no secret is in the image.

<details><summary>Solution</summary>`DATABASE_URL` is secret configuration when it contains a password; log level and a flag are ordinary environment configuration; API code is immutable image content. Inject values at runtime from a secret manager or protected environment.</details>

### Task 5.2 (15 minutes): rollback drill on paper

Write commands that record current and previous image digests and switch back. Success check: the procedure names a digest and a health check.

<details><summary>Solution</summary>Record `CURRENT_DIGEST` before deploy, deploy `NEW_DIGEST`, call `/health`, and update the service to `CURRENT_DIGEST` if verification fails. A real ECS command is supplied in the capstone runbook; it must be adapted to the service name.
</details>

## Worked example

```sh
IMAGE=ghcr.io/OWNER/notes-api
SHA=$(git rev-parse HEAD)
docker build --tag "$IMAGE:$SHA" app
docker image inspect "$IMAGE:$SHA" --format '{{.Id}}'
```

Expected: an image ID is printed. This local build was not run because Docker is unavailable. Never use `latest` as a rollback identifier.

## Common mistakes and debugging

- Secret committed: revoke it, remove it from history where appropriate, and move it to a secret manager.
- Staging differs from production: compare runtime config and use one image digest.
- Rollback fails after schema change: design expand/contract migrations and test both application versions.

## Project

Create a release record template containing commit SHA, image digest, environment, operator, health result, and rollback digest.

Verification: staging and production refer to the same digest; secrets are injected at runtime; rollback has a tested health gate.

## References

[AWS Secrets Manager](https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html), [ECS update-service](https://docs.aws.amazon.com/cli/latest/reference/ecs/update-service.html).
