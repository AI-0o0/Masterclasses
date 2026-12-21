# Task 3 reference: atomic transfer

The essential algorithm is: validate distinct IDs and positive cents; start a transaction; lock both account rows in ascending ID order; verify both rows exist and the source has enough funds; update both; confirm one row changed per update; commit. Always defer rollback as a safety net. Never call a broker or webhook while holding these locks.

```sql
SELECT id, balance_cents
FROM accounts
WHERE id IN ($1, $2)
ORDER BY id
FOR UPDATE;
```

After scanning, map balances by ID rather than relying on the requested transfer direction. If the source balance is too small, return an insufficient-funds domain error; the deferred rollback leaves both rows unchanged. Then execute parameterized debit and credit updates and check each command tag's affected-row count is exactly one. A database constraint such as `CHECK (balance_cents >= 0)` provides a second line of defense. Commit only after both updates succeed.

For a true ledger, insert balanced immutable debit and credit entries in the same transaction rather than treating a mutable balance as the source of truth.
