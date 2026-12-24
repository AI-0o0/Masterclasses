# Northwind Freight & Finance — engagement brief

Fictional composite. The sponsor asks for automatic invoice clearance before close. Treasury needs a queue that distinguishes a missing ledger leg from a genuine disagreement. The controller reserves all decisions. The restricted production zone has internal SSO and no outbound internet. The exercise simulates these boundaries with local files and caller identities. No actual accounting record changes are permitted.

## Project tree and public interfaces

```text
capstone/northwind-engagement/
  README.md       scope, milestones, diagrams, runbook, acceptance
  mapping.json    finance-supplied synthetic ledger-to-invoice and currency crosswalk
  reconcile.py    read-only imports, comparison, proposal and atomic review history
  acceptance.py   disposable fault and restart drills
labs/ch34-northwind/
  starter.py      implement decide(fault) for the scenario drills
  cases.json      staged decisions and labels
  expected-output.txt  reproducible transcript
  README.md       local starter workflow
  tests/test_ch34.py   replay and CLI contracts
solutions/ch34/
  reference.py    executable scenario driver
  decision.md     owner decisions and recovery conditions
  acceptance.md   sponsor handoff and exception register
  exercise-1.md   scope answer
  exercise-2.md   reconciliation answer
  exercise-3.md   review answer
  exercise-4.md   deployment answer
```

Build your own module against `compare(world, mapping)`, `revision(report)`, `proposal(report, invoice, requester)`, `review(db, current, requested, approved, identity, interrupt=False)` (interrupt is keyword-only) and `decide(fault)`. In a disposable course copy, run the acceptance suite against it. Keep credentials, real identity responses, unredacted support data and production connection strings out of every deliverable.

## Eight simulated weeks and milestone reviews

Each numbered item is a separate review. Record the artifact, decision and role accepting it. If an owner declines, leave the item open and demonstrate a manual path. Schedule assumption: [calculation](../../calc/northwind-weeks.json).

| Week | Milestones | Acceptance evidence and owner |
|---|---|---|
| 1 | 1. Observe manual close. 2. Negotiate a read-only scope. | Sponsor marks automatic posting out of scope; controller identifies exception categories. |
| 2 | 3. Inventory source fields. 4. Validate ledger crosswalk. | Treasury identifies currency authority, batch finality and missing relationships. |
| 3 | 5. Import a snapshot. 6. Corrupt a fixed-width row. | Data lead demonstrates immutable input and rejection before publication. |
| 4 | 7. Group split settlements. 8. Review void, zero and orphan cases. | Controller traces components and checks totals per currency without a write. |
| 5 | 9. Prepare a revision-bound proposal. 10. Attempt self-approval and changed evidence. | Security sees both paths blocked. |
| 6 | 11. Enable advice in isolation. 12. Rehearse offline package and role loss. | Operator shows the stub cannot authorize change; identity owner records local simulation limits. |
| 7 | 13. Interrupt before commit. 14. Restart after a lost confirmation. | Deputy demonstrates rollback and deduplicated replay in SQLite. |
| 8 | 15. Run acceptance repeatedly. 16. Transfer ownership. | Duty manager reproduces results and sponsor records a scoped hold or acceptance. |

## Architecture and data model

**View 1 — deployment boundaries.** Only reviewed artifacts cross into the restricted runtime.

```mermaid
flowchart LR
  Stage[Staging] --> Gate[Local transfer review]
  Gate --> Zone[Restricted runtime]
  SSO[Internal SSO] --> Zone
  Zone --> Audit[Local audit]
```

**View 2 — relationships.** Payment links are logical and may be absent. Each posted ledger ID needs an approved crosswalk; currency comes from that mapping. A void line is excluded. Never infer currency from a ledger ID.

```mermaid
erDiagram
  INVOICE o|--o{ PAYMENT : settles
  INVOICE ||--o| MAPPING : identifies
  MAPPING o|--|| LEDGER : resolves
  INVOICE ||--o{ AUDIT : reviewed
```

Invoice key: `invoice_no`; filter `deleted_at IS NULL`. Payment key: `payment_ref`; group settled entries by invoice and currency. Ledger: ASCII ID `[0:6]`, signed minor amount `[6:14]`, date `[14:22]`, status `[22]`. Do not join by amount or date. The audit key is `(invoice, revision, action)`; requester and reviewer remain separate. The report revision covers the comparison result, including component and issue references. It does not authenticate source files. Full production evidence also needs signed-off batch identity, freshness and completeness controls.

**View 3 — comparison.** The lab retains missing evidence even when amounts equal zero.

```mermaid
flowchart TD
  B[Active invoices] --> J[Join by ID and currency]
  P[Settled components] --> G[Group payments]
  G --> J
  L[Posted ledger] --> J
  J --> Q[Differences and missing rows]
  J --> M[Balanced rows]
```

**View 4 — human authorization.** Only the review annotation is simulated. Model text has no write path.

```mermaid
sequenceDiagram
  Operator->>Service: Request exception review
  Service->>Controller: Display exact proposal and revision
  Controller->>Service: Approve displayed action
  Service->>Service: Revalidate role and snapshot
  Service->>Audit: Insert once if valid
  Audit-->>Operator: Recorded or duplicate
```

**View 5 — recovery.** An ambiguous outcome requires inspection of committed state.

```mermaid
stateDiagram-v2
  [*] --> Proposed
  Proposed --> Held: stale or denied
  Proposed --> Committing: approved
  Committing --> Inspect: interrupted
  Inspect --> Proposed: absent and revalidated
  Inspect --> Recorded: already committed
  Committing --> Recorded: committed
```

## Operator runbook and acceptance gate

From the course root, generate only synthetic inputs. The generated Ledgerly records are reused as Northwind training data under the supplied fictional mapping. A new process and temporary directory isolate each acceptance run.

```bash
python world/generate.py --output world/generated --seed 20261223
python solutions/ch34/reference.py
python -m unittest discover -s labs/ch34-northwind/tests -v
for run in 1 2 3 4 5; do python capstone/northwind-engagement/acceptance.py || exit 1; done
```

Require identical reference output and every drill green. Reject empty or malformed imports. Pause review when a manifest is late; ask Treasury for batch confirmation. On drift, discard approval, refresh and display the new comparison. On timeout inspect the audit key; if present, return its existing result. If absent, repeat authorization against current evidence before retrying. On revocation disable review and use the controlled manual queue. An application rollback must preserve the audit database and use a compatible reader.

The controller signs only the simulated workflow after the deputy reproduces recovery and reconciles the [exception register](../../solutions/ch34/acceptance.md). No production release follows automatically. External SSO, real access revocation, zone isolation, backup restore and the race between independent source refresh and approval need customer-operated validation. For live use bind the review to a locked or conditionally updated source revision and persist rejected attempts in a protected audit service.
