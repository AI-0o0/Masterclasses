# Chapter 15: Pipelines and Orchestration

## Title and Overview

**How can a data job restart without losing work?**

A pipeline is a series of steps that move and check data. A checkpoint records how far the job has safely finished. Marking progress too early can skip a payment after a crash.

- **Try this:** Follow a payment through a failed run, a repeat run and a late delivery.
- **What success looks like:** You can explain which records are complete and how to catch a job that never started.

The examples use a fictional customer. Use only the synthetic course data for practice.

## Learning Objectives

After this chapter you can:

- Design an incremental pipeline with a source cursor/watermark and repeat-safe destination writes.
- Explain late-arriving data, backfills, checkpoint advancement, and replay boundaries.
- Separate task success from end-to-end freshness and completeness.
- Define alerts for failed runs, stale data, and missing expected runs.
- Compare orchestration responsibilities without assuming a named product is required.

## Concept 1: Incremental state, watermarks, and idempotency

### Mental model

An incremental job reads rows added or changed since its last successful run. A *cursor* tells it where to continue, often using a number supplied by the source. A *watermark* marks how far the job has checked. The plan may include an extra time window to catch late arrivals.

Save progress only after the output is safe. Make sure a restart can read the same row again without applying it twice.

**Diagram 15.1 — Advance progress only after the slice is durably validated.**

```mermaid
flowchart LR
    C[Read cursor or window] --> S[Stage bounded slice]
    S --> V[Validate counts and rules]
    V --> W[Repeat-safe write]
    W --> P[Verify destination]
    P -->|pass| K[Commit checkpoint]
    P -->|fail| H[Hold and alert]
    H --> S
```

#### Monday at the customer — fictional composite

Ledgerly receives an event today with a business timestamp from yesterday.

- **Tempting wrong move:** ignore it because the “latest processed date” has advanced.
- **Better move:** Preserve event and arrival times, apply the documented lateness/backfill policy, and use an idempotency key so a rerun cannot double count. A source cursor with replay guarantees may support a different checkpoint strategy than timestamp polling.

### Tradeoffs

| Strategy | Choose it when | Cost if wrong |
|---|---|---|
| Monotonic source cursor | Source guarantees stable ordering/cursor progression | Cursor reset or gaps can omit changes |
| Timestamp watermark with overlap | Source lacks a cursor but supports reliable update timestamps | Too-small overlap misses late events; too-large overlap costs work |
| Full snapshot | Dataset is small or source lacks reliable incrementals | Cost grows and deletes/consistency need explicit treatment |
| Idempotent upsert/dedupe | Replays and retries are possible | Incorrect key can collapse distinct events or retain duplicates |

### Failure walkthrough

- **What you notice:** repeated run increments totals twice.
- **What to check:** same source IDs appear with duplicate destination effects.
- **Possible cause:** checkpoint advanced before durable write or destination lacked idempotency.
- **How to recover:** stop publishing, reconcile source IDs against destination, restore a known checkpoint, and replay only after dedupe behavior is verified.
- **How to prevent a repeat:** transactionally couple state and output where possible; otherwise persist a run ledger and make writes repeat-safe. A source-provided immutable change ID can improve key choice.

> **Common misconceptions**
>
> - A watermark is a business/data contract, not just a maximum timestamp.
> - Advancing a checkpoint means downstream state is durably correct only if commit ordering proves it.
> - “Incremental” does not eliminate the need for backfill and delete handling.

**Runnable lab:** `labs/ch15-pipelines/` demonstrates repeat-safe event processing and checkpoint advancement. A repeated event ID at a later offset is not applied twice. If the same ID arrives with a different amount, the lab holds the event and leaves the checkpoint unchanged. Because its state is in memory, it cannot prove that output and checkpoint survive a process crash as one safe operation.

<details><summary>Interview questions and model answers — incremental processing</summary>

1. **When should a checkpoint move?** After the bounded slice is durably processed and output validation passes, under an explicit commit/recovery design.
2. **How do you process late events?** Use source/arrival time, a documented lateness or replay window, and repeat-safe application with visible backfill evidence.
3. **What makes an upsert idempotent?** Reapplying the same source identity/version produces the same destination state without duplicate side effects.

</details>

### Exercise 1: Set a checkpoint rule

Complete [Exercise 1: Set a checkpoint rule](../../exercises/ch15/checkpoint.md). [Model answer](../../solutions/ch15/exercise-checkpoint.md).

## Concept 2: Orchestrate dependencies, retries, and backfills

### Mental model

**Think about this:** A backfill reruns an earlier period. How will you keep it from overwriting newer results?

An orchestrator is a program that schedules and tracks other jobs. It needs to show what each job read and produced. Limit retries and simultaneous work. Write down how to rerun an earlier period. Tools use different names for their parts; check current instructions before choosing one. The same safety questions apply to a small script or a larger service.

**Diagram 15.2 — Orchestration coordinates work while pipeline contracts own data correctness.**

