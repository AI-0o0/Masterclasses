# Exercise answer: late correction

Preserve the original settled event and the late correction with distinct source IDs, event times, arrival times, and schema/version metadata. Hold the correction until the ledger/payment owner confirms currency and correction semantics. If approved, apply it through an idempotent backfill/reconciliation path with an explicit prior-output impact report; do not overwrite history. Notify downstream consumers of the affected time range, revised totals, and run/correction ID. Stop and escalate if ownership, replay safety, or authority is unclear.
