# Chapter 16: Legacy and Enterprise Systems

## Title and Overview

**Why does one missing character matter in a ledger file?**

In a fixed-width file, a field starts at a specific position. A missing character can shift the amount, date and status into the wrong places.

- **Try this:** Read the layout with the person who produces the file. Try a short record before accepting the whole batch.
- **What success looks like:** You know when to stop an import and which supported interface to use instead.

The examples use a fictional customer. Use only the synthetic course data for practice.

## Learning Objectives

After this chapter you can:

- Inspect a fixed-width record against a documented layout and report width/field errors.
- Explain the purpose of EDI transaction sets, envelopes, acknowledgments, and partner maps at an awareness level.
- Discover enterprise-suite limits, custom fields, sandbox differences, and supported integration surfaces.
- Prefer approved APIs/exports over direct database access when ownership and lifecycle require it.
- Write an interface discovery packet with owners, evidence, and a safe validation plan.

## Concept 1: Read legacy formats as versioned contracts

### Mental model

Ask which version of the file layout its sender used. Check where each field starts and ends, and what each code means. Some layouts count bytes; others count characters. Electronic data interchange (EDI) is a way companies exchange agreed business messages. Check the message rules with the partner and learn what their receipt message confirms.

**Diagram 16.1 — Format bytes are interpreted only under an owned layout and version.**

```mermaid
flowchart LR
    F[Source file/message] --> V[Identify format version]
    V --> L[Apply approved layout or partner map]
    L --> C[Validate widths, codes, controls]
    C -->|pass| R[Parsed candidate with lineage]
    C -->|fail| Q[Quarantine and owner review]
    R --> A[Business acknowledgement/reconciliation]
```

#### Monday at the customer — fictional composite

Ledgerly receives a fixed-width ledger feed with one short line.

- **Tempting wrong move:** pad it until the parser succeeds.
- **Better move:** Compare the raw record length and offsets with the owner-approved layout, preserve the original bytes, and quarantine the malformed row. A versioned layout or producer correction can change the parse rule, but it must be recorded and tested.

### Tradeoffs

| Choice | Choose it when | Cost if wrong |
|---|---|---|
| Fixed-width layout | Source contract defines exact offsets/widths | Wrong version shifts fields and corrupts interpretation |
| Delimited export | Escaping/dialect and schema are documented | Naive splitting breaks quoted values |
| EDI partner map | Partner agreement defines transaction and codes | Guessing a segment/qualifier creates business misrouting |
| Hold a malformed record for review | You cannot safely tell what the row means | The waiting list can grow without an owner |

### Failure walkthrough

- **What you notice:** values appear in the wrong fields after a partner change.
- **What to check:** width, code, control-count, or acknowledgment mismatches.
- **Possible cause:** layout/map version changed or a malformed record was silently repaired.
- **How to recover:** stop the affected batch, retain raw source and envelope/control IDs, compare with the partner owner, and replay only after the map is approved.
- **How to prevent a repeat:** versioned contract fixtures and known-answer tests. A formal partner map and control acknowledgment can resolve the version.

> **Common misconceptions**
>
> - “Legacy” does not mean undocumented or inherently unreliable; it means the contract and owner need discovery.
> - A valid record width does not prove that codes or amounts are semantically valid.
> - An EDI acknowledgment proves only the status defined by that exchange contract.

**Runnable lab:** `labs/ch16-legacy/` validates fixed-width records against the frozen synthetic layout and checks the reference interface packet.

<details><summary>Interview questions and model answers — legacy formats</summary>

1. **What do you need to parse fixed-width data?** Exact layout/version, encoding, record width, field types/code sets, and control/terminator rules.
2. **What is EDI awareness for an FDE?** Understand that partner-defined structured transactions and control envelopes need maps, identifiers, acknowledgments, and owner-approved validation; verify exact details with the partner.
3. **What do you do with a short record?** Preserve it, report offset/length and source identity, quarantine it, and ask the source owner; do not silently pad.

</details>

### Exercise 1: Triage a changed feed

Complete [Exercise 1: Triage a changed feed](../../exercises/ch16/feed.md). [Model answer](../../solutions/ch16/exercise-feed.md).

## Concept 2: Discover the enterprise suite's supported surface

### Mental model

**Think about this:** Which interface does the supplier support after an upgrade?

An older business system may offer a supported API, scheduled file export or partner connection. Ask the system owner which one is supported in this environment, how many records it can return, who may use it and how changes are approved. A test environment only proves what you tested there. It does not prove that production has the same data or limits.

**Diagram 16.2 — Test the supported front door and record environment gaps.**

```text
Customer requirement -> supported interface -> sandbox contract evidence
             -> limits/permissions/custom fields -> owner approval -> production gate
```

#### Monday at the customer — fictional composite

The billing suite's sandbox accepts a small export.

- **Tempting wrong move:** connect directly to its database to avoid an API page limit.
- **Better move:** Ask the application owner for the supported export/API path, documented limits, custom-field semantics, and approved test dataset. A formally supported read-only database interface could be considered if the owner and vendor support boundary explicitly include it.

