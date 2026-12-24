# Chapter 14: Mapping, Modeling, and Entity Resolution

## Title and Overview

**Do these two records describe the same customer?**

A similar name is a clue. A shared account number may be stronger evidence. Entity resolution is the work of deciding when records refer to the same person or business.

- **Try this:** Choose examples where the right answer is known. Count incorrect matches and missed matches separately.
- **What success looks like:** You can explain when to link records and when to ask a reviewer.

The examples use a fictional customer. Use only the synthetic course data for practice.

## Learning Objectives

After this chapter you can:

- Design a small canonical model with explicit types, units, keys, and lifecycle meaning.
- Create field mappings with source, transformation, owner, and validation evidence.
- Reconcile control totals and preserve row-level lineage through transformations.
- Calculate precision and recall for labeled entity-match candidates.
- Choose auto-match, review, or reject thresholds from error costs and human capacity.
- Decide when old versions of a customer or invoice record must be kept.

## Concept 1: Build a canonical model and mapping contract

### Mental model

A canonical model is a common way to describe the same thing across systems. For each field, write down its source, meaning, units and conversion rule. Keep the original identifier and value so a reviewer can trace a disagreement back to the source.

**Diagram 14.1 — Mapping makes transformations explicit and reversible to evidence.**

```mermaid
flowchart LR
    A[Source A fields] --> M[Versioned mapping rules]
    B[Source B fields] --> M
    M --> C[Canonical record]
    M --> L[Lineage: source IDs and rule version]
    C --> V[Validation and totals]
    V --> O[Approved output or exception]
```

#### Monday at the customer — fictional composite

Ledgerly exports `gross_minor` while a partner sends `amount` as locale text.

- **Tempting wrong move:** map both to `amount` and assume equal units.
- **Better move:** Record currency, unit, locale parsing, source authority, and null behavior in a versioned map; preserve raw values and source IDs. A producer-approved contract that confirms both fields use minor units and identical gross/net semantics can simplify the transformation.

### Tradeoffs

| Design | Choose it when | Cost if wrong |
|---|---|---|
| Canonical internal model | Several sources need consistent downstream rules | Model may hide source-specific statuses or force lossy coercion |
| Source-specific model | Only one source is consumed or semantics diverge | Every consumer may duplicate mapping logic |
| Strict field mapping | Financial or identity fields require traceable conversion | New source versions need an explicit mapping update |
| Flexible extra attributes | Unknown noncritical metadata must be retained | Unbounded fields weaken validation and downstream contracts |

### Failure walkthrough

- **What you notice:** reports disagree although field names match.
- **What to check:** currency/unit mismatch, null coercion, or transformation version differs.
- **Possible cause:** mapping captured names without meaning and lineage.
- **How to recover:** hold the affected output, compare raw source values, mapping version, and owner-approved semantics, then rerun with an audited rule.
- **How to prevent a repeat:** mapping review includes type, unit, lifecycle, null, and sample evidence. A signed source definition can change a disputed semantic.

> **Common misconceptions**
>
> - A canonical model is not automatically the business source of truth.
> - Equal field names do not imply equal units, currency, grain, or lifecycle.
> - A transformation without versioned lineage is hard to explain or replay.

**Checkable artifact:** `solutions/ch14/mapping.csv` records source/target, transform, owner, and validation.

<details><summary>Interview questions and model answers — mapping</summary>

1. **What belongs in a mapping specification?** Source path, target path/type/unit, transform, null/invalid rules, owner, version, and validation evidence.
2. **Why preserve source identifiers?** They support audit, exception resolution, replay, and explanation of a canonical value.
3. **When might you avoid a canonical field?** When sources use materially different semantics that cannot be safely represented by one value without losing meaning.

</details>

### Exercise 1: Review a field mapping

Review a mapping from `amount` to `amount_minor`. Identify missing semantics and required approval evidence. A good answer asks about currency, locale, scale, gross/net, invalid values, owner, and test examples. **Medium.** Hint: do not infer units from a field name. [Model answer](../../solutions/ch14/exercise-mapping.md).

## Concept 2: Preserve lineage, totals, and history

### Mental model

**Think about this:** Can a reviewer follow a converted amount back to the exact source row and rule used that day?

Keep a link from each result to its original row, file, conversion rule and review decision. Compare the number and total of records before and after a change. A matching total does not explain which rows changed. Sometimes you need only today’s value; sometimes you must keep earlier values too. Ask the record owner which is needed before replacing history.

**Diagram 14.2 — Row and aggregate evidence travel with each transformation run.**

```text
Source IDs + source version -> mapping version -> canonical row -> destination ID
           counts/totals/currency by run -> reconciliation outcome -> exceptions
```

#### Monday at the customer — fictional composite

A customer address changed between two monthly exports.

- **Tempting wrong move:** overwrite the prior address and make the latest report look clean.
- **Better move:** Ask whether the target needs current profile only or effective-dated history; retain both versions if decisions depend on the address at transaction time. A documented retention policy and approved current-only use case could justify a simpler overwrite in a non-audit profile table.

### Tradeoffs

