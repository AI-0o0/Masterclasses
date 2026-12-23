# Model answer: Compute and interpret an error budget

Assumptions: 28 days, 40,000,000 valid requests, request-based success SLO 99.95%.

Allowed bad fraction is `1 - 0.9995 = 0.0005`.

<!-- calc: ch00.exercise_error_budget_requests -->
**Verified result:** exercise_error_budget_requests=20000 bad requests.

<!-- calc: ch00.exercise_error_budget_minutes -->
**Verified result:** exercise_error_budget_minutes=20.16 minutes under a separate time-based SLI. Both values use the same fraction but weight a different population: the request budget weights each valid request equally, while the time budget weights seconds equally. A peak-hour outage therefore consumes a larger fraction of request budget than an equally long quiet-hour outage.

If the burn rate accelerates, pause risky rollouts and inspect the dominant user-visible failure before tuning a component based only on CPU.
