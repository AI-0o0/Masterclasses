# Task 1 reference — Shared request budget

Derive a single child context for the overall operation and pass it to both calls. If either call fails, cancel sibling work, wait for it to exit, and wrap the error with the operation that failed. Do not restart the deadline at the second layer.
