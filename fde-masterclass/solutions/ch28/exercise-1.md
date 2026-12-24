# Architecture and operating runbooks — decision for the duty manager

**What happened:** A dashboard is green but yesterday’s manifest is still current.

Write a step like “If batch 12 is complete, compare its row count with the receipt. Stop if the counts differ.”

**What to do:** Compare source sequence with the committed checkpoint before restarting anything.

**Reconsider when** the producer confirms a new complete batch. Until then the risk is duplicate dispatch.
