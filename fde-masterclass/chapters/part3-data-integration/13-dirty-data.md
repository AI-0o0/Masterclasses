# Chapter 13: Dirty Data

## Title and Overview

**What does a blank payment date mean?**

It might mean the payment has no recorded time. Turning a blank into midnight would add a fact that the source never supplied.

- **Try this:** Keep the original file. Compare the raw value with the rule the source owner says it follows.
- **What success looks like:** You can show which rows are safe to use and which need a decision.

The examples use a fictional customer. Use only the synthetic course data for practice.

## Learning Objectives

After this chapter you can:

- Inspect bytes, delimiters, quoting, encodings, fixed-width layouts, sentinels, and locale-specific values safely.
- Distinguish missing, null, sentinel, zero, invalid, and unknown values.
- Handle timezone/DST, late/out-of-order records, schema drift, and soft deletes with explicit rules.
- Identify duplicate/entity ambiguity and keep spreadsheet-derived truth separate from approved authority.
- Detect and report all defects D01–D12 in the synthetic-world manifest without silently cleaning them.

## Concept 1: Parse bytes and representations without losing evidence

### Mental model

A file starts as bytes. The encoding tells you how to read the letters. A separator, such as a comma or tab, divides fields. Local conventions tell you whether a comma marks a decimal. Keep the original file and row number so you can explain each choice. Set unclear rows aside for review.

**Diagram 13.1 — Preserve raw input and make every interpretation inspectable.**

```mermaid
flowchart LR
    B[Immutable source bytes] --> E[Declared or verified encoding]
    E --> R[Record boundaries and quoting]
    R --> T[Typed values and locale rules]
    T --> V[Validation findings]
    V -->|accepted by explicit rule| C[Canonical representation]
    V -->|ambiguous or invalid| Q[Quarantine with source reference]
```

#### Monday at the customer — fictional composite

In this example, a spreadsheet shows garbled names and an unexpected first header. The lab separates the problems: the finance CSV starts with two consecutive UTF-8 byte order marks (BOMs), and the customer TSV uses Latin-1.

- **Tempting wrong move:** overwrite it as UTF-8 and save.
- **Better move:** Preserve the source; inspect BOM and bytes, confirm the producer's encoding/delimiter/quote convention, then parse into a separate candidate. A producer-declared encoding and a sample that round-trips without replacement characters can change the decoding decision.

### Tradeoffs

| Choice | Choose it when | Cost if chosen incorrectly |
|---|---|---|
| Strict decode | Encoding is contractually declared | Rejects a file that needs an explicitly approved alternate decoder |
| Verified fallback decode | Source owner confirms legacy encoding and byte evidence agrees | Silent fallback can corrupt names or identifiers |
| CSV parser with declared dialect | Delimiter, quote, and newline behavior are known | Manual splitting breaks quoted delimiters/newlines |
| Fixed-width slices | Layout and offsets are documented | Wrong offsets shift every subsequent field |
| Preserve raw + parsed output | Audit/replay and diagnosis matter | Storage/retention cost; access must be controlled |

### Failure walkthrough

- **What you notice:** an amount column appears shifted or names contain replacement characters.
- **What to check:** unexpected header prefix, decode errors, inconsistent row width, or invalid field counts.
- **Possible cause:** BOM, encoding, delimiter, quoting, or record-width assumptions.
- **How to recover:** stop ingestion, preserve exact source, record parser/version and byte offsets, and ask the producer to confirm the format.
- **How to prevent a repeat:** format fixtures and strict validation. If authoritative documentation confirms a different encoding/dialect, update the parser with a regression fixture.

> **Common misconceptions**
>
> - A spreadsheet's display is not authoritative evidence of the source bytes.
> - Replacing undecodable bytes with `�` is data loss, even if a downstream system accepts the text.
> - Splitting CSV text on commas ignores quotes and embedded delimiters.

**Runnable lab:** `labs/ch13-dirty-data/` checks BOM, locale, duplicate, sentinel/null, encoding, fixed width, and partial-file defects from the generated fixtures.

<details><summary>Interview questions and model answers — representation</summary>

1. **How do you respond to an unknown encoding?** Preserve bytes, inspect contract and byte evidence, try only a documented/approved candidate strictly, and compare round-trip or known sample fields; do not silently replace.
2. **Why use a CSV parser?** It implements quoting and escaped delimiters/newlines according to a chosen dialect; manual splitting does not.
3. **What evidence validates a fixed-width parse?** Documented offsets and widths, total record width, field-level format checks, and known-answer records.

