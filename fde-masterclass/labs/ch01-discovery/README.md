# Discovery Interview Lab

## Goal

Turn a scripted fictional interview into an evidence-grounded discovery packet. The tests are deterministic and offline; no LLM, external service, customer data, or credential is used.

## Scenario and inputs

`transcript.md` contains short interview excerpts from Ledgerly's sponsor, analyst, data owner, and security/IT gatekeeper. Statements conflict by design. The student must separate facts by provenance, preserve contradictions, and create testable assumptions.

## Deliverables

- `transcript.md` — fictional interview material.
- `starter/` — artifact outlines.
- `check.py` — structural/ownership checker.
- `tests/test_packet.py` — positive and negative tests.
- `expected-output.txt` — expected model packet validation output.
- `solutions/ch01/project/` — full reference packet.

## Run

From course root:

```bash
python labs/ch01-discovery/check.py solutions/ch01/project
python -m unittest discover -s labs/ch01/tests -v
```

Expected checker output:

```text
Discovery packet check passed: required artifacts and ownership fields present
```

Tests check packet file presence, required template headings, at least five owned/validated assumption entries, and at least four risks with owners/mitigations. A structural pass does not prove the assumptions are sensible; use Chapter 1's rubric and peer review.

## Acceptance criteria

- All four requested artifacts exist.
- Discovery notes include every required template heading.
- Assumptions have owner and validation text.
- Stakeholder map includes role, influence/interest, next action, and communication.
- Decision memo contains evidence, counter-evidence/open questions, non-goals, and owned mitigations.
- All tests run offline with standard-library `unittest`.

## Safety and reset

All transcript content is fictional. The checker reads files but does not modify them. Tests write temporary fixtures to a temporary directory and clean it up.
