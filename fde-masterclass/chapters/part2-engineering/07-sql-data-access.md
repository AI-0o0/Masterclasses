# Chapter 7: SQL and Data Access in the Field

## Title and Overview

**Why did the invoice total grow after a SQL join?**

A join puts related rows together. If an invoice has several payments, the invoice amount can appear once for every payment. Adding those repeated amounts counts the invoice more than once.

- **Try this:** Write down what one row means in each table. Add payments by invoice and currency before comparing them with the invoice.
- **What success looks like:** You can trace a total back to its rows and explain the cost of the query.

The examples use a fictional customer. Use only the synthetic course data for practice.

## Learning Objectives

After this chapter you can:

- Inspect an unfamiliar schema and verify key and amount assumptions.
- Write joins and aggregates that expose missing, split, and orphan records.
- Use a window function to select the latest event deterministically.
- Read `EXPLAIN QUERY PLAN` output and relate it to an available index.
- Apply a preflight and approval checklist before an operational query or migration.

## Concept 1: Map schema, keys, and meanings before querying

### Mental model

Ask what one row represents. A primary key identifies that row. A foreign key describes a link to another table. Two payments can point to the same invoice, so check which values repeat before you add anything. Confirm what each amount and date means with the owner.

**Diagram 7.1 — Establish what a row means before composing the join.**

```mermaid
flowchart LR
    M[Metadata] --> K[Keys and cardinality]
    S[Bounded sample] --> U[Units and time semantics]
    K --> J[Join hypothesis]
    U --> J
    J --> O[Owner confirmation]
```

#### Monday at the customer — fictional composite

The `payment_record` table has repeated `invoice_no` values. A tempting query assumes one payment per invoice and overwrites one row with another. Inspect row counts and aggregation first: the fictional fixture has split payments for `INV-1003`. The source owner confirming a payment grouping contract could refine the model.

### Tradeoffs

| Inspection method | Choose it when | Cost if wrong |
|---|---|---|
| Schema metadata | You need declared keys, types, and indexes | Metadata may omit business semantics |
| Bounded sample | You need to see actual formats and nulls | A small sample can miss rare variants |
| Aggregate profile | You need cardinality, ranges, or duplicate rates | Full scans can be expensive on production data |

### Failure walkthrough

- **What you notice:** invoice totals double after a join.
- **What to check:** row count rises and payment multiplicity is greater than one.
- **Possible cause:** one-to-many relationship was treated as one-to-one.
- **How to recover:** stop the report, aggregate payments by verified key, and reconcile counts.
- **How to prevent a repeat:** measure cardinality before join and include a control total. If payment allocation rules differ, ask the business owner before summing.

> **Common misconceptions**
>
> - A matching column name does not prove a matching key.
> - Integer amount columns still require currency and unit confirmation.
> - A sample can disprove a rule but rarely proves that all variants are absent.

**Runnable lab:** `labs/ch07-sql/` profiles the generated Ledgerly database without changing it.

<details>
<summary>Interview questions and model answers — schema inspection</summary>

1. **What do you check before joining two tables?** Key uniqueness, multiplicity, nulls, scope filters, time and unit semantics, and sample lineage.
2. **How do you investigate an undocumented amount field?** Inspect declared type and examples, compare with known records, then confirm currency and scale with the accountable owner.
3. **What does a missing foreign key prove?** Only that the constraint is not declared; it does not prove valid relationships.

</details>

### Exercise 1: Profile the join

Using a copy of the generated SQLite file, report invoice rows, payment rows, duplicate payment invoice keys, and orphan payment rows. Do not change the source fixture.

- **What a good answer contains:** counts with query evidence and a clear distinction between observed data and rule assumptions.
- **Hint:** group payments before joining them to invoices.
- **Difficulty:** Medium.
- **Model answer:** [Join profile](../../solutions/ch07/exercise-profile.md).

## Concept 2: Join, aggregate, and select time-aware records

### Mental model

**Think about this:** An invoice for 999 cents has payments of 899 and 100. A join can show the invoice twice. What happens if you add the invoice column?

Count the matching rows before adding amounts. If an invoice has several payments, add them first, then compare the total with the invoice. Keep invoices with no payments in the result using a `LEFT JOIN`. Some databases mark a deleted record as inactive instead of removing it; say how those rows are treated. If two records have the same time, define which comes first. Confirm the time zone and how corrections appear.