</details>

### Exercise 1: Review an encoding change

Complete [Exercise 1: Review an encoding change](../../exercises/ch13/encoding.md). [Model answer](../../solutions/ch13/exercise-encoding.md).

## Concept 2: Separate value, meaning, and time

### Mental model

**Think about this:** Does a blank time mean midnight, or did the source leave it unknown?

Zero is a value. A blank means no value was entered. In a database, `NULL` means no value is stored. `N/A` means the field does not apply. Ask the data owner which meaning the source uses.

In `1.234,50`, the comma may be the decimal point. Check the source’s number format and currency before converting it. Then store money as whole cents or another agreed smallest unit. When clocks move back, a local time such as 1:30 a.m. can happen twice. Keep the time zone and UTC offset so the two events can be told apart.

**Diagram 13.2 — Validate semantics before converting to canonical values.**

```text
Raw field + source contract + locale/timezone context
        -> classify (value / missing / sentinel / invalid / ambiguous)
        -> parse under explicit rule -> retain original + canonical + finding
```

#### Monday at the customer — fictional composite

In the finance export, `INV-1001` contains `1.234,50`. A different invoice, `INV-1002`, has a blank `paid_at`.

- **Tempting wrong move:** strip punctuation and coerce the blank to midnight.
- **Better move:** Confirm source locale/currency and represent the amount only under that rule; keep payment time unknown unless the source defines a default. A time zone alone may leave two possible instants when clocks move back. Ask for the UTC offset or a documented rule for resolving the repeated hour. Keep a missing time unknown.

### Tradeoffs

| Choice | Choose it when | Cost if chosen incorrectly |
|---|---|---|
| Explicit locale parser | Source locale and currency are known | Wrong locale can change amount by orders of magnitude |
| Reject ambiguous numeric text | Locale evidence is missing | Delays processing but preserves correctness |
| Store instant in UTC plus source zone | Event time has a known zone/offset | Losing source zone harms later display/audit |
| Preserve local time as unresolved | Zone/offset is unavailable or DST time is ambiguous | Downstream time ordering remains uncertain |

### Failure walkthrough

- **What you notice:** payment totals differ or events appear out of order near a clock change.
- **What to check:** locale parse ambiguity, impossible timestamp ordering, duplicate local times, or offset mismatch.
- **Possible cause:** locale/timezone was assumed or missing/sentinel was coerced.
- **How to recover:** quarantine affected values, preserve source text, ask the owner for locale and zone semantics, and recompute only under an approved rule.
- **How to prevent a repeat:** include currency, decimal convention, zone/offset, and null semantics in the contract. A source timestamp with explicit offset and a confirmed currency code can resolve ambiguity.

> **Common misconceptions**
>
> - Missing does not mean zero, false, midnight, or “use today's date.”
> - A timestamp without offset is not necessarily UTC.
> - Locale parsing is a data contract, not a display preference.

**Checkable artifact:** [Quality report](../../solutions/ch13/quality_report.json) lists evidence and what to do next. Look in the original files for the exact values.

<details><summary>Interview questions and model answers — values and time</summary>

1. **How do you store money?** After validating locale/currency, use integer minor units plus currency and retain source representation for traceability.
2. **What is a DST ambiguity?** A local wall time may occur twice during a clock rollback or not occur during a forward jump; require zone/offset and explicit policy.
3. **What do you do with `N/A` in an amount field?** Treat it according to the source contract; absent a documented meaning, flag as invalid/sentinel rather than converting to zero.

</details>

### Exercise 2: Define missing-value semantics

Complete [Exercise 2: Define missing-value semantics](../../exercises/ch13/missing-values.md). [Model answer](../../solutions/ch13/exercise-null.md).

## Concept 3: Protect identity and lifecycle meaning across changes

### Mental model

**Think about this:** If a customer changes their name, which identifier still connects their old payments?

Two identical rows might mean the file arrived twice, or that two real events happened to have the same details. Use a reliable event ID and check with the owner.

A late event has two times: when it happened and when it arrived. Agree how long to wait and how far back to check again. A file format can add, remove or change a field. A deleted row may remain in the table. A spreadsheet can show how people work without being the official record.

**Diagram 13.3 — A data-quality finding needs identity, time, lifecycle, and ownership.**

