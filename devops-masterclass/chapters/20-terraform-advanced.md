# Chapter 20 - Advanced Terraform: modules, state, environments

## Objectives and prerequisites

Use modules, remote state, workspaces or directories, imports, and safe upgrades. Prerequisite: Chapter 19. A module is reusable Terraform configuration; remote state stores state in a shared backend; drift is difference between desired and real infrastructure.

## Problem, analogy, concept, internals

One giant configuration mixes environments and ownership. Analogy: modules are standardized building plans; state is the registry of addresses. Terraform loads modules, locks state, refreshes resources, and applies a dependency graph.

```mermaid
flowchart LR
  Root[environment root] --> Network[module]
  Root --> Service[module]
  Root --> Data[module]
  Backend[(locked remote state)] --> Root
```

Use modules for stable repeated boundaries and separate state for blast-radius isolation; do not abstract one resource prematurely. Trade-off: consistency versus indirection and versioning.

### Task 20.1 (15 minutes): module contract

Define module inputs, outputs, and ownership. Success: caller does not reach into module internals.

<details><summary>Solution</summary>Inputs are typed variables; outputs are stable values; resources remain internal. Version module changes and test plans.</details>

### Task 20.2 (15 minutes): state safety

Describe backend locking, encryption, access, and backup. Success: all four are named.

<details><summary>Solution</summary>Use an encrypted remote backend, lock concurrent operations, restrict IAM, and back up/version state.</details>

### Task 20.3 (10 minutes): drift

Change a resource manually and predict plan output. Success: drift is detected or a limitation is named.

<details><summary>Solution</summary>Refresh/plan compares real API state to configuration; import unmanaged resources rather than recreating blindly.</details>

## Break it and fix it

Delete a disposable resource outside Terraform, run plan, and restore through apply only after review.

## Common mistakes, cheat sheet, interview

Do not share one state across unrelated blast radii, hide secrets in outputs, or upgrade providers without a plan. Module is reusable code; backend is state storage; lock prevents races; drift is divergence.

## Project

Split network, service, and database into modules with dev/staging roots and a remote-state design.

Verification: module interfaces typed; state ownership documented; plan is environment-specific; no state committed.