```mermaid
flowchart TD
    T[Schedule or approved backfill] --> I[Validate input window]
    I --> A[Extract and stage]
    A --> B[Transform and test]
    B --> C[Publish and verify]
    C -->|pass| F[Freshness/completion signal]
    C -->|fail| R[Bounded retry or stop]
    R --> E[Owner alert and retained run state]
```

#### Monday at the customer — fictional composite

A backfill is launched during a normal scheduled run.

- **Tempting wrong move:** run both without coordination.
- **Better move:** Identify overlap, destination-write semantics, resource limits, and checkpoint ownership; serialize or partition work under an approved plan. A destination that supports atomic partition replacement and an owner-approved window may permit safe concurrency.

### Tradeoffs

| Choice | Choose it when | Cost if wrong |
|---|---|---|
| Single scheduled job | Workflow is short and dependencies are simple | Hidden internal steps make partial recovery difficult |
| Explicit task graph | Dependencies, retries, and ownership need visibility | More configuration and operational surface |
| Full historical backfill | Corrections or missing history require it | Resource load and duplicate effects without isolation |
| Partitioned backfill | Data can be safely split by stable key/time | Boundary errors or concurrent writes can create gaps |

### Failure walkthrough

- **What you notice:** a retry reruns an expensive completed upstream task or overlaps a backfill.
- **What to check:** run IDs/windows overlap; state does not show which outputs committed.
- **Possible cause:** orchestration state and data checkpoint were conflated.
- **How to recover:** stop new work, inventory completed partitions and run outputs, and resume only from validated checkpoints.
- **How to prevent a repeat:** explicit run parameters, partition ownership, dependency state, and concurrency policy. Evidence of atomic partition writes or source snapshot isolation can support a different schedule.

> **Common misconceptions**
>
> - A green DAG is not proof that the data is fresh or correct.
> - Orchestration retries do not make a non-idempotent task safe.
> - A backfill is a controlled data change with resource and customer impact.

**Checkable artifact:** `solutions/ch15/backfill-plan.md` records range, owner, write strategy, checks, and rollback.

<details><summary>Interview questions and model answers — orchestration</summary>

1. **What should a run record include?** Run identity, code/mapping version, input range/cursor, task states, counts, checkpoint, errors, and output verification.
2. **How do you make backfills safer?** Name the range, isolate or partition writes, prevent overlap, validate counts/totals, and agree rollback and owner.
3. **What does an orchestrator not guarantee?** Correct business semantics, source completeness, idempotency, or customer approval unless the pipeline explicitly provides them.

</details>

### Exercise 2: Plan a backfill

Complete [Exercise 2: Plan a backfill](../../exercises/ch15/backfill.md). [Model answer](../../solutions/ch15/exercise-backfill.md).

## Concept 3: Alert on failure, staleness, and silence

### Mental model

**Think about this:** If the job never starts, it cannot send a failure message. What else can check the age of the last delivery?

The operator needs to know whether a job failed, finished with bad data or never started. Agree how old the last successful delivery can be. Send an alert when that limit is passed, an expected job is missing or totals do not match. Each alert needs an owner and a safe first check. Do not invent the customer’s acceptable delay; ask them.

**Diagram 15.3 — Monitor run status and expected activity, not only process health.**

```text
Expected schedule -> run received? -> task outcome -> data controls -> checkpoint age
         no run -> silence alert       bad controls -> hold + data-owner alert
```

#### Monday at the customer — fictional composite

The dashboard shows no red task, but no file arrived overnight.

- **Tempting wrong move:** call the pipeline healthy because nothing failed.
- **Better move:** Compare expected arrival/run cadence with observed source markers; raise a silence/staleness alert to the source owner and keep prior data visibly stale. A revised source schedule approved by the owner changes the expected-arrival rule.

### Tradeoffs

| Signal | Choose it when | Cost if wrong |
|---|---|---|
| Task failure alert | Work ran and a step failed | No alert for work that never started |
| Freshness/checkpoint alert | Consumer needs recent data | Unapproved threshold creates noise or false assurance |
| Missing-run/silence alert | Source delivery or schedule is expected | Calendar exceptions may page unnecessarily |
| Control-total alert | Completeness/financial integrity matters | Legitimate adjustments need owner-visible explanation |

### Failure walkthrough

- **What you notice:** users rely on stale data while orchestration reports success.
- **What to check:** checkpoint age or expected source marker is missing.
- **Possible cause:** monitoring watched task status only.
- **How to recover:** mark output stale, notify consumer and source owner, and hold claims of completeness.
- **How to prevent a repeat:** track expected-run calendar, source arrival, checkpoint age, and business controls with owned thresholds. A customer-approved schedule exception or service window can suppress a specific silence alert.

> **Common misconceptions**
>
> - Absence of a failure is not evidence that expected data arrived.
> - An alert without an owner/action is noise.
> - Freshness and correctness are separate dimensions.

**Checkable artifact:** `solutions/ch15/alert-matrix.md` maps conditions to owners and actions.

<details><summary>Interview questions and model answers — pipeline operations</summary>

