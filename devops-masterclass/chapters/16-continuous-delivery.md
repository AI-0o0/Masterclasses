# Chapter 16 - Continuous delivery: artifacts, environments, secrets, rollbacks

## Objectives and prerequisites

Promote one tested artifact, separate environments, inject secrets, and roll back by digest. Prerequisite: Chapters 14-15. Continuous delivery keeps a tested change ready for controlled release; an artifact is a versioned build output; an environment is an operational boundary.

## Problem, analogy, concept, internals

Rebuilding for production means the binary may differ from what was tested. Analogy: ship the inspected package with a seal, then open it only at the destination. A registry stores the image; a deployment controller selects a digest; a health gate decides promotion.

```mermaid
flowchart LR
  Commit --> Build --> Scan --> Registry
  Registry --> Staging --> Verify --> Production
  Production -->|failed gate| Previous[previous digest]
```

Use build-once promotion and protected environments; avoid `latest` and rebuilding during rollback. Trade-off: traceability and speed versus registry/state management. GitOps is useful when a reconciler manages Kubernetes desired state; do not add it to a simple local Compose stack solely for appearance.

## Worked example

```bash
SHA=$(git rev-parse HEAD)
docker build -t notes-api:"$SHA" app
docker image inspect notes-api:"$SHA" --format '{{.Id}}'
```

Expected: an image ID associated with the commit. Not run here because Docker is unavailable.

### Task 16.1 (15 minutes): release record

Create a record with commit, digest, environment, operator, health result, and rollback digest. Success: another person can reproduce the decision.

<details><summary>Solution</summary>Use a Markdown table; record immutable digest, not only tag; link CI and deployment logs.</details>

### Task 16.2 (15 minutes): secret boundary

Classify registry token, database URL, log level, and source code. Success: none is embedded in image content.

<details><summary>Solution</summary>Tokens and password-bearing URLs are secrets; log level is ordinary config; source is image content. Inject secrets at runtime.</details>

### Task 16.3 (10 minutes): rollback

Write a rollback procedure with health verification. Success: previous digest is explicit.

<details><summary>Solution</summary>Record A, deploy B, verify health, update service back to A on failure, wait stable, and test a representative request.</details>

## Break it and fix it

Replace a digest with `latest` in a release record. Explain why the record can no longer identify what ran, then restore digest form.

## Common mistakes, cheat sheet, interview

Separate code, config, and secrets; build once; use protected approvals; make migrations backward-compatible. Artifact is output; promotion moves the same output; rollback restores a known-good identity. Health checks must test usefulness, not only process existence.

## Project

Create staging/production environment rules, a release record, a protected deployment workflow, and a tested rollback simulation.

Verification: same digest reaches both environments; secret is runtime-only; rollback has a recorded check and result.