**Diagram 7.2 — Preserve one output row per invoice after aggregating payments.**

```mermaid
flowchart LR
    P[Payment rows] --> G[Group by invoice and currency]
    I[Active invoice rows] --> J[Left join aggregate]
    G --> J
    J --> D[Gap and orphan review]
```

#### Monday at the customer — fictional composite

The operator asks for “unpaid invoices.” A query that looks only for invoices with no payment row would miss invoices paid in parts. Instead, add settled amounts (for example, cents) by invoice and currency, compare the total with the active invoice amount, and list payments with no matching invoice separately. The finance owner must define how partial payments and credits are classified.

### Tradeoffs

| Pattern | Choose it when | Cost if wrong |
|---|---|---|
| Inner join | Only matched records are in scope and omissions are acceptable | Orphans disappear from review |
| Left join plus explicit missing state | Completeness and exceptions matter | Poor null handling can conflate “missing” with zero |
| Window `ROW_NUMBER()` | One representative/latest row is required | Without stable tie-breaking, results can vary |

### Failure walkthrough

- **What you notice:** an older status is reported as current.
- **What to check:** multiple events exist and the query selects an arbitrary row.
- **Possible cause:** grouped value chosen without order.
- **How to recover:** re-run with an explicit timestamp and stable secondary key; label ties.
- **How to prevent a repeat:** document timestamp semantics and use deterministic ordering. If source corrections can backdate events, “latest timestamp” may not equal business-current.

> **Common misconceptions**
>
> - `COALESCE(amount, 0)` can turn unknown into a false zero.
> - A row marked as deleted may still be needed for audit, but should not silently count as active.
> - Window order must be deterministic when ties are possible.

**Runnable lab:** compare split totals and identify the deliberately orphaned payment in the reference query.

<details>
<summary>Interview questions and model answers — joins and windows</summary>

1. **Why aggregate before joining?** It controls grain and prevents one-to-many relationships from duplicating parent amounts.
2. **How do you represent no payment versus zero payment?** Preserve a missing-row indicator separately from an observed amount of zero.
3. **How do you define latest?** Confirm the business timestamp and tie-breaker, then order explicitly and retain the source identifiers.

</details>

### Exercise 2: Write the reconciliation query

Return active invoices, settled payment totals, currency, and difference; keep invoices with no payments and separately report orphan payments.

- **What a good answer contains:** totals grouped by invoice and currency, a rule for rows marked deleted, and a clear difference between no payment and a zero amount.
- **Hint:** compute the payment aggregate in a CTE.
- **Difficulty:** Hard.
- **Model answer:** [Reconciliation SQL](../../solutions/ch07/exercise-reconcile.sql).

## Concept 3: Inspect plans and protect operational queries

### Mental model

**Think about this:** Would the database read every payment to find one invoice? A query plan shows how it expects to find the rows.

SQLite’s `EXPLAIN QUERY PLAN` describes how SQLite expects to find the rows. It does not prove the query will be fast on every database. Check whether it reads the whole table, uses an index or sorts many rows; then measure with an approved sample. A query that cannot change data can still be slow or reveal private information.

**Diagram 7.3 — Review intent and impact before execution.**

```mermaid
flowchart TD
    Q[Query and purpose] --> R[Read-only review]
    R --> P[Plan inspection]
    P --> S{Scope and cost acceptable?}
    S -->|Yes| A[Approved bounded run]
    S -->|No| T[Revise query or request review]
    A --> E[Capture sanitized evidence]
```

#### Monday at the customer — fictional composite

An analyst wants to run an export query against a shared database shortly before a close window. The tempting shortcut is to run it and see. Instead inspect its plan, restrict the time/key scope, use a read-only connection, and request the customer's approval for timing and volume. Evidence from a representative non-production plan and an approved window can support a controlled run.

### Tradeoffs

| Technique | Choose it when | Cost if wrong |
|---|---|---|
| Index lookup | A selective predicate matches an available index | Added index maintenance/storage if created without workload evidence |
| Full scan | Small table or broad report and approved resources | Resource contention on large/shared data |
| Snapshot/read transaction | A consistent multi-query view is needed | Long snapshots can delay cleanup or hold resources |

