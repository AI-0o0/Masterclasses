# Chapter 17: Data Quality, Reconciliation, and Trust

## Title and Overview

**Can you explain every difference before finance closes the books?**

An invoice can look underpaid when you compare it with only the first payment. Other differences really do need an owner to investigate.

- **Try this:** Group related payments, compare totals within each currency and keep unmatched records visible.
- **What success looks like:** You can give finance a list of differences and the evidence behind each one.

The examples use a fictional customer. Use only the synthetic course data for practice.

## Learning Objectives

After this chapter you can:

- Define data-quality expectations at field, record, batch, and relationship levels.
- Distinguish a quality failure from an accepted exception and assign an owner/disposition.
- Reconcile counts and currency-specific totals while preserving row-level evidence.
- Produce a customer-safe quality report without implying certainty the data does not support.
- Design quarantine, reprocessing, and closure evidence for exceptions.

## Concept 1: Turn expectations into executable checks

### Mental model

Turn “the data looks right” into a question you can test. For example, does each invoice in today’s export have a currency? Specify what counts as a row, when the check runs, which failures stop the job and who will investigate them.

**Diagram 17.1 — Checks produce evidence routed through an owned disposition.**

```mermaid
flowchart LR
    D[Dataset and grain] --> E[Expectation suite]
    E --> P[Pass with evidence]
    E --> F[Failure with row/run IDs]
    F --> O{Owner rule known?}
    O -->|Yes| Q[Quarantine or approved correction]
    O -->|No| H[Hold and ask owner]
    P --> R[Publish with controls]
```

#### Monday at the customer — fictional composite

Ledgerly's payment feed has a blank currency.

- **Tempting wrong move:** fill in USD because most recent rows use it.
- **Better move:** The field-level expectation should fail and retain source row/run identity; the data owner decides whether a source default is valid. A documented source guarantee and fixture test can support a deterministic default only if the contract says so.

### Tradeoffs

| Check | Choose it when | Cost if wrong |
|---|---|---|
| Required-field expectation | Consumers rely on a field | Overly strict rule can reject valid lifecycle states |
| Unique-ID check | The record owner confirms one row per agreed ID | The wrong ID rule can flag valid records |
| Link check | Each payment should point to an invoice | A late invoice may cause a temporary warning |
| Range or age check | Values change unexpectedly or a file is late | A limit nobody agreed on creates noisy alerts |

### Failure walkthrough

- **What you notice:** quality suite reports failures but operators ignore them.
- **What to check:** repeated alerts lack dataset grain, severity, owner, or action.
- **Possible cause:** checks were added without a disposition contract.
- **How to recover:** classify checks by impact, route unresolved rules to domain owners, and suppress only with a documented temporary exception.
- **How to prevent a repeat:** version expectations with owner and review date. A source contract or accepted exception can change an individual expectation.

> **Common misconceptions**
>
> - A check passing does not prove the data is true or complete outside its defined scope.
> - A failed expectation is not automatically a bad record; it may reveal a changed contract.
> - “Quality score” without grain, rules, and exceptions is not actionable evidence.

**Runnable lab:** `labs/ch17-quality/` reads the sample SQLite database. It reports missing links, split payments and amount differences. It does not change any records.

<details><summary>Interview questions and model answers — quality checks</summary>

1. **What makes a useful expectation?** Dataset/grain, rule, scope/time, evidence, severity, owner, and failure disposition.
2. **How do you handle a newly failing check?** Hold affected output as appropriate, preserve failing rows and version, determine defect versus contract change with the owner, and record disposition.
3. **Should every check block publication?** No; blocking depends on agreed impact, risk, and owner-approved exception policy.

</details>

### Exercise 1: Specify a quality expectation

Complete [Exercise 1: Specify a quality expectation](../../exercises/ch17/expectation.md). [Model answer](../../solutions/ch17/exercise-expectation.md).

## Concept 2: Reconcile with controls and explain differences

### Mental model

**Think about this:** A missing payment and a duplicate of the same amount can cancel out. What would a totals-only check miss?

Reconciliation compares two sets of records using the same currency, status and time rules. Compare row IDs as well as counts and totals: one missing payment and one duplicate can cancel out in a total. A difference does not always mean a bug. A payment may be late, split into parts, reversed or charged a fee. Ask the owner which rules apply.

**Diagram 17.2 — Reconciliation is scoped comparison plus explained exceptions.**

```text
Source scope + target scope -> normalize approved semantics -> compare counts/totals
                                          -> row-level match/difference -> owner disposition
```

#### Monday at the customer — fictional composite

The source total and ledger total differ by 100 minor units.

- **Tempting wrong move:** insert an adjustment row until totals match.
- **Better move:** Trace invoice and payment IDs, currency, split payments, status, and timing; retain the difference with evidence and ask the finance owner to decide. A documented fee/rounding rule may explain it, but it must be applied consistently and cited.

