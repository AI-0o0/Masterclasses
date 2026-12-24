# Exercise 2: Plan a backfill

Design a backfill for a corrected mapping across a bounded date range while normal loads continue. Define isolation, overlap policy, checkpoint ownership, reconciliation, and rollback.

**What a good answer contains:** owner-approved range, immutable source evidence, repeat-safe destination plan, controls, failure stop, and consumer communication. **Hint:** normal and historical runs may touch the same partitions. **Difficulty:** Hard.
