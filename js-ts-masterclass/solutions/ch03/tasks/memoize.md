# Bounded memoization task answer

Use a private Map in a closure, validate the key type, and evict the oldest key when capacity is reached. The caller receives only a function, never the Map. A production implementation should state that its result is deterministic for each key.
