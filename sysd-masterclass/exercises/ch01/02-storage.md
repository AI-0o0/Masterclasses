# Model answer: Estimate a retained-data envelope

Assumptions: (1) 80,000 records arrive each day; (2) each stored record averages 1,500 bytes including the modeled metadata; (3) the rate stays constant for 30 days; (4) three full copies are retained; (5) units are decimal (`1 GB = 1,000,000,000 bytes`); (6) indexes, backups, compaction space, and deletion delay are excluded.

Daily logical growth is `80,000 records/day × 1,500 bytes/record = 120,000,000 bytes/day = 0.12 GB/day`. Thirty-day logical retention is `0.12 GB/day × 30 days = 3.6 GB`. Three copies produce `3.6 GB × 3 = 10.8 GB` of replicated data before the excluded overheads.

<!-- calc: ch01.exercise02_daily_storage_gb -->
**Verified result:** exercise_raw_storage_per_day=0.12 GB/day.

<!-- calc: ch01.exercise02_physical_storage_gb -->
**Verified result:** exercise_physical_storage=10.8 GB.

Treat 10.8 GB as a lower-bound planning input, not an allocation target. The deciding unknowns are actual encoded row size, indexes, backups, replica placement, and space reserved for maintenance. If a measured representative dataset shows 1,500 bytes already includes indexes or if copies use erasure coding, revise the model and state the new storage semantics rather than silently retaining the three-copy assumption.
