# Chapter 30 - Performance, scaling, disaster recovery, and cost control

## Objectives and prerequisites

Measure latency, load-test safely, scale horizontally, define RTO/RPO, restore data, and control cost. Prerequisite: Chapters 17-29. RTO is recovery time objective; RPO is recovery point objective; horizontal scaling adds instances; vertical scaling adds capacity to one instance.

## Problem, analogy, concept, internals

A service can be fast in a quiet lab and fail under load or recovery. Analogy: a shop needs more tills for a queue, stock backups for disaster, and a budget for rent. Queues, CPU, database connections, and network become bottlenecks; autoscalers react to signals.

```mermaid
flowchart LR
  Load --> Queue --> API --> DB
  Metrics --> Autoscaler --> API
  Backup --> Restore --> Recovery
```

Use horizontal scaling for stateless API work; use vertical/database tuning for bottlenecks that cannot distribute. Use multi-AZ and backups according to impact; avoid expensive redundancy without an SLO. Trade-off: resilience and performance versus capacity cost and complexity.

## Worked example

```text
RTO: 30 minutes
RPO: 15 minutes
backup: every 15 minutes
restore test: monthly
scale gate: p95 > 500ms for 10 minutes
```

Expected: recovery promises match backup frequency and tested procedure; this is a design exercise.

### Task 30.1 (15 minutes): bottleneck

Classify high CPU, high DB connections, and slow external API. Success: each has a measurement and likely action.

<details><summary>Solution</summary>CPU may need code/replicas; DB connections may need pool/DB capacity; external latency needs timeout, retry budget, caching, or dependency escalation.</details>

### Task 30.2 (15 minutes): restore

Write a restore verification checklist. Success: it tests data and application behavior.

<details><summary>Solution</summary>Restore isolated database, run schema checks, count and sample rows, start API, test health/create/list, record duration and gaps.</details>

### Task 30.3 (10 minutes): cost review

List three cost levers that do not reduce the SLO below target. Success: trade-off is named.

<details><summary>Solution</summary>Right-size, shut down non-production, set log retention, reduce unused public IP/NAT, and use scaling; validate against SLO.
</details>

## Break it and fix it

Set an intentionally low connection pool in staging, trigger load, inspect saturation, restore setting, and verify recovery.

## Common mistakes, cheat sheet, interview

Do not load-test production without approval, promise RTO without restore test, or optimize before measuring. p95 is percentile latency; RTO is time; RPO is data loss window. Cost control is an operational constraint.

## Project

Create a performance test plan, capacity model, DR runbook, restore evidence template, and monthly cost review.

Verification: bottlenecks have signals; RTO/RPO are tested; teardown and retention are explicit; cost owner exists.
