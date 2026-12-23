# Task: idempotency replay

Extend the payment API to hash the canonical request body. Reusing a key with the same body replays; reusing it with a different body returns 409 and idempotency_key_reused.

Difficulty: Hard.
