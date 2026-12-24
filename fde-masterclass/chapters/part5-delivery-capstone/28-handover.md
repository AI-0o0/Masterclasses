# Chapter 28: Handover and Operations

## Title and Overview

**Could the next operator recover the service without calling you?**

A handover is complete when the receiving team can run, diagnose and recover the service with its own access. A runbook is the set of instructions it follows when something goes wrong.

- **Try this:** Let a deputy handle a practice failure while you watch. Record where they need help.
- **What success looks like:** You can show which responsibilities have transferred and which still depend on you.

**Fictional customer:** Beacon Dispatch asks, “Send the wiki and close the project.”

## Learning Objectives

After this chapter you can:

- Write a recovery step with a clear stopping point.
- Check that a deputy can work independently.
- Verify that the recovered queue contains the right jobs.
- Reproduce the `lost-jobs` outcome and explain its consequences.

### Operator card: dispatch silence

**Role:** queue reader. A *manifest* is the sender’s list describing a delivered file or batch. Check that its sequence is the next one expected. If there is no ready file, keep dispatch manual and contact the sender. If a ready file has no matching checkpoint—the saved record of the last completed work—keep its ID and contact the pipeline owner. Only the release operator may restore a backup. Before restarting, compare the actual job IDs and amounts. The lab checks counts only; a real recovery must check each job.

### Architecture and operating runbooks

Draw which systems send and store data, where access changes hands, and who owns each part. A runbook is a set of operator instructions. Start with what the operator sees. List the account they need, safe checks, when to stop, how to restore service and whom to call.

**Figure 28.1 — Architecture and operating runbooks: decision path**

```text
late manifest -> check producer -> inspect checkpoint -> safe stop
```

#### Monday at the customer — fictional composite

A dashboard is green but yesterday’s manifest is still current.

- **Tempting wrong move:** restart every worker.
- **What to check first:** Compare the expected batch ID with the last one the worker finished.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** duplicate dispatch.
- **What to do now:** Compare source sequence with the committed checkpoint before restarting anything.
- **When to reconsider:** the producer confirms a new complete batch.

<details><summary>Common misconceptions and interview practice: What makes a recovery step executable?</summary>

Write a step like “If batch 12 is complete, compare its row count with the receipt. Stop if the counts differ.”

[Compare your decision with the worked example](../../solutions/ch28/exercise-1.md).

</details>

## Mid-chapter Exercises

1. [Architecture and operating runbooks](../../exercises/ch28/1.md) · [Model answer](../../solutions/ch28/exercise-1.md)
2. [Training, ownership and bus factor](../../exercises/ch28/2.md) · [Model answer](../../solutions/ch28/exercise-2.md)
3. [Maintenance and upgrades](../../exercises/ch28/3.md) · [Model answer](../../solutions/ch28/exercise-3.md)

### Training, ownership and bus factor

If only one person can operate the service, the team depends too much on that person. This is sometimes called a low *bus factor*. To practise a handover, let the customer operate the service while the author watches silently. Give the main operator and backup their own approved accounts, then test each person separately.

**Figure 28.2 — Training, ownership and bus factor: decision path**

```text
author demonstrates -> deputy performs -> operator explains -> sign-off
```

#### Monday at the customer — fictional composite

Only the author can view the queue.

- **Tempting wrong move:** share a privileged login for rehearsal.
- **What to check first:** Ask the deputy to open a sample case using their own account while the author stays silent.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** a handover that fails during absence.
- **What to do now:** Request scoped operator access and repeat the drill under the deputy’s own identity.
- **When to reconsider:** the deputy diagnoses a fresh scenario unaided.

<details><summary>Common misconceptions and interview practice: How do you demonstrate transfer?</summary>

Let the deputy diagnose and recover a new case. Record what they did and where they needed help. Have both teams review the result.

[Compare your decision with the worked example](../../solutions/ch28/exercise-2.md).

</details>

### Maintenance and upgrades

Record the installed version, who owns its settings, when credentials need review and how to install an update. Practise restoring the data as well as the program. Review the steps after the file format or team changes.

**Figure 28.3 — Maintenance and upgrades: decision path**

```text
backup -> isolated restore -> compare totals -> release decision
```

#### Monday at the customer — fictional composite

An old binary starts against a changed schema but reads no jobs.

- **Tempting wrong move:** treat process health as restore success.
- **What to check first:** Compare pending job IDs and amounts before and after the restore.

#### Tradeoffs and failure walkthrough

- **Risk if you take the shortcut:** silent loss of pending work.
- **What to do now:** Pause the upgrade and restore the compatible snapshot in isolation.
- **When to reconsider:** a restored sample reconciles to source totals.

