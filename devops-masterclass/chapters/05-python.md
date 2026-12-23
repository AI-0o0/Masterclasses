# Chapter 5 - Python for automation

## Objectives and prerequisites

Use a virtual environment, functions, arguments, JSON, HTTP, and exceptions to automate an operational check. Prerequisite: Chapters 0-4. Python is an interpreted programming language; a virtual environment isolates project packages.

## The problem and concept

Bash is excellent for process composition but awkward for structured data and tests. Analogy: Bash is a tool belt; Python is a small workshop with reusable parts. Python imports modules, calls functions, raises exceptions, and serializes structured values.

```mermaid
flowchart LR
  Args --> Python
  Python --> HTTP[API request]
  HTTP --> JSON[decode JSON]
  JSON --> Decision[exit status]
```

```python
# check_health.py
import json
import sys
from urllib.request import urlopen

url = sys.argv[1] if len(sys.argv) == 2 else "http://127.0.0.1:8000/health"
try:
    with urlopen(url, timeout=5) as response:
        data = json.load(response)
    if data.get("status") != "ok":
        raise RuntimeError(f"unexpected response: {data}")
except Exception as error:
    print(f"unhealthy: {error}", file=sys.stderr)
    raise SystemExit(1)
print(f"healthy: {url}")
```

Run `python check_health.py https://example.com/`. Expected: likely failure because that URL is not the Notes health contract; run against the API to expect `healthy`. This exact script has not been run in the current environment.

### Task 5.1 (10 minutes): function

Move the request into `check(url)` returning a Boolean. Success: the caller chooses exit code.

<details><summary>Solution</summary>Return `True` after checking JSON and `False` in the exception handler; call `raise SystemExit(0 if check(url) else 1)`.</details>

### Task 5.2 (15 minutes): JSON file

Read URLs from `targets.json` and check each. Success: malformed JSON fails clearly.

<details><summary>Solution</summary>Use `json.load(open(...))` inside `try/except (OSError, json.JSONDecodeError)` and print the filename in the error.</details>

### Task 5.3 (15 minutes): test a pure function

Write a test for a function that classifies status `200` as healthy and `503` as unhealthy. Success: both cases pass.

<details><summary>Solution</summary>Use pytest parameterization or two assertions; keep the HTTP call outside the pure function so tests need no network.</details>

## Break it and fix it

Change the JSON key from `status` to `state`, run against the API, and observe the contract failure. Restore the key and add a test.

## Common mistakes, cheat sheet, interview

Use virtual environments, timeouts, explicit exception handling, and tests for pure logic. `python -m venv .venv` isolates; `import` loads a module; `try/except` handles expected failures; `json` encodes structured data. A timeout prevents a hung automation job; catching `Exception` at the boundary is useful when paired with clear reporting.

## Project

Build `ops_check.py` that reads targets, checks health, writes a JSON report, and exits non-zero if any target fails.

Verification: report contains target, status, latency, and error; malformed input fails; no secret is logged.
