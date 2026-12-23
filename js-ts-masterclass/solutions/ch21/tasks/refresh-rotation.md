# Task: rotating refresh tokens

Design a table and service method that accepts one refresh token, stores only its digest, revokes the old row, creates a new row in the same transaction, and detects reuse of a revoked token family.

Difficulty: Hard.
