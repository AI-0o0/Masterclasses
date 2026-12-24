# Chapter 2 Lab — Stakeholder and Trust Packet

## Goal

Turn the fictional discovery evidence from Chapter 1 into a stakeholder map and an audience-aware weekly update. The exercise tests whether you can make ownership gaps visible, state what is known, plan trust-building actions, and escalate without blame or control bypass.

## Inputs and safety

Read `../../labs/ch01-discovery/transcript.md` and the Chapter 2 project instructions. The transcript is invented training material. Use only fictional role labels and supplied statements. Do not add personal or real company information, credentials, production data, or access requests. The checker is structural; it cannot prove that your inference or tone is appropriate.

## Files

- `starter/stakeholder-map.md` — copy and fill the template.
- `starter/status-update.md` — copy and fill the template.
- `check.py` — verifies required headings and selected owner/evidence fields.
- `tests/test_packet.py` — reference-packet and negative owner-field tests.
- `expected-output.txt` — deterministic successful checker output.

## Run

From the course root:

```bash
python labs/ch02-stakeholders/check.py solutions/ch02/project
python -m unittest discover -s labs/ch02-stakeholders/tests -v
```

The second command must report two passing tests. The negative test empties a decision owner and expects the checker to reject the packet.

## Acceptance criteria

The reference packet prints:

```text
Stakeholder packet check passed: required sections, owners, and evidence fields present
```

Your packet must have a stakeholder register with at least five rows, identify known and missing roles, include owner and evidence fields, contain at least two decision requests, and contain at least two risk rows with owners and mitigations. The script checks structure only; use the project rubric and self-review checklist for evidence attribution, authority, safety, and audience fit.

## Reset

No generated data or external service is used. Reset by restoring your own copied starter files. Never use this lab to test against a real customer system.