1. **What is a silence alert?** An alert that expected work or source activity did not occur within an owner-approved window.
2. **What should a stale-data alert say?** Last validated checkpoint, expected freshness basis, impact, owner, and safe next action.
3. **Why pair task state with data checks?** A task can succeed while output is incomplete, stale, or semantically invalid.

</details>

### Exercise 3: Write an actionable alert

Complete [Exercise 3: Write actionable alerts](../../exercises/ch15/alerts.md). [Model answer](../../solutions/ch15/exercise-alerts.md).

## Mid-chapter Exercises

### Exercise 4: Review a retry policy

Complete [Exercise 4: Review an unsafe retry policy](../../exercises/ch15/retry.md). [Model answer](../../solutions/ch15/exercise-retry.md).

## Chapter Project: Incremental pipeline run ledger

### Overview and learning goals

Implement a deterministic event pipeline that deduplicates source IDs, handles a late event by explicit backfill, advances checkpoints only after validation, and exposes failure/silence state.

### Customer context

Fictional Ledgerly has synthetic payment events with event and arrival times. No external scheduler, database, or service is required. The lab uses a disposable local SQLite database or in-memory model.

### Functional requirements

1. Track run ID, input range, source IDs, destination effects, checkpoint, and status.
2. Reprocessing an event does not duplicate its destination effect.
3. A late event is held or backfilled according to explicit policy and records both timestamps.
4. A failed validation does not advance the checkpoint.
5. Report failed run, stale checkpoint, and missing expected run as separate conditions.

### Non-functional requirements

Offline, deterministic, bounded, repeat-safe, synthetic-only, and clear ownership for recovery. Demo thresholds are teaching inputs, not production service levels.

### Deliverables and exact file tree

```text
solutions/ch15/
  backfill-plan.md
  alert-matrix.md
  exercise-checkpoint.md
  exercise-backfill.md
  exercise-alerts.md
  exercise-retry.md
  pipeline.py
  expected-output.txt
labs/ch15-pipelines/
  README.md
  pipeline.py
  expected-output.txt
  tests/test_pipeline.py
  check.py
```

### Step-by-step guide

1. Define source identity, event time, arrival time, cursor, and destination key.
2. Implement repeat-safe apply and a run ledger.
3. Validate staged output before checkpoint commit.
4. Add bounded backfill behavior and overlap protection.
5. Emit distinct failed, stale, and silent states; map each to an owner/action.
6. Run the tests twice and show deterministic results.

### Acceptance criteria

```bash
python labs/ch15-pipelines/pipeline.py
python -m unittest discover -s labs/ch15-pipelines/tests -v
python labs/ch15-pipelines/check.py solutions/ch15
```

Expected output must match the checked-in file. Tests include repeated event, late event, failed validation, checkpoint behavior, and silence detection.

### Scoring rubric

| Area | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Problem understanding | Treats schedule as correctness | Some state named | Cursor, lateness, and owner clear | Evidence changes recommendation explicitly |
| Scope/correctness | Duplicate effects | Partial dedupe | Idempotent apply and guarded checkpoint | Backfill overlap and rollback tested |
| Data handling | Drops late records | Logs late values | Explicit hold/backfill lineage | Reconciliation evidence closes run |
| Reliability/security | Infinite retry | Some limits | Bounded failure and alert paths | Silence, freshness, and failure separated |
| Communication/handover | No operator action | Generic escalation | Owner, evidence, first action | Customer-ready run and rollback notes |

### Self-review checklist

- Empty, late, duplicate, or partial input?
- Who owns a stale or silent pipeline at 3 a.m.?
- What if access is lost during a backfill?
- How do you stop/rollback a partial destination write?
- Who approves freshness targets and source-of-truth rules?

### Stretch goals

1. Add a deterministic partitioned backfill with overlap rejection.
2. Add a source tombstone/delete event and current/history projections.
3. Add a task dependency graph and prove retries do not rerun committed partitions.

### Reference solution

See `solutions/ch15/`.

## Recap

- Make cursors, watermarks, and replay windows explicit.
- Commit progress only after durable writes and output validation.
- Design idempotency around stable source identity and version.
- Treat backfills as owned, bounded data changes.
- Alert on task failure, stale data, and missing expected activity separately.

## Self-check Quiz

1. When can a pipeline advance its checkpoint?
2. Why can a successful task still leave stale data?
3. How should a repeated source event affect the destination?
4. What makes a backfill operationally distinct from a normal scheduled run?
5. A scheduled source file is missing and no task failed. Which condition is this?

<details><summary>Show quiz answers</summary>

1. After the input slice has been durably processed and output validation passes under the commit design.
2. The task may have processed an old input, skipped expected work, or failed to validate freshness/completeness.
3. It should be repeat-safe and not create a second business effect.
4. It reprocesses a named range and needs explicit isolation, overlap, resource, reconciliation, and rollback ownership.
5. A missing-run/silence condition, distinct from task failure.

</details>

## Further reading

- [Synthetic SQLite and fixture contract](../../world/README.md#frozen-world-interface-v1).
- [Engineering and integration references](../../SOURCES.md#engineering-and-integration).
