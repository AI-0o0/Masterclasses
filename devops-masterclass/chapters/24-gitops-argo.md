# Chapter 24 - GitOps with Argo CD

## Objectives and prerequisites

Explain desired state, reconciliation, Argo CD Application, sync, drift, and rollback. Prerequisite: Chapters 22-23. GitOps stores declarative desired state in Git and uses a reconciler to apply it; Argo CD is a Kubernetes GitOps controller.

## Problem, analogy, concept, internals

Manual `kubectl apply` leaves no reliable desired-state owner. Analogy: Git is the approved blueprint and Argo is an inspector repeatedly correcting the building. Argo watches Git and cluster state, compares them, and syncs authorized changes.

```mermaid
flowchart LR
  Git[Git desired state] --> Argo[Argo CD]
  Argo --> Cluster[Kubernetes API]
  Cluster --> Workload
  Workload --> Status[health/sync status]
```

Use GitOps for Kubernetes application state and auditability; avoid letting Terraform and Argo manage the same Deployment. Trade-off: reproducible history and drift repair versus controller complexity and commit-to-runtime delay.

## Worked example

```bash
kubectl create namespace argocd
kubectl apply -n argocd -f https://raw.githubusercontent.com/argoproj/argo-cd/v3.2.0/manifests/install.yaml
kubectl -n argocd get pods
```

Expected: Argo pods become Running. Verify the pinned release against current official docs before running; this was not run here.

### Task 24.1 (15 minutes): Application object

Write an Application pointing at a Git path and cluster namespace. Success: source, destination, and sync policy are explicit.

<details><summary>Solution</summary>Set `repoURL`, `path`, `targetRevision`, destination server/namespace, and a deliberate automated/manual sync policy.</details>

### Task 24.2 (10 minutes): drift

Change a replica count manually and predict Argo status. Success: OutOfSync and reconciliation are explained.

<details><summary>Solution</summary>Manual change differs from Git; Argo reports OutOfSync and, if automated self-heal is enabled, restores Git state.</details>

### Task 24.3 (15 minutes): rollback

Rollback by reverting a Git commit. Success: Git history remains the source of truth.

<details><summary>Solution</summary>Revert the bad manifest commit, push, observe new sync, and verify health; avoid imperative edits that Git will overwrite.</details>

## Break it and fix it

Commit an invalid manifest, inspect sync failure/events, fix the commit, and verify recovery.

## Common mistakes, cheat sheet, interview

Do not store secrets plaintext, grant Argo cluster-admin unnecessarily, or use two owners for one resource. Desired state is Git; reconciliation compares; sync applies; drift is difference; rollback is a Git revert.

## Project

Install Argo locally on kind, deploy the Helm output from Git, create drift, and recover by commit revert.

Verification: Application is Healthy/Synced; drift is visible; rollback is a Git change; no secret is committed.
