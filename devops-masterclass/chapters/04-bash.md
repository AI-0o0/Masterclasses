# Chapter 4 - Bash scripting

## Objectives and prerequisites

Write scripts with arguments, variables, conditions, loops, exit codes, and cleanup. Prerequisite: Chapters 0-3. A script is executable text; an exit code is its numeric result, conventionally zero for success.

## The problem and concept

Manual checks drift. Analogy: a checklist becomes a repeatable recipe. Bash expands variables and starts child processes; `set -Eeuo pipefail` exposes common failures. Quote variables to prevent word splitting.

```mermaid
flowchart TD
  Input[URL argument] --> Validate
  Validate -->|valid| Curl[curl]
  Validate -->|missing| Error[non-zero exit]
  Curl --> Result{status}
  Result -->|success| Good[print healthy]
  Result -->|failure| Error
```

Create `health.sh`:

```bash
#!/usr/bin/env bash
set -Eeuo pipefail
url=${1:?usage: health.sh URL}
if curl --fail --silent --show-error --max-time 5 "$url" >/dev/null; then
  printf 'healthy: %s\n' "$url"
else
  printf 'unhealthy: %s\n' "$url" >&2
  exit 1
fi
```

Run `chmod +x health.sh && ./health.sh https://example.com/`. Expected: `healthy: https://example.com/`, exit 0.

### Task 4.1 (10 minutes): status code

Print the HTTP status. Success: three digits appear.

<details><summary>Solution</summary>`status=$(curl --silent --output /dev/null --write-out '%{http_code}' "$url")`; print it and test whether it starts with `2`.</details>

### Task 4.2 (15 minutes): loop

Check three URLs and fail if one fails. Success: all inputs are tested.

<details><summary>Solution</summary>`failed=0; for url in "$@"; do ./health.sh "$url" || failed=1; done; exit "$failed"`.</details>

### Task 4.3 (10 minutes): cleanup

Create a temporary directory and clean it on exit. Success: it disappears.

<details><summary>Solution</summary>`tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT`; inspect the path before using it.</details>

## Break it and fix it

Run the script without an argument. The `${1:?}` guard must fail with usage. Fix it by passing a URL, not by deleting the guard.

## Common mistakes, cheat sheet, interview

Avoid unquoted variables, missing shebangs, unchecked `rm`, and ignored exit codes. `$1` is an argument; `$(...)` substitutes output; `&&` requires success; `||` handles failure; `trap` runs cleanup. `pipefail` preserves failures in pipelines. Non-zero exit lets CI and alerts detect failure.

## Project

Write `deploy-check.sh` that validates required commands, checks API health, prints disk usage, and exits non-zero on failure.

Verification: missing command fails; unhealthy URL fails; output is readable; ShellCheck passes when installed.
