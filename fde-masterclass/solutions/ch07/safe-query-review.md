# Safe query review — fictional Ledgerly extract

## Purpose and scope

Produce an active-invoice/payment discrepancy report from the generated SQLite fixture. Read-only, bounded to the fixture, no network, no writes, no credentials, and no customer data.

## Owner and approval

The analyst prepares the query; a finance process owner reviews interpretation; the database owner confirms the permitted read role and execution window. Those roles are fictional and must be assigned in a real engagement.

## Query and evidence

Use the CTE in `exercise-reconcile.sql`, inspect its plan, retain the SQL and sanitized row-level output, and show orphan payments separately. Treat the local plan as fixture-specific evidence.

## Stop condition and recovery

Stop if the connection is not read-only, scope is broader than the approved fixture, runtime/resource behavior is unexpected, or field meaning is disputed. No rollback is needed for a read-only fixture; close the connection and regenerate the disposable database if the local workspace is changed.
