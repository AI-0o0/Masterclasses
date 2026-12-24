# Northwind decision brief — fictional close review

**Decision:** accept a read-only training demonstration only after local checks pass. Hold production. The controller owns decisions; the duty manager owns recovery. No adjustment is authorized.

| Evidence | Observation | Disposition |
|---|---|---|
| INV-1001, PAY-01, L00001 | EUR invoice and payment agree at 125050 minor units. The supplied mapping links a posted row of 1250. | Treasury verifies mapping and units before proposing any remediation. |
| INV-1002 | Zero invoice; no posted ledger evidence. | Keep missing evidence visible. Controller decides whether a zero invoice needs posting. |
| INV-1003, PAY-02, PAY-03, L00003 | USD components 899 and 100 reconcile to 999 minor units and the ledger. | No adjustment; preserve the component trail. |
| PAY-04 | No active invoice for INV-9999. | Quarantine and request upstream ownership. |

**Handover:** deputy replays a failed commit and lost confirmation, then compares audit rows. Escalate to the identity owner on unexpected access. Reopen the release gate only after customer evidence of zone controls, identity, restoration and source finality. Record unresolved items in the close register. These observations refer only to the supplied fixtures.
