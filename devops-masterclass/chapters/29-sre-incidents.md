# Chapter 29 - SRE: SLOs, error budgets, incidents, postmortems

## Objectives and prerequisites

Define SLI, SLO, error budget, incident roles, mitigation, and postmortem. Prerequisite: Chapters 26-28. An SLI is a measured indicator; an SLO is a target; an error budget is allowed unreliability; an incident harms users or operations.

## Problem, analogy, concept, internals

Perfect reliability is impossible and expensive. Analogy: a train timetable promises an arrival percentage, leaving a controlled delay budget for improvement. SRE measures valid events, computes success, compares to target, and changes release policy.

```mermaid
flowchart LR
  Detect --> Triage --> Mitigate --> Verify --> Communicate --> Learn
  Learn --> Action
```

Use SLOs for user-impact decisions; avoid precise targets before baseline data. Trade-off: explicit risk and investment versus measurement and alert discipline.

## Worked example

For 99.5% monthly availability over 30 days: allowed failure is 0.5%, or about 216 minutes. The calculation is `30 * 24 * 60 * 0.005`. Verify the SLI definition excludes planned maintenance only if policy says so.

### Task 29.1 (10 minutes): SLI

Define successful Notes requests. Success: denominator and exclusions are explicit.

<details><summary>Solution</summary>Count valid user requests returning 2xx/3xx divided by all eligible requests; define synthetic and client-error treatment separately.</details>

### Task 29.2 (15 minutes): incident drill

List first five actions for database outage. Success: mitigation precedes root-cause deep dive.

<details><summary>Solution</summary>Acknowledge, assign commander, check signals, rollback/disable change, verify user path, communicate, then investigate.</details>

### Task 29.3 (15 minutes): postmortem

Write impact, timeline, cause, what helped, and owned actions. Success: no blame language and due dates exist.

<details><summary>Solution</summary>Describe system conditions, attach evidence, and assign corrective actions with owner and date.</details>

## Break it and fix it

Simulate a false alert caused by a bad query, correct the query, and document why the old signal was not actionable.

## Common mistakes, cheat sheet, interview

SLI measures; SLO targets; budget guides risk; incident commander coordinates; postmortem improves systems. Do not page without an action or write a postmortem without owners.

## Project

Create Notes SLOs, error budget policy, incident runbook, and simulated outage postmortem.

Verification: calculations reproducible; alert has action; timeline and impact are documented; follow-ups owned.
