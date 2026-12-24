# Northwind Freight & Finance — simulation decision record, 2026-12-23

Accountable: finance controller. Request: Clear freight invoices automatically. Scope: Reconcile invoices, payments and ledger entries under human control.

### Scope and source ownership

The sponsor wants automation while Treasury disputes the mapping. Produce a traceable queue of differences and missing evidence. Limit the slice to read-only comparison. Reopen when Treasury validates the crosswalk and units.

### Three-way reconciliation

A single component appears short while a sibling payment settles the residual. Reject ambiguous ledger mappings and malformed records before review. Compare the complete payment group before classifying differences. Reopen when the final manifest confirms a residual.

### Approval, audit and interruption

The operator loses confirmation during a review. Refuse changed evidence and obtain a fresh decision. Inspect the durable key and revalidate evidence before a retry. Reopen when the audit store confirms a missing effect.

### Restricted deployment and ownership

The staging demo succeeds but the target has no outbound internet. Document the controller’s decision separately from the technical test result. Keep deterministic comparison available without the advisory feature. Reopen when the local operator demonstrates the approved offline path.
