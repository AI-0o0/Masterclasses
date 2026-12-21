# Task 2 reference — Overflow-aware sum

Use an integer-like constraint that admits the named amount type. Before adding a positive value, reject when total > MaxInt64-value; before adding a negative value, reject when total < MinInt64-value. Return the original error and no partial successful result when an overflow would occur.
