# Chapter 7 — Deployment patterns

## Learning objectives and prerequisites

Compare rolling, blue-green, canary, and feature flags; select a pattern from risk and capacity. Prerequisite: Chapters 0–6.

## Problem first

Replacing every instance at once increases outage risk. A deployment pattern controls how old and new versions share traffic.

## Patterns and trade-offs

**Rolling deployment** replaces instances in batches. Use it for routine compatible changes; avoid it when old and new versions cannot coexist. Trade-off: low capacity cost, gradual mixed-version behavior.

**Blue-green deployment** runs two complete environments and switches traffic. Use it for fast rollback and a strong pre-switch test; avoid it when duplicating databases or capacity is too costly. Trade-off: clear cutover, roughly double application capacity during the switch.

**Canary deployment** sends a small traffic percentage to the new version before widening it. Use it for uncertain high-impact changes with measurable signals; avoid it with too little traffic to produce meaningful evidence. Trade-off: reduced blast radius, more routing and analysis complexity.

**Feature flag** is runtime configuration that enables a code path for selected users. Use it to merge incomplete work and separate deploy from release; avoid permanent flags. Trade-off: safer release control, flag debt and test combinations.

```mermaid
flowchart LR
  LB[Load balancer] --> Blue
  LB -. switch .-> Green
  Canary -. 5% .-> LB
  Flag --> API
```

### Task 7.1 (10 minutes): choose a pattern

Choose a pattern for a backward-compatible dependency update, a risky pricing algorithm, and a schema migration. Success check: each choice names a measurable rollback signal.

<details><summary>Solution</summary>Dependency update: rolling with error-rate health gate. Pricing algorithm: canary plus a business correctness metric. Schema migration: expand/contract with rolling deploy; blue-green alone does not solve incompatible shared data.</details>

### Task 7.2 (15 minutes): flag design

Specify a `notes_v2` flag with default off, owner, expiry date, and rollback action. Success check: the flag can be removed after rollout.

<details><summary>Solution</summary>Store `NOTES_V2=false` as config, assign an owner, set an expiry date, test both paths, and delete the old path and flag after 100% rollout. Rollback sets the flag false without rebuilding.</details>

## Worked example

```text
old digest: sha256:aaa
new digest: sha256:bbb
canary: 5% for 10 minutes
gate: 5xx rate < 1%, p95 latency < 500 ms, /health = 200
action on failure: route 100% to sha256:aaa
```

Expected decision record: the new digest receives traffic only after the gate is defined; failure returns to the old digest. This is a documented exercise, not a live deployment.

## Common mistakes and debugging

- Calling two versions “blue-green” while sharing incompatible schema: check compatibility first.
- Canary with no baseline: compare against the old version over the same window.
- Flags never removed: track expiry in backlog and alert on stale flags.

## Project

Write a rollout plan for the Notes API, including pattern, capacity, gate, owner, rollback, and flag cleanup.

Verification: plan names a measurable gate, a previous image digest, and a database compatibility strategy.

## References

[ECS deployment options](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/deployment-types.html), [feature flags overview](https://martinfowler.com/articles/feature-toggles.html).
