# Chapter 25 - Deployment patterns: rolling, blue-green, canary, feature flags

## Objectives and prerequisites

Choose rollout patterns from risk, traffic, compatibility, and cost. Prerequisite: Chapters 16 and 22-24. A rolling deployment replaces instances in batches; blue-green runs two environments; canary sends a small share; a feature flag controls behavior at runtime.

## Problem, analogy, concept, internals

Replacing all instances at once enlarges blast radius. Analogy: test a new bridge lane before closing the old bridge. Controllers change ReplicaSets or routes; health signals decide progression.

```mermaid
flowchart LR
  Traffic --> Router
  Router -->|95%| Old
  Router -->|5%| Canary
  Gate{metrics} --> Router
```

Use rolling for compatible routine changes, blue-green for fast cutover, canary for measurable risk, flags for separating deploy from release. Avoid blue-green when capacity/data duplication is unaffordable; avoid canary at tiny traffic; remove stale flags. Trade-offs are capacity, complexity, speed, and blast radius.

## Worked example

```text
old digest: A
new digest: B
canary: 5% for 10 minutes
gate: 5xx < 1%, p95 < 500ms, health 200
failure: route 100% to A
```

Expected decision record names measurable gates and rollback identity; it is not a live deployment here.

### Task 25.1 (15 minutes): choose pattern

Choose a pattern for a dependency update, risky pricing algorithm, and schema migration. Success: every choice has a gate.

<details><summary>Solution</summary>Rolling for compatible dependency; canary for pricing with business correctness; expand/contract rolling for schema. Blue-green alone cannot solve incompatible data.</details>

### Task 25.2 (10 minutes): flag lifecycle

Specify owner, default, expiry, and removal for `notes_v2`. Success: flag debt is controlled.

<details><summary>Solution</summary>Default false, owner named, expiry date recorded, both paths tested, remove flag after full rollout.</details>

### Task 25.3 (15 minutes): rollback gate

Define an automatic abort condition. Success: it uses user-impact metrics.

<details><summary>Solution</summary>Abort when five-minute 5xx or latency exceeds threshold for a sustained interval; route to old digest and verify health.</details>

## Break it and fix it

Simulate a canary error-rate breach, stop promotion, route old, and record evidence.

## Common mistakes, cheat sheet, interview

Rolling is low capacity cost; blue-green is clear but doubles capacity; canary reduces blast radius but needs signal; flags add state/debt. Never call a schema-incompatible change safe solely because traffic is split.

## Project

Write a rollout plan with pattern, capacity, gate, owner, rollback, compatibility, and flag cleanup.

Verification: plan is measurable, previous version is immutable, and cleanup owner/date exists.