| Strategy | Choose it when | Cost if wrong |
|---|---|---|
| Current-state overwrite | History is explicitly unnecessary and source is authoritative | Historical analysis becomes impossible |
| Effective-dated history | Past state affects audit or business interpretation | More storage and temporal query complexity |
| Aggregate control totals | Batch completeness and arithmetic drift must be checked | Matching totals can hide offsetting row errors |
| Row-level lineage | Exceptions need explainable source-to-output tracing | Additional metadata and retention/access controls |

### Failure walkthrough

- **What you notice:** aggregate total matches but individual records are wrong.
- **What to check:** row-level source IDs reveal offsetting errors.
- **Possible cause:** only aggregate controls were retained.
- **How to recover:** hold the run, compare per-currency totals and row lineage, and reconcile exceptions with the owner.
- **How to prevent a repeat:** pair count/amount controls with record-level reason codes and transformation version. A source-provided signed control report can supplement, not replace, row-level diagnosis.

> **Common misconceptions**
>
> - A matching total does not prove correct entity assignment.
> - “Latest” is not a temporal model.
> - Lineage is operational evidence, not just metadata for a catalog.

**Checkable artifact:** `solutions/ch14/lineage-example.json` links synthetic source IDs, rule version, and output.

<details><summary>Interview questions and model answers — lineage and history</summary>

1. **What minimum lineage is useful for an integration run?** Source/run identity, source record key, mapping version, destination key, timestamp, and disposition/reason.
2. **Why reconcile totals by currency?** Aggregating unlike currencies creates meaningless controls and can conceal conversion errors.
3. **When do you need SCD-style history?** When past attribute values affect audit, reporting, or decisions; retain effective times and change evidence under the approved policy.

</details>

### Exercise 2: Choose a history strategy

A finance report must explain why an invoice was categorized differently last month. Recommend current-state or effective-dated history, list fields to retain, and define access/retention ownership. **Medium.** Hint: ask whether old state is needed to reproduce a past decision. [Model answer](../../solutions/ch14/exercise-history.md).

## Concept 3: Evaluate entity resolution with labeled evidence

### Mental model

**Think about this:** Two different people share a name. What is the cost of linking their records by mistake?

Entity resolution means deciding whether two records describe the same person or business. First choose pairs worth comparing. These are *candidate pairs*. Then compare details such as names, account numbers and addresses. Ask a person to label a sample of pairs so you can check the results.

*Precision* asks: “Of the pairs the program linked, how many were correct?” *Recall* asks: “Of the pairs that truly matched, how many did it find?” A higher score requirement can prevent mistaken links, but it can also miss real matches. Send uncertain cases to a person.

**Diagram 14.3 — Match scores become decisions through labeled error costs and review capacity.**

```mermaid
flowchart LR
    R[Candidate record pair] --> F[Features and evidence]
    F --> S[Score]
    S -->|high and validated| M[Proposed match]
    S -->|uncertain| H[Human review]
    S -->|low| N[No match]
    M --> E[Measure precision/recall on labeled set]
    H --> E
    N --> E
```

#### Monday at the customer — fictional composite

Two vendors share a similar name and postal region.

- **Tempting wrong move:** merge above a convenient score threshold.
- **Better move:** Compare false-merge and missed-match costs, inspect labeled examples, and route borderline pairs to the named data steward. Evidence from a larger representative labeled sample or an authoritative shared identifier can support a revised threshold.

### Tradeoffs

| Decision | Choose it when | Cost if wrong |
|---|---|---|
| Automatic match | Evidence is strong, error cost is acceptable, and evaluation supports it | False merge can contaminate many downstream records |
| Human review band | Ambiguity or false-merge cost is material | Review queues add latency and staffing demand |
| No-match/keep separate | Evidence is weak or identity cannot be established | Real links remain unresolved and may duplicate reporting |
| Wider candidate generation | Recall is too low and computation/review can handle candidates | More false candidates and reviewer burden |

### Failure walkthrough

- **What you notice:** a precision score looks high while customers report incorrect merges.
- **What to check:** evaluation labels are unrepresentative or only easy cases were labeled.
- **Possible cause:** threshold was optimized on biased examples or aggregate metrics hid subgroup errors.
- **How to recover:** suspend automatic merges, sample errors by source/region, obtain expert labels, and route uncertainty to review.
- **How to prevent a repeat:** maintain a versioned labeled set and track confusion counts by relevant slices. New labels and cost-owner decisions can alter thresholds.

> **Common misconceptions**
>
> - A similarity score is not a probability unless calibrated and validated as such.
> - Higher recall can reduce precision; neither metric alone defines acceptable harm.
> - A labeled test set can still be biased, stale, or too small to support a production claim.

**Runnable lab:** `labs/ch14-entity-resolution/` computes confusion counts, precision, and recall for a fixed labeled candidate set at explicit thresholds.

<details><summary>Interview questions and model answers — entity resolution</summary>

1. **What does precision measure?** Among predicted matches, the share that are labeled true matches.
2. **What does recall measure?** Among labeled true matches, the share that the method found.
3. **How do you select a threshold?** Use representative labels, measure errors and subgroup effects, weigh false-merge/missed-link costs with the business owner, and include review for uncertainty.