### Tradeoffs

| Surface | Choose it when | Cost if wrong |
|---|---|---|
| Supported API/export | Owner documents and supports the integration contract | Limits or custom-field gaps require mapping/coordination |
| Partner gateway/EDI | Existing transaction flow and partner agreement require it | Mapping and acknowledgment lifecycle can be specialized |
| Direct database read | Explicitly supported, approved, and schema-stable for the use | Bypasses application rules and may break on upgrades |
| Sandbox test | Safe contract behavior can be validated | Parity and production data/permissions may differ |

### Failure walkthrough

- **What you notice:** a custom field is present in the UI but absent from the API export.
- **What to check:** versioned metadata or source-owner comparison shows different exposure/permissions.
- **Possible cause:** field extension or security filtering is environment/interface-specific.
- **How to recover:** stop treating the missing field as null; ask the application owner for the supported surface and field configuration.
- **How to prevent a repeat:** maintain a field/permission matrix and sandbox/production gap log. Owner-confirmed metadata and approved API configuration can resolve the discrepancy.

> **Common misconceptions**
>
> - Direct SQL access can bypass business logic, row filters, audit events, and supported upgrade paths.
> - API limits and custom-field behavior must be verified against the actual tenant/configuration.
> - Sandbox access is not production authorization.

**Checkable artifact:** `solutions/ch16/interface-review.md` documents supported-front-door questions and an explicit no-bypass boundary.

<details><summary>Interview questions and model answers — enterprise integration</summary>

1. **Why prefer a supported front door?** It preserves application-owned validation, security, audit, and upgrade contracts when the customer/vendor supports that path.
2. **What should you learn about limits?** Pagination and quotas, object/field permissions, custom-field exposure, batch constraints, retry behavior, and change/support ownership.
3. **When could direct database access be acceptable?** Only with explicit customer and support-owner approval, documented read scope, schema contract, and lifecycle/support agreement.

</details>

### Exercise 2: Respond to a missing custom field

Complete [Exercise 2: Respond to a missing custom field](../../exercises/ch16/custom-field.md). [Model answer](../../solutions/ch16/exercise-custom-field.md).

## Concept 3: Design access and change boundaries

### Mental model

**Think about this:** Who can approve a change, and how would the operator undo it?

An old system may connect to a database, a partner and several support teams. Ask for the smallest access needed and name its purpose. Have the system owner approve extracts and repeat runs. Keep a way to return to the last integration version without changing the original records. If nobody owns an access path, stop and ask the customer who can decide.

**Diagram 16.3 — Ownership and support boundaries are part of the interface.**

```mermaid
flowchart TD
    R[Integration request] --> O{Application owner confirms surface?}
    O -->|Yes| P[Approved scope, limits, and change window]
    O -->|No| H[Hold; request supported path]
    P --> T[Sandbox contract test]
    T --> G{Evidence and approval complete?}
    G -->|Yes| W[Controlled production window]
    G -->|No| H
    W --> M[Monitor and hand over to named operator]
```

#### Monday at the customer — fictional composite

A production extract failed and a team asks the FDE for a shared admin login. The tempting move is to reuse it “just to inspect the schema.” Request a named read-only identity or approved sanitized export, with application and security owners, time boundary, audit, and revocation. A customer-approved emergency procedure may change the route while preserving attribution and scope.

### Tradeoffs

| Approach | Choose it when | Cost if wrong |
|---|---|---|
| Named read-only identity | Interactive diagnosis is approved | Access lifecycle and audit coordination take time |
| Sanitized export | Question can be answered offline | Some context may be removed and need owner confirmation |
| Shared admin login | Avoid; attribution and scope are poor | Untraceable changes and excessive authority |
| Controlled change window | Integration behavior can affect customer operations | Delayed delivery but safer rollback and support coverage |

### Failure walkthrough

- **What you notice:** a legacy integration stops after an application upgrade.
- **What to check:** schema/API version, field exposure, or partner map changed.
- **Possible cause:** no owner notification or compatibility check.
- **How to recover:** pause affected runs, use approved rollback/version pin if safe, preserve source/output controls, and engage the application owner.
- **How to prevent a repeat:** upgrade calendar, contract fixtures, named escalation, and pre-window validation. A vendor/customer deprecation notice or tested compatibility statement changes the rollout plan.

> **Common misconceptions**
>
> - A read-only connection can still expose sensitive data or overload a production database.
> - A legacy team's access route does not automatically authorize an FDE to use it.
> - Rollback must include data effects and checkpoints, not just application binaries.

**Checkable artifact:** the reference change/ownership plan in `solutions/ch16/change-plan.md` includes stop, rollback, and handover roles.

<details><summary>Interview questions and model answers — boundaries and change</summary>

1. **What must be in an access request?** Named identity, purpose, exact resource/action, environment, duration, approver, audit, and revoker.
2. **What do you verify before an upgrade window?** Contract/version changes, sample compatibility, backup/rollback boundaries, operator coverage, and acceptance evidence.
3. **What if no supported integration route is known?** Stop external access attempts, continue with approved artifacts/local fixtures, and ask the application owner to identify the supported route.

