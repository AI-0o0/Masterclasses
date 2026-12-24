# Audit trail and replay — decision for the finance controller

**What happened:** The reviewer clicks again after losing the confirmation.

Save the decision and its audit record together so the next process can find them. Chapter 33 models this with a flag; Chapter 34 uses SQLite.

**What to do:** Look up the original result and reconcile ambiguous state.

**Reconsider when** the operator verifies no effect under the original key. Until then the risk is a second simulated application.