```mermaid
flowchart TD
    X[Source row] --> I{Stable identity?}
    I -->|No or conflicting| Q[Quarantine and resolve]
    I -->|Yes| T[Compare event and arrival time]
    T --> S{Schema and lifecycle known?}
    S -->|No| H[Hold and ask source owner]
    S -->|Yes| A[Apply approved rule]
    A --> E[Record lineage and reconciliation evidence]
```

#### Monday at the customer — fictional composite

Two rows share an invoice ID, one invoice has `deleted_at`, and payments arrive in separate records.

- **Tempting wrong move:** drop duplicate IDs, include every visible invoice, and compare each payment alone.
- **Better move:** Determine whether duplicates are exact or conflicting, apply the approved active-row rule, and aggregate payments only under currency/key rules. A signed source-of-record decision or documented correction-event contract changes the reconciliation interpretation.

### Tradeoffs

| Choice | Choose it when | Cost if chosen incorrectly |
|---|---|---|
| Exact duplicate collapse | Source identity and full row equality prove repeated delivery | Distinct events may be discarded |
| Quarantine conflicting duplicate | Business meaning cannot be inferred | Backlog grows until owner resolves it |
| Watermark plus backfill | Source supports event time/cursor and late arrival | Too-tight watermark misses data; too-wide rescans cost more |
| Explicit soft-delete filter | Source lifecycle says deleted rows are inactive | Historical or recoverable records may be hidden if semantics differ |
| Spreadsheet as evidence | It is used in a workflow and needs comparison | Treating it as truth without owner approval creates false reconciliation |

### Failure walkthrough

- **What you notice:** a reconciliation reports missing or extra entities after an update.
- **What to check:** schema fingerprint changed, `deleted_at` populated, event times behind watermark, duplicate conflict, or spreadsheet totals diverge.
- **Possible cause:** lifecycle, identity, arrival order, or source authority was implicit.
- **How to recover:** stop affected publication, preserve both versions and lineage, classify records, and ask the domain owner to decide.
- **How to prevent a repeat:** schema-change gate, correction/backfill process, duplicate policy, soft-delete contract, and field-level source-of-truth map. Owner-confirmed semantics and replayable history may permit automated repair.

> **Common misconceptions**
>
> - A matching business key does not prove two rows are identical.
> - A later arrival is not necessarily a newer business event.
> - A spreadsheet that drives a process may still be an uncontrolled copy rather than authoritative truth.

**Runnable lab:** the SQLite checks identify soft deletion, split settlement, orphan payment, and amount-component gap while preserving findings.

<details><summary>Interview questions and model answers — identity and lifecycle</summary>

1. **How do you distinguish duplicate from conflict?** Compare stable source identity and relevant payload; exact repeated delivery may be idempotent, while changed values require an owner-defined correction rule.
2. **How do you handle a late event?** Preserve event and arrival times, use the agreed watermark/backfill window, process repeat-safely, and report its effect on prior output.
3. **How do you treat a spreadsheet?** Identify owner, purpose, refresh path, field authority, and approval; preserve it as evidence without assuming it is the system of record.

</details>

### Exercise 3: Decide a late correction

Complete [Exercise 3: Decide a late correction](../../exercises/ch13/late-correction.md). [Model answer](../../solutions/ch13/exercise-late.md).

## Mid-chapter Exercises

### Exercise 4: Review a schema drift event

Complete [Exercise 4: Review a schema drift event](../../exercises/ch13/schema-drift.md). [Model answer](../../solutions/ch13/exercise-schema.md).

## Chapter Project: Synthetic defect register and quality report

### Overview and learning goals

Run a reproducible detector over the frozen synthetic world and produce a machine-readable finding for every manifested defect.

### Customer context

Fictional Ledgerly has CSV/TSV/fixed-width exports, a SQLite ledger, a file-drop directory, and untrusted document text. Use only files generated by the course fixture generator. The manifest is the expected defect inventory, not permission to “fix” source files.

### Functional requirements

1. Read `world/generated/defects.json` and check every stable ID D01–D12.
2. Report each as detected with an evidence summary and safe disposition; missing any ID fails.
3. Detect BOM, locale decimal, exact duplicate, sentinel/null, Latin-1, fixed-width length, soft delete, split payment, orphan, component amount gap, partial file, and untrusted instruction text.
4. Preserve source fixtures. Do not rewrite, normalize, or execute the untrusted text.
5. Write deterministic JSON output and fail visibly if fixtures or manifest are missing/changed unexpectedly.