### Failure walkthrough

- **What you notice:** a query causes contention during a customer close.
- **What to check:** long runtime, broad scan, lock or resource alerts.
- **Possible cause:** execution scope and timing were not reviewed.
- **How to recover:** stop if safe and authorized, notify the database owner, preserve sanitized query/plan evidence, and reschedule or narrow.
- **How to prevent a repeat:** read-only access, plan review, row/time bounds, customer approval, and a stop condition. If the engine or data volume differs from the local fixture, revalidate the plan in an approved environment.

> **Common misconceptions**
>
> - A query plan from a tiny synthetic SQLite database does not predict production runtime.
> - Read-only does not mean harmless.
> - A transaction can provide consistency while also extending resource retention.

**Runnable lab:** `python labs/ch07-sql/check.py` executes read-only inspection and compares expected results.

<details>
<summary>Interview questions and model answers — plans and safe access</summary>

1. **What does an index search in a plan tell you?** The optimizer selected an indexed access path for that fixture and query; it does not prove production performance.
2. **How do you safely query a customer database?** Use approved least-privilege read access, purpose/filters, plan and timing review, an authorized window, and a stop/escalation route.
3. **Why can a long read transaction matter?** It may retain snapshots/resources and affect cleanup or concurrency depending on engine semantics.

</details>

### Exercise 3: Review the plan

Compare plans for a payment lookup by invoice with and without the indexed predicate. Explain what is observed and what cannot be inferred from this small fixture.

- **What a good answer contains:** plan evidence, no timing benchmark claim, and a decision based on query scope.
- **Hint:** use `EXPLAIN QUERY PLAN` and the documented index.
- **Difficulty:** Medium.
- **Model answer:** [Plan review](../../solutions/ch07/exercise-plan.md).

## Concept 4: Transactions, isolation, and migration awareness

### Mental model

**Think about this:** Two analysts open the same case. What should the second see if the first saves a change?

Some databases let you group several changes into a transaction: either they all save or none do. Details differ by database. Before a real change, ask who owns it, how a backup is restored, whether users will be blocked and how to undo it. The course’s SQL lab only reads data. Never copy a teaching query into production as an approved change.

**Diagram 7.4 — A migration is a controlled customer decision.**

```text
Request -> review scope/locks -> backup and rollback evidence -> approval/window
   -> apply in authorized environment -> verify -> retain evidence or rollback
```

#### Monday at the customer — fictional composite

A developer proposes adding a column to simplify a report. A direct schema edit could break a legacy consumer. First establish whether a view or query can solve the read need; if a migration is justified, test compatibility and rollback with the system owner. Evidence from dependent-consumer inventory can change the implementation choice.

### Tradeoffs

| Option | Choose it when | Cost if wrong |
|---|---|---|
| Read-only query/view | Requirement is analysis and existing schema suffices | Repeated computation can be costly or confusing |
| Additive migration | A persistent contract change is approved and needed | Consumers may still assume exact schema |
| Backfill | Existing records need a new derived value | Partial progress and restart semantics can corrupt state |

### Failure walkthrough

- **What you notice:** a migration appears successful but an older client fails.
- **What to check:** compatibility checks cover only the new code.
- **Possible cause:** downstream consumers and rollback were omitted.
- **How to recover:** invoke the approved rollback or compatibility route and notify owners.
- **How to prevent a repeat:** inventory consumers, test old/new compatibility, and define verification and stop criteria. If rollback cannot restore data exactly, require a recovery design and approval before execution.

> **Common misconceptions**
>
> - A transaction does not replace backup or recovery planning.
> - “Additive” is not automatically backward compatible.
> - SQLite behavior does not stand in for PostgreSQL behavior; validate engine-specific details.

**Checkable artifact:** the safe-query checklist and migration decision note in the reference solution.

<details>
<summary>Interview questions and model answers — transactions and migrations</summary>

1. **What must be known before a production migration?** Authority, dependencies, lock/availability impact, backup/recovery, tested rollback, verification, and communication.
2. **Does transaction rollback undo an external API call?** No; external effects require their own idempotency/compensation or reconciliation design.
3. **When is a view preferable?** When a read-oriented need can be met without changing persisted schema and its performance/ownership is acceptable.

