# Exercise 4: Review an unsafe retry policy

A scheduled task retries forever and advances the watermark before writing. Identify hazards and a safer commit/recovery sequence.

**What a good answer contains:** bounded retry/deadline, durable output before checkpoint, idempotency, validation, and escalation. **Hint:** orchestration retry state and data commit state are separate. **Difficulty:** Medium.
