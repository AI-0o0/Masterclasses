# Unit 03 Exercise 01 — Request error budget

## Model answer

Assumptions: target is 99.95% or 0.9995; there are 8,000,000 eligible requests during the seven-day window; each request is equally weighted. The allowed unsuccessful fraction is 1 − 0.9995 = 0.0005. Multiply it by the eligible-request denominator.

<!-- calc: ch03.exercise01_error_budget_requests -->
**Verified result:** exercise_allowed_unsuccessful_requests=4000 requests.

This is a request-based budget. A time-based calculation over the same calendar interval would use minutes or seconds rather than eligible requests.
