# Exercise 1: Set a checkpoint rule

Specify checkpoint and replay behavior for a source that can resend events and deliver them out of order. Include identity, ordering evidence, late policy, and commit boundary.

**What a good answer contains:** durable source identity/cursor, event/arrival time, repeat-safe writes, validation-before-checkpoint, and safe behavior when cursor guarantees are unknown. **Hint:** distinguish event time from source cursor. **Difficulty:** Medium.
