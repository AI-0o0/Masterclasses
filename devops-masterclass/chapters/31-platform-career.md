# Chapter 31 - Platform engineering, architecture decisions, career path

## Objectives and prerequisites

Design a paved path, write architecture decisions, define platform boundaries, and plan job-ready practice. Prerequisite: Chapters 0-30. Platform engineering builds internal products that make safe delivery easier. A paved path is a supported default workflow; an ADR is an architecture decision record.

## Problem, analogy, concept, internals

Every team recreating CI, observability, IAM, and deployment wastes effort. Analogy: a platform is a well-maintained road with guardrails, not a mandatory destination. A platform supplies interfaces, templates, identity, telemetry, and support while product teams own service behavior.

```mermaid
flowchart TD
  Developer --> Platform[golden path]
  Platform --> CI
  Platform --> Runtime
  Platform --> Observability
  Product[product team] --> Service[service ownership]
```

Use a platform when repeated pain is measured and users will adopt it; avoid building a central platform for one service or imposing tools without feedback. Trade-off: leverage and consistency versus platform maintenance and reduced local choice.

## Worked example

```markdown
# ADR-001: deploy Notes through Helm and Argo CD
Status: accepted
Context: Kubernetes desired state needs audit and drift repair.
Decision: Git holds Helm values; Argo reconciles; Terraform owns cluster infrastructure.
Consequences: clear ownership; extra controller; rollback is a Git revert.
```

Expected ADR names context, decision, consequences, and ownership boundary.

### Task 31.1 (15 minutes): platform user

Interview a hypothetical service team and list three repeated pains. Success: each pain has evidence and a proposed interface.

<details><summary>Solution</summary>Example: inconsistent CI -> reusable workflow; missing dashboards -> dashboard template; unsafe deploy -> protected promotion command.</details>

### Task 31.2 (10 minutes): ownership

Assign Terraform, Argo, app, and on-call ownership. Success: no resource has two active owners.

<details><summary>Solution</summary>Platform owns cluster/IAM/templates; Argo owns application desired state; product owns code, SLO, and service response.</details>

### Task 31.3 (15 minutes): career evidence

Map one portfolio artifact to Linux, Git, CI, cloud, Kubernetes, observability, and incident skill. Success: artifact has command evidence.

<details><summary>Solution</summary>Use capstone repo, CI URL, Terraform plan, kind/Argo sync, dashboard, rollback log, and postmortem.
</details>

## Break it and fix it

Delete a platform template option that users depend on; restore it, add a compatibility test, and document deprecation.

## Common mistakes, cheat sheet, interview

Do not call a collection of tools a platform without user interfaces, support, and ownership. Paved path is default; ADR records trade-off; platform product has users; golden path is a supported workflow. Strong portfolios show evidence, failure, recovery, and reasoning.

## Project

Write a platform proposal for Notes with users, interfaces, SLO, ownership, ADRs, adoption measure, and deprecation policy.

Verification: proposal avoids tool-first language; boundaries are explicit; adoption and support are measurable.
