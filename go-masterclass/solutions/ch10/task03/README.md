# Task 3 reference — Deadline-aware retry

Classify the error before retrying. For transient failures, create a timer with a capped exponential delay and select on timer.C versus ctx.Done. Stop the timer on cancellation and return ctx.Err. Return permanent errors immediately and stop after the fixed attempt budget.