</details>

### Exercise 3: Set a review band

Design match/review/no-match bands for vendor records where false merges are costly. State evidence needed before automatic linking and how to measure review outcomes. **Hard.** Hint: threshold choice depends on error costs and labels. [Model answer](../../solutions/ch14/exercise-resolution.md).

## Mid-chapter Exercises

### Exercise 4: Reconcile an apparently matching total

Two source systems produce the same total but different row counts. List checks and an escalation note before publishing. A good answer uses currency-grouped totals and row lineage and does not claim reconciliation solely from total equality. **Medium.** [Model answer](../../solutions/ch14/exercise-totals.md).

## Chapter Project: Mapping and entity-resolution evaluation packet

### Overview and learning goals

Create an auditable mapping for fictional vendor/invoice records and evaluate a small labeled entity-match set.

### Customer context

Fictional Ledgerly has source IDs and inconsistent vendor names. The business owner has not approved automatic merges. Use only synthetic labeled candidates and state that the sample is not production evidence.

### Functional requirements

1. Define canonical fields, types/units, source paths, transforms, null rules, and owners.
2. Preserve source IDs, mapping version, run identity, and output disposition in lineage.
3. Reconcile counts and integer-minor-unit totals by currency and report row-level exceptions.
4. Compute TP/FP/FN/TN, precision, and recall from labeled candidate pairs at at least two thresholds.
5. Recommend match/review/no-match behavior and identify who accepts false-merge versus missed-link costs.

### Non-functional requirements

Offline, deterministic, no external libraries, no real identities, explicit sample limits, and no unsupported production accuracy claim.

### Deliverables and exact file tree

```text
solutions/ch14/
  mapping.csv
  lineage-example.json
  resolution-policy.md
  metrics.json
  exercise-mapping.md
  exercise-history.md
  exercise-resolution.md
  exercise-totals.md
  evaluator.py
  expected-output.txt
labs/ch14-entity-resolution/
  README.md
  evaluator.py
  expected-output.txt
  tests/test_evaluator.py
```

### Step-by-step guide

1. Define canonical grain and required source identity fields.
2. Record field-level mappings and owner-approved semantic assumptions.
3. Add source/destination totals and row-level lineage requirements.
4. Evaluate labels at two stated thresholds and inspect false merges and misses.
5. Propose a review band and acceptance owner; state sample limitations.

### Acceptance criteria

```bash
python labs/ch14-entity-resolution/evaluator.py
python -m unittest discover -s labs/ch14-entity-resolution/tests -v
python labs/ch14-entity-resolution/check.py solutions/ch14
```

Expected output must match the checked-in file. Tests cover confusion counts, precision/recall, threshold behavior, and empty-denominator handling.

### Scoring rubric

| Area | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Problem understanding | Treats names as keys | Some semantics named | Grain and source meaning explicit | Owner decisions and reversal evidence clear |
| Scope/correctness | No validation | Mapping partly typed | Mapping and metrics checked | Versioned rule and representative review plan |
| Data handling | Loses source IDs | Some lineage | Row lineage and currency controls | History/temporal semantics explicit |
| Reliability/security | No exception path | Manual fallback vague | Deterministic review band | Safe rollback and replay ownership |
| Communication/handover | Claims accuracy | Caveat only | Error costs and owner stated | Review evidence and change gate documented |

### Self-review checklist

- Empty, late, duplicate, and conflicting entity candidates?
- Who handles a high-cost false merge at 3 a.m.?
- What if mapping version changes mid-run or source access is lost?
- Can the output be rolled back and replayed with the same rule version?
- What proves field authority and accepts match error costs?

### Stretch goals

1. Report precision/recall by source-pair slice with adequate labels.
2. Add a deterministic blocking strategy and measure candidates omitted by blocking.
3. Add effective-dated mapping history with a point-in-time lookup test.

### Reference solution

See `solutions/ch14/`.

## Recap

- Model meaning and lineage, not just columns.
- Keep source IDs, mapping version, units, currency, and null rules explicit.
- Pair aggregate controls with record-level exception evidence.
- Preserve temporal history when past values explain past decisions.
- Select entity-match policy from representative labels and business error costs.

## Self-check Quiz

1. Two fields are both called `amount`. What must be confirmed before mapping?
2. What can a matching aggregate total fail to reveal?
3. When is effective-dated history useful?
4. A candidate set has 8 true matches, 6 predicted matches, and 4 true positives. What are precision and recall?
5. What should happen to an uncertain high-cost entity pair?

<details><summary>Show quiz answers</summary>

1. Currency, units/scale, gross/net meaning, null rules, grain, and source authority.
2. Offset errors or wrong record assignments that cancel in aggregate.
3. When historical attributes affect audit, reporting, or reproducing prior decisions.
4. Precision = 4/6; recall = 4/8.
5. Route to an owned review path or keep separate until evidence supports a match.

</details>

## Further reading

- [Synthetic ledger and integer-minor-unit contract](../../world/README.md#frozen-world-interface-v1).
- [Engineering and integration references](../../SOURCES.md#engineering-and-integration).
