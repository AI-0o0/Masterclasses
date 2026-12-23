# Chapter 14 - Testing and code quality

## Objectives and prerequisites

Write unit, integration, contract, and smoke tests; distinguish linting and formatting; make failures useful. Prerequisite: Chapters 0-13. A test is an executable claim; a unit test isolates a small function; an integration test uses real dependencies; a smoke test checks basic availability.

## Problem, analogy, concept, internals

A green build without meaningful assertions creates false confidence. Analogy: a building inspection tests foundations, wiring, and a front-door walk-through separately. Test runners discover functions, fixtures prepare state, assertions compare outcomes, and exit codes report results.

```mermaid
flowchart TD
  Unit --> Integration --> Contract --> Smoke
  Source --> Lint
  Source --> Format
```

Use a test pyramid with many fast unit tests and fewer dependency tests; do not mock every database behavior. Trade-off: speed versus realism. Use formatting and linting for consistency and defect detection; do not treat either as a substitute for tests.

## Worked example

```python
def valid_note(text: str) -> bool:
    return 1 <= len(text) <= 500

def test_valid_note():
    assert valid_note("hello")

def test_empty_note():
    assert not valid_note("")
```

Run `pytest -q`. Expected: two passing tests; dependencies are not installed in the current environment.

### Task 14.1 (10 minutes): boundary cases

Add tests for length 1 and 500, and reject 501. Success: boundaries are explicit.

<details><summary>Solution</summary>Use parameterized cases `[("a", True), ("x"*500, True), ("x"*501, False)]`.</details>

### Task 14.2 (15 minutes): integration test

Test POST then GET against PostgreSQL in Compose. Success: the created note appears in the response.

<details><summary>Solution</summary>Start Compose, configure `DATABASE_URL`, use `TestClient`, post JSON, then assert the listed text. Clean the volume after the lab.</details>

### Task 14.3 (10 minutes): quality gate

Define the CI order. Success: a failing format or test prevents build publication.

<details><summary>Solution</summary>Format check, lint, unit tests, integration tests, build, scan. Build publication occurs only after all checks pass.</details>

## Break it and fix it

Change expected text to a wrong value, observe a useful assertion failure, restore it, and rerun the focused test before the full suite.

## Common mistakes, cheat sheet, interview

Avoid flaky time/network tests, untested boundaries, and tests that share dirty state. Unit isolates; integration combines; contract checks compatibility; smoke checks availability; lint inspects; format standardizes. A test should fail for a reason a developer can act on.

## Project

Add API validation tests, database integration tests, a formatting/lint command, and a test README.

Verification: invalid note returns 422; create/list integration passes; CI order is documented; failures identify a line.
