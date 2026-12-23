# Chapter 28 - DevSecOps: scanning, secrets, supply chain

## Objectives and prerequisites

Scan source, dependencies, images, IaC, and secrets; create a provenance-aware release boundary. Prerequisite: Chapters 14-27. DevSecOps integrates security into delivery; a vulnerability is a weakness; provenance records where an artifact came from.

## Problem, analogy, concept, internals

Late security review makes fixes expensive. Analogy: inspect materials at receiving, not after the building opens. CI runs scanners; policies classify findings; registry stores immutable images; runtime identity limits impact.

```mermaid
flowchart LR
  Source --> SecretScan --> DependencyScan --> IaCScan --> ImageScan --> Sign[provenance/sign]
```

Use layered scans with severity policy and exceptions that expire; do not fail every build on an untriaged informational result. Trade-off: protection versus false positives and pipeline time.

## Worked example

```bash
trivy fs --scanners vuln,secret,misconfig .
trivy image --severity HIGH,CRITICAL notes-api:dev
```

Expected: findings table and non-zero exit when policy finds blocking issues. Not run here because Trivy/Docker are unavailable.

### Task 28.1 (10 minutes): secret response

Pretend an AWS key is committed. List first actions. Success: revoke precedes cleanup.

<details><summary>Solution</summary>Stop use, revoke/rotate key, inspect access logs, remove from source/history, scan again, and document incident.</details>

### Task 28.2 (15 minutes): policy

Set a blocking threshold and exception expiry. Success: owner and date are mandatory.

<details><summary>Solution</summary>Block critical/high exploitable findings; exceptions require risk, owner, justification, compensating control, and expiry.</details>

### Task 28.3 (15 minutes): supply chain

Describe how commit SHA, digest, scan, and deployment record connect. Success: production artifact is traceable.

<details><summary>Solution</summary>CI builds from SHA, records scan, pushes immutable digest, and CD deploys that digest with an auditable environment record.</details>

## Break it and fix it

Add a deliberately fake token pattern to a disposable file, run a secret scanner, remove it, rotate if real, and rerun.

## Common mistakes, cheat sheet, interview

Never suppress findings silently or store secrets in images. Scan source/dependencies/IaC/images; rotate leaks; pin dependencies; least privilege reduces blast radius. A scan is evidence, not a guarantee.

## Project

Add secret, dependency, IaC, and image scanning to CI with documented severity policy and expiring exceptions.

Verification: intentional test finding blocks; clean run passes; exception record has owner/date; no real secret exists.
