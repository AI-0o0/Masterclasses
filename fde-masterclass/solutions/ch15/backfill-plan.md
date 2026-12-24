# Backfill plan — fictional Ledgerly

**Range:** owner-approved event-time interval to be recorded per run; no dates are assumed here. **Owner:** Ledger data owner with pipeline operator as executor. **Inputs:** immutable source IDs, source offset/cursor, event time, arrival time, mapping version, and snapshot/contract version.

1. Hold new overlapping work or partition the backfill only after the owner approves isolation and destination write semantics.
2. Record range, run ID, code/mapping version, expected source count/control totals, and current checkpoint.
3. Stage and validate records; apply repeat-safe writes keyed by source identity/version.
4. Reconcile counts and integer-minor-unit totals by currency and review row-level exceptions.
5. Advance the affected checkpoint only after durable writes and validation; preserve the prior run and rollback mapping.
6. On failure, stop, retain staged evidence, and resume only from a verified partition/checkpoint. Do not overwrite the original source history.