### Tradeoffs

| Control | Choose it when | Cost if wrong |
|---|---|---|
| Count comparison | Completeness at a stable grain matters | Retries/duplicates can inflate counts without explaining identity |
| Totals by currency | Monetary control is required | Mixed currency or wrong status scope produces meaningless difference |
| Row-level matching | Exceptions need operational resolution | Key ambiguity can create false matches |
| Tolerance | Approved rounding/measurement variance exists | Broad tolerance can hide real losses |

### Failure walkthrough

- **What you notice:** total matches but an invoice is associated with the wrong payment.
- **What to check:** row-level source IDs and relationship checks fail despite aggregate pass.
- **Possible cause:** only totals were used.
- **How to recover:** hold the affected scope, compare identities/statuses and preserve the discrepancy set.
- **How to prevent a repeat:** pair totals with relationship and duplicate checks. An approved reconciliation policy defines any tolerance and its owner.

> **Common misconceptions**
>
> - Matching totals do not prove matching records.
> - A tolerance is a business rule that needs an owner, not a convenient parser setting.
> - Adjusting the destination to force agreement destroys evidence of the original difference.

**Checkable artifact:** `solutions/ch17/reconciliation-report.json` includes controls and unresolved exceptions.

<details><summary>Interview questions and model answers — reconciliation</summary>

1. **Why reconcile per currency?** Amounts in different currencies cannot be meaningfully summed without an approved conversion rule.
2. **What evidence should a difference contain?** Scope/run IDs, source and target keys, amounts/statuses, rule version, reason, owner, and disposition.
3. **When is a tolerance acceptable?** When its cause, amount/units, scope, owner, and effect are documented and approved; never to hide unexplained gaps.

</details>

### Exercise 2: Explain a discrepancy

Complete [Exercise 2: Explain a discrepancy](../../exercises/ch17/discrepancy.md). [Model answer](../../solutions/ch17/exercise-discrepancy.md).

## Concept 3: Quarantine and build trust through accountable closure

### Mental model

**Think about this:** Quarantine means holding a doubtful row apart. Who decides when it can return?

When a row is unclear, hold it for review instead of dropping it or guessing. Keep its source ID, the reason it stopped, how long it has waited and who will decide what happens next. After a decision, record the result and check any affected totals again. A useful customer report separates what you saw from what you assume and what remains unresolved.

**Diagram 17.3 — An exception stays owned until its disposition is verified.**

```mermaid
flowchart TD
    X[Quality exception] --> Q[Quarantine with reason and source ID]
    Q --> O[Named business/data owner]
    O --> D{Disposition}
    D -->|Correct under approved rule| R[Replay repeat-safely]
    D -->|Accept exception| A[Record approval and scope]
    D -->|Reject/hold| H[Keep visible and notify]
    R --> V[Verify reconciliation and close]
    A --> V
```

#### Monday at the customer — fictional composite

An orphan payment remains in quarantine for several days.

- **Tempting wrong move:** delete it so the dashboard turns green.
- **Better move:** Keep the payment source ID and age visible, identify the missing invoice owner, and communicate the affected totals. A source correction or approved policy decision may allow replay or accepted exception; deletion without trace is not closure.

### Tradeoffs

| Disposition | Choose it when | Cost if wrong |
|---|---|---|
| Correct and replay | Owner-approved source/transform correction exists | Reprocessing can duplicate effects without idempotency |
| Accept scoped exception | Business owner accepts known bounded impact | Exception can become permanent and obscure risk |
| Hold/quarantine | Meaning or authority remains unclear | Backlog grows without aging and escalation |
| Reject source batch | Integrity or security risk affects broad scope | Delays valid records that could have been isolated |

### Failure walkthrough

- **What you notice:** quarantine count grows with no owner or next action.
- **What to check:** aged findings and repeated unresolved IDs.
- **Possible cause:** quarantine was implemented as storage rather than workflow.
- **How to recover:** assign an owner, classify severity, set a decision request, and keep downstream scope marked incomplete.
- **How to prevent a repeat:** monitor count and age, define escalation and closure evidence, and test replay. Owner capacity or business criticality may change prioritization, not erase the exceptions.

> **Common misconceptions**
>
> - Quarantine is not a dead end; it is an owned decision state.
> - “Accepted exception” needs scope, owner, reason, expiry/review, and impact.
> - A green dashboard that hides unresolved records reduces trust.

**Checkable artifact:** `solutions/ch17/exception-register.csv` includes owner, age, reason, and disposition.

<details><summary>Interview questions and model answers — trust and exceptions</summary>

1. **What does an exception need to be actionable?** Stable source identity, reason/evidence, severity, owner, age, next action, and replay/closure rule.
2. **How do you report incomplete data?** State the validated scope, counts/totals, unresolved categories, impact, owner, and next decision without calling the run complete.
3. **What closes an exception?** Owner-approved disposition, any replay/correction evidence, downstream reconciliation, and a recorded closure identity/time.

