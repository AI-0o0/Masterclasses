# Chapter 8 - Advanced Git and collaboration

## Objectives and prerequisites

Use remotes, pull requests, rebase, conflict resolution, trunk-based development, and protected branches. Prerequisite: Chapter 7. A remote is another repository location; a pull request proposes a change with review and checks; rebase replays commits on a new base.

## The problem and concept

Long-lived branches drift and create large merges. Analogy: a team editing one document should exchange small paragraphs rather than diverging books. Trunk-based development keeps main releasable using short branches, CI, and feature flags.

```mermaid
flowchart LR
  Main[main: releasable] --> Branch[short branch]
  Branch --> PR[pull request]
  PR --> CI[checks + review]
  CI --> Main
```

### Pattern: merge versus rebase

Use merge when preserving topology matters or a shared branch must not be rewritten; use rebase on a private branch for a linear review history. Never rebase a branch others depend on. Trade-off: linear history versus rewritten commit IDs.

### Task 8.1 (15 minutes): remote

Add a GitHub remote, fetch, and inspect remote branches without merging. Success: local and remote refs are distinct.

<details><summary>Solution</summary>`git remote add origin URL`; `git fetch origin`; `git branch -r`. Fetch downloads refs and does not modify your branch.</details>

### Task 8.2 (15 minutes): rebase conflict

Make two branches edit one line, rebase one, resolve the conflict, and continue. Success: the final line is intentional.

<details><summary>Solution</summary>Run `git rebase main`; inspect markers; edit; `git add file`; `git rebase --continue`. Abort with `git rebase --abort` if unclear.</details>

### Task 8.3 (10 minutes): trunk rule

Write branch protection rules for main. Success: required CI, review, no force push, and small changes are listed.

<details><summary>Solution</summary>Require a pull request, passing CI, one review, and no force push; keep branches short and use flags for incomplete behavior.</details>

## Break it and fix it

Create a conflict, run `git status`, resolve marked sections, and continue. If confused, abort and restart from a clean branch.

## Common mistakes, cheat sheet, interview

Never force-push shared history, approve untested code, or merge giant branches. `fetch` downloads; `pull` integrates; `rebase` replays; `merge` joins; `reflog` helps recover refs. Trunk-based development lowers integration delay but requires reliable tests.

## Project

Create a GitHub repository, protect main, open two small pull requests, require CI, and document one conflict resolution.

Verification: main remains green; PRs show review and checks; branches are short; no force push was needed.
