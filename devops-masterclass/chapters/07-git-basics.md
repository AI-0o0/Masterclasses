# Chapter 7 - Git basics

## Objectives and prerequisites

Create a repository, commit changes, inspect history, branch, and restore safely. Prerequisite: Chapters 0-6. Git is a distributed version-control system; a repository stores history; a commit is a recorded snapshot.

## The problem and concept

Without history, a change is a risky overwrite. Analogy: Git is a time machine with named checkpoints. The working tree is your files; the index is the proposed next snapshot; `HEAD` names the current commit.

```mermaid
flowchart LR
  Files[working tree] -->|git add| Index[index]
  Index -->|git commit| History[commit history]
  History -->|git switch| Files
```

```bash
git init notes-lab
cd notes-lab
printf '# Notes API\n' > README.md
git add README.md
git commit -m 'Document project'
git log --oneline -1
```

Expected: repository initialization, a commit summary, and one short commit ID. `git add` stages; `git commit` records; `--oneline` shortens history.

### Pattern: small commits

Use one coherent change per commit; avoid mixing formatting, behavior, and cleanup. Trade-off: review and rollback improve, while discipline takes time.

### Task 7.1 (10 minutes): status

Edit README, run `git status`, and identify the unstaged change. Success: you can state what will be committed.

<details><summary>Solution</summary>`git status --short` shows ` M README.md`; stage only the intended file and inspect `git diff --cached`.</details>

### Task 7.2 (15 minutes): branch

Create a branch, commit a change, and switch back. Success: main does not contain the branch commit until merge.

<details><summary>Solution</summary>`git switch -c docs/change`; edit; `git add`; `git commit`; `git switch main`; inspect with `git log --all --oneline`.</details>

### Task 7.3 (10 minutes): recover

Create an uncommitted edit, inspect the diff, and restore only that file. Success: it returns to committed content.

<details><summary>Solution</summary>Inspect `git diff`, then `git restore README.md`. Never restore before checking the diff because it discards work.</details>

## Break it and fix it

Stage the wrong file, inspect `git diff --cached`, and unstage with `git restore --staged file`. Verify with `git status`.

## Common mistakes, cheat sheet, interview

Do not commit secrets, skip `status`, or restore blindly. `init` starts; `status` inspects; `add` stages; `commit` records; `log` reads; `switch` changes; `diff` compares. Git stores snapshots. A commit is local until pushed.

## Project

Put the Notes API in Git with a README, `.gitignore`, three focused commits, and a feature branch.

Verification: `git status` is clean; history is readable; no secrets or `.venv` are tracked; branch diff is reviewable.
