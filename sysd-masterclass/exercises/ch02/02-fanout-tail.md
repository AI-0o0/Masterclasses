# Unit 02 Exercise 02 — Fan-out tail

## Model answer

Assumptions: all 20 branches are required, each independently meets its p99.9 threshold with probability 0.999, and the aggregate exceeds the threshold if any branch exceeds it. The probability all branches meet the threshold is 0.999²⁰. The complement is 1 − 0.999²⁰.

<!-- calc: ch02.exercise02_slow_branch_probability -->
**Verified result:** exercise_at_least_one_slow_branch_pct=1.9811%.

This is the probability at least one branch crosses its own p99.9 threshold under the stated assumptions. It is not the aggregate request’s p99 latency value. Correlated branches can produce a different probability.
