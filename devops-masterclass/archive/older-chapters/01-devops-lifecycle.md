# Chapter 1 — DevOps culture, lifecycle, and delivery metrics

## Learning objectives and prerequisites

Define DevOps, trunk-based development, delivery metrics, and feedback loops; sketch a small path from change to production. Prerequisite: Chapter 0 and basic Git.

## Problem first

When developers hand code to an operations team only at release time, integration problems arrive late and nobody owns service health. **DevOps** is a way of working that shares responsibility for building, operating, and improving software through collaboration and automation.

## Lifecycle and metrics

A delivery lifecycle is plan → code → build → test → release → deploy → operate → learn. A **deployment** changes a running environment; a **release** makes a capability available to users. **Lead time** measures change-to-production duration; **deployment frequency** counts deployments; **change failure rate** measures deployments requiring remediation; **time to restore** measures recovery duration. These are the four commonly used delivery measures; optimize the system, not individual scorecards.

```mermaid
flowchart LR
  Plan --> Code --> Build --> Test --> Release --> Deploy --> Observe --> Learn
  Learn --> Plan
```

**Trunk-based development** integrates small changes into one shared main branch frequently, using short-lived branches. Use it when CI is reliable and changes can be kept small; avoid forcing it when access controls or integration constraints require longer isolation. Trade-off: faster feedback, with a need for disciplined tests and feature flags.

### Task 1.1 (10 minutes): measure a change
Pick one recent change and estimate merge-to-deploy time and recovery time if it failed. Success check: each metric has a stated start/end event.

<details><summary>Solution</summary>Define events first: lead time starts at first commit and ends in production; restore time starts at incident detection and ends when service is healthy. Estimates are useful only when measured consistently.</details>

## Worked example

A safe small-change workflow:

```sh
git switch -c change/add-health-doc
git add app/README.md
git commit -m "Document API health check"
git push -u origin change/add-health-doc
```

Expected: a short-lived branch containing one reviewable change. Merge only after automated checks pass. A **continuous integration (CI)** check automatically builds/tests changes on integration.

### Task 1.2 (15 minutes): make work visible
Draw your current change path and mark where a test or user signal returns feedback. Success check: diagram has an owner and a feedback point at each handoff.

<details><summary>Solution</summary>Use the lifecycle diagram above; assign code review, CI, deployment, and production observation to named roles or the same small team.</details>

## Common mistakes and debugging

- Counting commits as deployments: count production changes that users can receive.
- Optimizing frequency while failures rise: review all four measures together.
- Long-lived branches: merge small increments and use flags for incomplete user-facing work.

## Project

Write a one-page workflow for the Notes API with branch rule, CI gate, deploy owner, and metric definitions.

Verification: workflow names all lifecycle stages, gives exact metric boundaries, and explains trunk-based development trade-offs.

## References

[DORA capabilities](https://dora.dev/capabilities/), [DORA metrics](https://dora.dev/guides/dora-metrics/).