<details><summary>Common misconceptions and interview practice: When should vendor support step back?</summary>

Step back once the receiving team has named owners, demonstrated recovery and agreed who handles future updates.

[Compare your decision with the worked example](../../solutions/ch28/exercise-3.md).

</details>

## Chapter Project

### Overview, customer context and learning goals

**Your task:** Transfer recovery authority to a customer operator.

**Work through one case first.** In `deputy`, three jobs are pending before the restore and three afterward. That passes the sample comparison. Three different jobs could give the same count, so compare IDs as well in a real drill.

### Functional requirements

1. Implement `decide(primary, deputy, access, independent, snapshot, restored)`. Derive results from inputs, never the case name or expected column.
2. Run each example twice. Check that the input stays unchanged and the answer stays the same.
3. Write a short note for the duty manager. Could the deputy recover without the author’s account or advice? Include a safe next step and who will take it.

### Non-functional requirements

Use only the supplied snapshot values. The exercise does not restore a real queue or make network calls. Use the case ID in an error message instead of copying private records.

### Deliverables and file responsibilities

```text
labs/ch28-handover/README.md           setup and starter command
labs/ch28-handover/starter.py          learner implementation
labs/ch28-handover/cases.json          scenario inputs and acceptance labels
labs/ch28-handover/expected-output.txt exact reference transcript
labs/ch28-handover/tests/test_ch28.py contract, replay and transcript checks
solutions/ch28/reference.py        executable reference
solutions/ch28/decision.md         owner handoff
solutions/ch28/exercise-1.md     worked exercise 1
solutions/ch28/exercise-2.md     worked exercise 2
solutions/ch28/exercise-3.md     worked exercise 3
```

### Step-by-step guide

1. Walk through `deputy`. List the inputs and the rule that determines the answer.
2. Predict `lost-jobs` before writing code. Which rule should run first if two rules apply?
3. Follow the [lab instructions](../../labs/ch28-handover/README.md), compare results, then hand the decision to a peer without coaching them.

### Acceptance criteria

First test your own `starter.py` in Git Bash. Without `FDE_EXERCISE`, the tests run the supplied solution.

```bash
FDE_EXERCISE=28 python -m unittest discover -s labs/ch28-handover/tests -v
```

Then compare with the reference:

```bash
python solutions/ch28/reference.py
python -m unittest discover -s labs/ch28-handover/tests -v
```

All tests should pass. The reference prints these lines:

```text
deputy: handover-review
single-owner: ownership-gap
revoked: repeat-drill
coached: repeat-drill
lost-jobs: restore-gap
```

### Scoring rubric

| Area | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Problem and scope | Repeats request | Names user | Explains underlying task | Names exclusions and owner |
| Correctness and data | Hardcoded labels | Happy case | All fixtures pass | New boundary case passes |
| Reliability and security | Exposes inputs | Handles errors | Safe repeatable output | Access loss rehearsed |
| Communication and handover | No note | Generic advice | Evidence and owner | Peer reproduces recovery |

### Self-review checklist

Could the deputy recover without the author’s account or advice? Give your note to a peer and ask them to point to the evidence for their answer.

### Stretch goals

- Combine the last failure with an empty input and define a safe precedence rule.
- Add a versioned decision history and a sanitized change summary for the duty manager.

### Reference solution

[Implementation](../../solutions/ch28/reference.py) · [Handoff](../../solutions/ch28/decision.md)

## Recap

- Compare source sequence with the committed checkpoint before restarting anything.
- Request scoped operator access and repeat the drill under the deputy’s own identity.
- Pause the upgrade and restore the compatible snapshot in isolation.
- Retain the reviewed case and version.
- Rehearse recovery with the duty manager.

## Self-check Quiz

1. What makes a recovery step executable?
2. How do you demonstrate transfer?
3. When should vendor support step back?
4. What if `lost-jobs` occurs?
5. Who can resolve a disputed decision?

<details><summary>Answers</summary>

1. Write a step like “If batch 12 is complete, compare its row count with the receipt. Stop if the counts differ.”
2. Let the deputy diagnose and recover a new case. Record what they did and where they needed help. Have both teams review the result.
3. Step back once the receiving team has named owners, demonstrated recovery and agreed who handles future updates.
4. Expect `restore-gap`. Reproduce with the matching case before changing policy.
5. The duty manager, after reviewing the case evidence and remaining assumptions.

</details>

## Further reading

[Course evidence and scope](../../SOURCES.md#field-labs)