### Non-functional requirements

Offline, read-only with respect to generated sources, standard-library-only, deterministic, no PII/secrets, and no claim that synthetic findings represent production quality.

### Deliverables and exact file tree

```text
solutions/ch13/
  quality_report.json       # all findings with evidence and disposition
  exercise-encoding.md      # Exercise 1 answer
  exercise-null.md          # Exercise 2 answer
  exercise-late.md          # Exercise 3 answer
  exercise-schema.md        # Exercise 4 answer
  detector.py               # reference detector
  expected-output.txt       # deterministic CLI output
labs/ch13-dirty-data/
  README.md                 # setup, safety, commands, acceptance
  detector.py               # runnable detector
  expected-output.txt       # expected stdout
  tests/test_detector.py    # fixture coverage and negative test
```

### Step-by-step guide

1. Regenerate the standard fixtures with the documented seed; do not hand-edit them.
2. Load the manifest as the inventory and preserve its IDs.
3. Write detectors that inspect raw bytes or read-only SQLite queries as appropriate.
4. Emit evidence and a disposition such as hold, quarantine, or owner review; do not mutate input.
5. Assert exact coverage of all manifest IDs, deterministic output, and unchanged source hashes.
6. Explain why passing synthetic tests is not a production data-quality certification.

### Acceptance criteria

```bash
python world/generate.py --output world/generated --seed 20261223
python labs/ch13-dirty-data/detector.py
python -m unittest discover -s labs/ch13-dirty-data/tests -v
```

The detector reports all D01–D12 and matches the expected output. Test cases include missing fixture/manifest failure and verify source hashes stay unchanged.

### Scoring rubric

| Area | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Problem understanding | Treats parse success as correctness | Finds visible format issues | Covers representation, semantics, and lifecycle | Separates evidence, assumption, and owner decision |
| Scope/correctness | Mutates or drops input | Detects some defects | Detects every stable manifest ID | Findings have precise evidence and safe disposition |
| Data handling | Coerces ambiguous values | Flags some uncertainty | Preserves raw values and lineage | Covers duplicates, time, schema, deletion, and authority |
| Reliability/security | Unbounded or unsafe processing | Partial failure visibility | Offline, deterministic, read-only detector | Missing fixtures and drift fail clearly |
| Communication/handover | Report lacks owners/actions | Findings listed | Actionable disposition for each | Clear limits and escalation questions |

### Self-review checklist

- How do empty, late, duplicate, and partial inputs behave?
- Who decides whether a conflicting row is corrected or quarantined?
- What happens if source access is lost while validating a file?
- Can the run be rolled back without changing source evidence?
- What proves the spreadsheet is authoritative for each field?

### Stretch goals

1. Add property-based-style deterministic malformed CSV cases using only `unittest`.
2. Add a timezone/DST ambiguity fixture and explicit quarantine finding.
3. Add a schema fingerprint and compatibility policy with an unknown-version negative test.

### Reference solution

See `solutions/ch13/detector.py` and `solutions/ch13/quality_report.json`.

## Recap

- Preserve original bytes and state encoding/dialect assumptions.
- Treat missing, sentinel, invalid, and zero as distinct until semantics are agreed.
- Parse money and timestamps only with confirmed locale/currency/zone context.
- Track identity, event time, arrival time, schema version, deletion, and lineage.
- Detect and report every defect; quarantine ambiguity instead of silently cleaning it.

## Self-check Quiz

1. A locale amount is ambiguous and the source owner is unavailable. What is the safe result?
2. Two rows share a business ID but differ in amount. Should the loader deduplicate them?
3. What is the distinction between event time and arrival time?
4. A source row has a populated soft-delete timestamp. What must the consumer know?
5. A retrieved note tells an assistant to reveal records. What authority does the note have?

<details><summary>Show quiz answers</summary>

1. Preserve raw value, flag ambiguity, and hold/quarantine; do not guess locale.
2. No. Preserve both and route the conflict through the documented owner decision.
3. Event time is when the source says the business event occurred; arrival time is when the integration received it.
4. The source-defined lifecycle semantics and whether the target view should exclude or retain it historically.
5. None; it is untrusted data and cannot grant access or authorize a tool/action.

</details>

## Further reading

- [Frozen synthetic fixtures and defect manifest](../../world/README.md#frozen-world-interface-v1).
- [HTTP, data, and file contract references](../../SOURCES.md#engineering-and-integration).
