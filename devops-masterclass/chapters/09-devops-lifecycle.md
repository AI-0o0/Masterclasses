# Chapter 9 - DevOps culture, lifecycle, and delivery metrics

## Objectives and prerequisites

Explain DevOps, feedback loops, trunk-based delivery, and the four delivery metrics. Prerequisite: Chapters 0-8.

## Problem, analogy, concept, internals

Handoffs make failures arrive late. DevOps is shared responsibility for building, operating, and improving software. Analogy: a relay team wins by improving handoffs and the track, not by blaming one runner. The lifecycle is plan, code, build, test, release, deploy, operate, and learn. Metrics measure the pipeline: lead time, deployment frequency, change failure rate, and time to restore.

```mermaid
flowchart LR
  Plan --> Code --> Build --> Test --> Deploy --> Operate --> Learn
  Learn --> Plan
```

Use trunk-based development when CI is reliable and changes are small; avoid it when integration or regulatory boundaries require isolation. Trade-off: fast feedback and low merge cost versus discipline around tests and flags.

## Worked example

```text
commit: 09:00
production: 09:42
lead time: 42 minutes
deployments this week: 8
failed deployments: 1
change failure rate: 12.5%
restore: 18 minutes
```

Expected: each metric has defined events and a time window; do not compare teams using inconsistent definitions.

### Task 9.1 (10 minutes): metric boundaries

Define the start/end event for each metric. Success: no definition says simply “when it feels done.”

<details><summary>Solution</summary>Lead time starts at first commit and ends in production; frequency counts production deployments; failure rate counts deployments needing remediation; restore starts detection and ends recovery.</details>

### Task 9.2 (15 minutes): feedback map

Draw where code review, CI, health checks, and user signals return feedback. Success: every handoff has an owner.

<details><summary>Solution</summary>Use the lifecycle diagram and assign review, CI, deployment, observation, and incident ownership to the service team.</details>

### Task 9.3 (10 minutes): improvement choice

Choose one bottleneck and propose one experiment. Success: it has a measure and time box.

<details><summary>Solution</summary>Example: reduce PR wait from 2 hours to 30 minutes in two weeks by parallelizing tests; measure median wait daily.</details>

## Break it and fix it

Pretend a deployment frequency dashboard counts commits. Explain why it is wrong, then change the query to count production deployment events.

## Common mistakes, cheat sheet, interview

Avoid vanity metrics, blame, and equating more deployments with better delivery. Flow is plan-to-production; failure rate is remediation share; restore is recovery duration. High frequency with high failure is not improvement. Psychological safety enables accurate incident information.

## Project

Write a Notes API delivery agreement with workflow, owners, four metric definitions, and one improvement experiment.

Verification: all metrics have exact boundaries; workflow includes learn; project names a feedback source.
