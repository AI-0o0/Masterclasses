# Chapter 2 - Linux basics: terminal, files, permissions, users

## Objectives and prerequisites

Use a shell, navigate paths, create/read files, understand permissions, and avoid destructive commands. Prerequisite: Chapter 1. A terminal accepts commands. A shell interprets commands; Bash is one shell. A path names a file location.

## The problem

Servers often have no graphical desktop. Analogy: a warehouse has labeled aisles, boxes, owners, and access badges; Linux exposes those ideas as directories, files, users, and permissions.

## Concept and internals

Linux presents filesystems as one tree rooted at `/`. `~` means the current user's home. A user is an identity; a group is a set of users. Permission bits define read (`r`), write (`w`), and execute (`x`) access for owner, group, and others.

```mermaid
flowchart TD
  Root["/"] --> Home["/home"]
  Home --> User["/home/learner"]
  User --> Project[project]
  Project --> File[notes.txt]
```

```bash
pwd
mkdir -p devops-lab/logs
printf 'started\n' > devops-lab/logs/run.log
cat devops-lab/logs/run.log
ls -l devops-lab/logs/run.log
```

Expected: `pwd` prints an absolute directory; `cat` prints `started`; `ls -l` shows a mode such as `-rw-r--r--`. `>` replaces a file; `>>` appends; `-p` creates missing parents.

### Pattern: least privilege

Use restrictive permissions for credentials and deployment files; do not use `chmod 777` as a general fix. Trade-off: safer access requires understanding owner and group.

### Task 2.1 (10 minutes): paths

Create `lab/a/b.txt` from your home directory and print it with an absolute path. Success: the file exists.

<details><summary>Solution</summary>`mkdir -p lab/a && printf 'hello\n' > lab/a/b.txt && cat "$HOME/lab/a/b.txt"`.</details>

### Task 2.2 (15 minutes): permissions

Create `secret.txt`, run `chmod 600 secret.txt`, and inspect it. Success: only the owner has access.

<details><summary>Solution</summary>`chmod 600 secret.txt` means owner `rw`, group `---`, others `---`. Confirm with `stat -c '%A %n' secret.txt` on Linux.</details>

### Task 2.3 (10 minutes): safe deletion

Explain why `rm -rf` is dangerous before using it on a disposable directory. Success: you name `-r` and `-f`.

<details><summary>Solution</summary>`-r` recursively removes contents; `-f` suppresses prompts/errors. Inspect with `pwd` and `ls`; prefer `rm -i` while learning.</details>

## Break it and fix it

Run `cat missing.txt` and observe an error. Fix the investigation with `pwd`, `ls`, and the exact path.

## Common mistakes

- Confusing relative and absolute paths.
- Running commands copied for a different shell.
- Making secrets world-readable.
- Using `sudo` without understanding the command.

## Cheat sheet

`pwd` location; `ls` list; `cd` change; `mkdir -p` directories; `cat` read; `printf` write; `>` replace; `>>` append; `chmod` permissions; `sudo` elevated identity.

## Interview questions with answers

**What does 755 mean?** Owner can read/write/execute; group and others read/execute. **Why is `~` useful?** It refers to the current user's home. **Why avoid 777?** It grants everyone access and hides ownership mistakes.

## Project

Create `devops-lab/{bin,config,logs}`, a config file, and a log file. Set config to `640`, inspect ownership, and document commands.

Verification: tree exists; permissions are intentional; no secret is stored; `find devops-lab -maxdepth 2 -type f -print` matches your record.