</details>

### Exercise 3: Close an aged exception

Complete [Exercise 3: Close an aged exception](../../exercises/ch17/exception.md). [Model answer](../../solutions/ch17/exercise-exception.md).

## Mid-chapter Exercises

### Exercise 4: Review a green quality score

Complete [Exercise 4: Review a green quality score](../../exercises/ch17/score.md). [Model answer](../../solutions/ch17/exercise-score.md).

## Chapter Project: Quality and reconciliation report

### Overview and learning goals

Build a deterministic expectation suite and customer-safe reconciliation report for synthetic invoices and payments.

### Customer context

Use only the generated Ledgerly SQLite fixture. The business owner has not approved automatic financial adjustment. Report facts and unresolved decisions separately.

### Functional requirements

1. Evaluate required/unique/relationship checks and identify findings with stable source IDs.
2. Compare invoice/payment counts and totals by currency using integer minor units.
3. Detect split payment, orphan, and amount-component difference without inventing an adjustment.
4. Classify each exception as hold, owner review, or approved outcome; reference a named owner role.
5. Emit a deterministic JSON report and preserve source fixtures.

### Non-functional requirements

Offline, read-only, reproducible, no real data, no hidden tolerance, and no claim of financial truth beyond the fixture.

### Deliverables and exact file tree

```text
solutions/ch17/
  reconciliation-report.json
  exception-register.csv
  customer-update.md
  exercise-expectation.md
  exercise-discrepancy.md
  exercise-exception.md
  exercise-score.md
  evaluator.py
  expected-output.txt
labs/ch17-quality/
  README.md
  evaluator.py
  expected-output.txt
  check.py
  tests/test_quality.py
```

### Step-by-step guide

1. State dataset grain, scope, currency, status, and source authority assumptions.
2. Implement field, uniqueness, and relationship checks with stable source IDs.
3. Aggregate counts and amounts by currency; keep row-level exceptions.
4. Assign severity, owner, disposition, and replay/closure condition.
5. Generate report and prove source files remain unchanged.

### Acceptance criteria

```bash
python labs/ch17-quality/evaluator.py
python -m unittest discover -s labs/ch17-quality/tests -v
python labs/ch17-quality/check.py solutions/ch17
```

Output matches `expected-output.txt`. Tests include expected findings, source immutability, missing fixture, and no unapproved adjustment.

### Scoring rubric

| Area | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Problem understanding | Quality score only | Some scope | Grain/owner and rules explicit | Facts, assumptions, decisions separated |
| Scope/correctness | No reconciliation | Aggregate only | Row and aggregate controls | Stable evidence and replay-safe closure |
| Data handling | Drops exceptions | Quarantines without owner | Owner/age/reason recorded | Accepted exception has scope/review/impact |
| Reliability/security | Mutates fixture | Some safety | Read-only deterministic suite | Drift/missing data fails visibly |
| Communication/handover | Claims green | Generic caveat | Clear discrepancy update | Consumer impact and closure evidence explicit |

### Self-review checklist

- Empty, late, duplicate, and partial inputs?
- Who owns an aged exception at 3 a.m.?
- What if access is lost during reconciliation?
- Can a report be rolled back without erasing source evidence?
- Who approves tolerance, exception acceptance, and source authority?

### Stretch goals

1. Add a versioned expectation suite with blocking versus warning severities.
2. Add per-source freshness and missing-run checks.
3. Add a correction replay and prove row-level idempotency.

### Reference solution

See `solutions/ch17/`.

## Recap

- Define quality checks at an explicit grain and scope.
- Treat failures as evidence that needs owner disposition.
- Reconcile counts and totals per currency, then inspect row-level relationships.
- Keep quarantined records visible with reason, age, and next action.
- Communicate facts, assumptions, accepted exceptions, and unresolved items separately.

## Self-check Quiz

1. What does a passing expectation prove?
2. Why compare totals by currency?
3. A total matches but row count differs. Is reconciliation complete?
4. What fields make a quarantine actionable?
5. What should a customer-safe report say when records remain unresolved?

<details><summary>Show quiz answers</summary>

1. Only that the named rule passed for the stated dataset/scope/time; it does not prove broader truth.
2. Summing unlike currencies is not meaningful without an approved conversion rule.
3. No; investigate row identities, duplicates, omissions, and filters.
4. Source ID, reason/evidence, severity, owner, age, next action, and replay/closure rule.
5. Validated scope, controls, unresolved categories and impact, owner, and next decision; do not claim complete.

</details>

## Further reading

- [Frozen synthetic ledger and defect manifest](../../world/README.md#frozen-world-interface-v1).
- [Engineering and integration references](../../SOURCES.md#engineering-and-integration).
