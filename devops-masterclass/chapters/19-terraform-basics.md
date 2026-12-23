# Chapter 19 - Terraform basics

## Objectives and prerequisites

Write variables, resources, outputs, providers, and plans. Prerequisite: Chapters 17-18. Terraform is declarative infrastructure as code; a provider translates configuration to an API; state records managed identity.

## Problem, analogy, concept, internals

Console changes are hard to reproduce. Analogy: Terraform is a blueprint comparer. It loads configuration and state, refreshes reality, computes a dependency graph, and proposes a plan.

```mermaid
flowchart LR
  HCL[configuration] --> Init --> Validate --> Plan --> Apply
  State[(state)] <--> Plan
  Apply --> AWS
```

Use Terraform for long-lived cloud infrastructure; do not have two tools manage the same object. Trade-off: repeatability versus state and provider upgrade work.

## Worked example

The repository `infra/` pins Terraform and AWS provider versions and creates ECR/log group. Run `terraform fmt -check`, `terraform init -backend=false`, `terraform validate`, and `terraform plan`. Expected: format/validation pass and plan describes resources. Not run here because Terraform is unavailable.

### Task 19.1 (10 minutes): variable

Add a region variable and output. Success: plan changes when a variable changes.

<details><summary>Solution</summary>Declare typed variable, use `var.aws_region` in provider, and output a resource attribute.</details>

### Task 19.2 (15 minutes): dependency

Explain why an output referencing a resource waits for creation. Success: implicit reference is named.

<details><summary>Solution</summary>Terraform graph sees the resource reference and orders creation before output evaluation.</details>

### Task 19.3 (15 minutes): plan review

Inspect a plan and mark create, update, replace, and destroy. Success: destructive actions are explicitly approved.

<details><summary>Solution</summary>Review plan output and reject unexpected destroy/replace; use refresh and state inspection to diagnose drift.</details>

## Break it and fix it

Change an immutable resource attribute in a disposable plan, observe replacement, and revert before apply.

## Common mistakes, cheat sheet, interview

Never commit state or apply an unreviewed plan. `init` downloads providers; `fmt` formats; `validate` checks configuration; `plan` previews; `apply` changes; `destroy` deletes. Declarative means desired state, not procedural steps.

## Project

Create a pinned Terraform ECR/log-group stack with variables, outputs, format/validate CI, plan artifact, and destroy instructions.

Verification: no credentials in HCL; plan reviewed; provider lock committed; destroy is documented.