</details>

## Mid-chapter Exercises

### Exercise 4: Complete a safe-query review

Use the checklist in `solutions/ch07/safe-query-review.md` to approve or hold a fictional extract request. **Difficulty:** Hard. **Hint:** a named reviewer is a gate, not decoration. [Model answer](../../solutions/ch07/safe-query-review.md).

## Chapter Project: Ledgerly read-only data profile

### Overview and learning goals

Build a reproducible local profile that explains split payments, an orphan payment, soft deletion, and a query plan without changing the database.

### Customer context

Ledgerly finance requests an invoice/payment discrepancy report. Only the course-generated SQLite fixture is available. No customer environment, write permission, production volume, or acceptance owner is part of this project.

### Functional requirements

1. Report schema/keys and row counts.
2. Aggregate settled minor units per invoice/currency and preserve invoices with no payment rows.
3. List orphan payment rows separately and respect `deleted_at` for the active invoice view.
4. Show one query plan and explain the scope of its evidence.
5. Include a safe-query review with purpose, scope, owner, approval gate, and stop condition.

### Non-functional requirements

Reliability: deterministic local results and no mutation. Security: use only generated fixture data and read-only mode. Performance: do not claim production throughput from the small fixture. Operability: all commands and reset path stated. Auditability: record SQL and observed output.

### Deliverables and exact file tree

```text
profile.py
queries.sql
safe-query-review.md
```

### Step-by-step guide

1. Regenerate the fixture using the documented command if necessary.
2. Open SQLite with read-only URI mode.
3. Inspect schema and key multiplicity before writing totals.
4. Aggregate by invoice and currency; list orphans and deleted rows separately.
5. Inspect a plan, record limits, and complete the safe-query review.

### Acceptance criteria

```bash
python labs/ch07-sql/check.py
python -m unittest discover -s labs/ch07-sql/tests -v
```

The check confirms fixture values, orphan detection, soft-delete exclusion, and an index reference in the plan. It cannot certify customer production safety.

### Scoring rubric

| Area | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Data grain | Duplicates totals | Some cardinality checked | Correct aggregation and exceptions | Assumptions and alternative semantics explicit |
| Query safety | Mutates or scans unbounded | Read-only without full review | Scoped, read-only, reviewed | Stop and rollback/approval limits are clear |
| Evidence | Unsupported claims | Output without caveats | Reproducible results and plan | Limits distinguish fixture from customer evidence |

### Self-review checklist

- What happens if a source row is empty, late, duplicated, or corrected?
- Can an on-call operator safely stop a long query at 3 a.m.?
- Does the access role remain read-only and can it be revoked?
- Are backup, rollback, and approval owners named before any write variant?

### Stretch goals

1. Add a window-function query for the latest payment per invoice with a stable tie-breaker.
2. Repeat plan inspection on a customer-approved representative non-production dataset and record sanitized evidence.

### Reference solution

See `labs/ch07-sql/` and `solutions/ch07/`.

## Recap

- Validate schema and grain before joining.
- Aggregate one-to-many data before combining it with parent rows.
- Preserve unknown, zero, orphan, and deleted as distinct states.
- Use explicit ordering for latest-row selection.
- Treat query plans as engine- and data-specific evidence.
- Use customer change processes for writes and migrations.

## Self-check Quiz

1. Why should payments be aggregated before joining to invoices?
2. How should a missing payment differ from a zero-valued payment?
3. What does SQLite `EXPLAIN QUERY PLAN` establish in this lab?
4. What evidence and authority should exist before a migration?
5. An inner join removes an orphan payment. What should the report do?

<details>
<summary>Show quiz answers</summary>

1. To preserve invoice grain and avoid multiplying invoice amounts by child-row count.
2. Keep a missing-row indicator distinct from an observed amount of zero.
3. The access path chosen for this SQLite fixture/query, not production runtime or another database engine's behavior.
4. Authorized owner and window, consumer/lock impact, backup and tested rollback, verification criteria, and communication plan.
5. List it separately as an exception so the unmatched source record remains visible.

</details>

## Further reading

- [SQLite generated fixture schema](../../world/README.md#frozen-world-interface-v1).
- [Course sources](../../SOURCES.md); PostgreSQL-specific behavior remains optional and requires local environment verification.