</details>

### Exercise 3: Write a support-boundary decision

Complete [Exercise 3: Write a support-boundary decision](../../exercises/ch16/boundary.md). [Model answer](../../solutions/ch16/exercise-boundary.md).

## Mid-chapter Exercises

### Exercise 4: Review a partner acknowledgment

Complete [Exercise 4: Review a partner acknowledgment](../../exercises/ch16/ack.md). [Model answer](../../solutions/ch16/exercise-ack.md).

## Chapter Project: Legacy interface discovery packet

### Overview and learning goals

Prepare a supportable interface decision for a fictional enterprise billing system with a fixed-width export, custom fields, and an unknown production access boundary.

### Customer context

Use synthetic fixture data only. The customer has an application owner, but API/EDI support, field exposure, limits, and sandbox parity are unconfirmed. No direct database connection is authorized.

### Functional requirements

1. Record layout/version, encoding, widths, code lists, control totals, and acknowledgment semantics to confirm.
2. Compare supported API/export/partner gateway/direct DB options and mark approval status.
3. Document sandbox evidence separately from production permission and limitations.
4. Name access, application, partner, and operations owners or state that they remain unassigned.
5. Define malformed-record handling, rollback, replay, and upgrade/change-window gates.

### Non-functional requirements

No external calls, no real data/credentials, read-only synthetic validation, traceable decisions, and no unsupported vendor/product claims.

### Deliverables and exact file tree

```text
solutions/ch16/
  interface-review.md
  change-plan.md
  exercise-feed.md
  exercise-custom-field.md
  exercise-boundary.md
  exercise-ack.md
  layout-check.json
  expected-output.txt
labs/ch16-legacy/
  README.md
  layout_check.py
  expected-output.txt
  check.py
  tests/test_layout.py
```

### Step-by-step guide

1. Inspect the frozen synthetic fixed-width layout and retain original record text.
2. Validate width and explicit field slices; report malformed records.
3. Write the supported-front-door and owner questions without assuming provider behavior.
4. Separate transport receipt, business acknowledgment, and downstream reconciliation.
5. Define a stop/rollback/handover plan and run the checker/tests.

### Acceptance criteria

```bash
python labs/ch16-legacy/layout_check.py
python -m unittest discover -s labs/ch16-legacy/tests -v
python labs/ch16-legacy/check.py solutions/ch16
```

Output matches `expected-output.txt`; tests reject wrong record width and preserve valid field slices; packet checker finds owner/support and approval boundaries.

### Scoring rubric

| Area | Missing | Partial | Solid | Excellent |
|---|---|---|---|---|
| Problem understanding | Calls system opaque | Names format | Contract and owner questions explicit | Evidence changes recommendation clearly |
| Scope/correctness | Guesses offsets/access | Some validation | Versioned layout and front door compared | Acknowledgment and replay semantics explicit |
| Data handling | Silently repairs | Quarantines errors | Preserves raw and control evidence | Reconciliation/lineage closes each run |
| Reliability/security | Shared/broad access | Some boundary limits | Approved scope and rollback | Named handover/support ownership |
| Communication | Assumes vendor behavior | Caveats generic | Unknowns and decision owner stated | Actionable customer request and gate |

### Self-review checklist

- What happens for empty, late, duplicate, or malformed input?
- Who owns a 3 a.m. rejected acknowledgment?
- What if access is revoked during a batch?
- Can deployment/data effects be rolled back safely?
- Who approves direct DB access, partner maps, and production changes?

### Stretch goals

1. Add a synthetic EDI envelope/control-reference parser with no external standard claims.
2. Add layout-version fixtures and a migration compatibility test.
3. Add a sandbox-versus-production field-permission matrix for a fictional suite.

### Reference solution

See `solutions/ch16/`.

## Recap

- Treat fixed-width and partner maps as versioned contracts.
- Validate width, types, code lists, control totals, and business acknowledgments.
- Discover supported enterprise surfaces, limits, permissions, and custom-field behavior.
- Prefer approved front doors; direct database access needs explicit support/owner approval.
- Make access, change, rollback, replay, and handover ownership visible.

## Self-check Quiz

1. A fixed-width row is short. Should the parser pad it and continue?
2. What is the difference between transport acceptance and business acceptance?
3. Does a sandbox export prove production custom-field access?
4. When can direct database access be considered?
5. What information should be retained when a partner map version changes?

<details><summary>Show quiz answers</summary>

1. No; preserve and quarantine it until the layout/producer owner resolves the discrepancy.
2. Transport acceptance means the message was received at that layer; business acceptance follows the transaction-specific acknowledgment and reconciliation rules.
3. No; it proves only the tested sandbox configuration.
4. Only when explicitly approved and supported, with documented scope, schema/lifecycle, and owner boundaries.
5. Version, source/control IDs, effective window, mapping differences, tests, approval, and replay/rollback plan.

</details>

## Further reading

- [Frozen fixed-width fixture and file-drop contract](../../world/README.md#frozen-world-interface-v1).
- [Engineering and integration references](../../SOURCES.md#engineering-and-integration).
