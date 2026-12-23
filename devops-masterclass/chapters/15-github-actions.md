# Chapter 15 - Continuous integration with GitHub Actions

## Objectives and prerequisites

Build a pull-request workflow that tests, builds, scans, and publishes only trusted artifacts. Prerequisite: Chapter 14 and a GitHub repository. A workflow is YAML automation; a runner executes jobs; an action is reusable workflow code.

## Problem, analogy, concept, internals

Local success does not prove a pushed commit works. Analogy: CI is an independent inspector repeating the same checklist on every proposed change. GitHub schedules a workflow, creates a runner, executes steps, and reports a check status.

```mermaid
flowchart LR
  PR --> Checkout --> Test --> Build --> Scan --> Check
  Main --> Publish
```

Use `pull_request` for untrusted validation and protected environments for deployment. Pin action versions and set least-privilege `permissions`; do not expose production secrets to forked PR code. Trade-off: secure boundaries add configuration but reduce blast radius.

## Worked example

The repository's `.github/workflows/ci.yml` installs pinned Python packages, runs tests, builds the image, and invokes Trivy. Expected successful run shows green test, build, and scan jobs. It has not run here because GitHub access and dependencies are unavailable.

### Task 15.1 (15 minutes): trigger

Open a pull request and locate the workflow run. Success: event, commit SHA, and job logs are recorded.

<details><summary>Solution</summary>Open Actions, select the CI workflow, and record the run URL and SHA. Confirm the PR check is required by branch protection.</details>

### Task 15.2 (10 minutes): failure gate

Make a test fail intentionally. Success: the workflow stops before publication.

<details><summary>Solution</summary>Change an assertion, push, observe red test, and verify no publish job ran. Restore the assertion and push again.</details>

### Task 15.3 (15 minutes): permissions

Explain `contents: read` and `id-token: write`. Success: you know which belongs in CI and which belongs in OIDC deployment.

<details><summary>Solution</summary>CI needs repository read; OIDC deployment needs an identity token to exchange with AWS. Do not grant token writing to ordinary PR test jobs.</details>

## Break it and fix it

Break YAML indentation, observe workflow parse failure, and use the Actions error annotation to restore valid structure.

## Common mistakes, cheat sheet, interview

Avoid floating actions, broad permissions, secrets in logs, and publishing before tests. Workflow has triggers; job runs on a runner; step performs work; artifact is output. CI should be deterministic and fail closed.

## Project

Add PR CI with tests, image build, vulnerability scan, pinned action references, and minimal permissions.

Verification: green PR run; intentional failure blocks; no production secret appears; image uses commit identity.
