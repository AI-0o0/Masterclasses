# Exercise 1: Review an encoding change

A partner export changes from UTF-8 to a legacy single-byte encoding and one name is corrupted after ingestion. Produce a safe investigation checklist covering source evidence, preservation, comparison, owner, and rollout gate. Avoid rewriting the source and avoid replacement decoding.

**What a good answer contains:** byte-preserving containment, owner-confirmed encoding, strict candidate-decoder comparison, regression fixture, approved replay, and lineage.

**Hint:** start at the original byte sequence. **Difficulty:** Medium.
