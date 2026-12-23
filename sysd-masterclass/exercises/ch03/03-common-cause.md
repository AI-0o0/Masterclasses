# Unit 03 Exercise 03 — Shared identity dependency

## Model answer

Assumptions: two independent zones each have 99.9% availability, either zone can serve, and a required identity service has independent 99.95% availability. The two-zone success is 1 − (1 − 0.999)² = 99.9999%. Putting identity in series gives 99.9999% × 99.95%.

<!-- calc: ch03.exercise03_shared_identity_baseline -->
**Verified result:** exercise_redundant_zones_with_identity_pct=99.9499%.

A shared identity deployment or regional network failure could correlate identity and zone failures; the product treats them as independent and therefore does not model that common cause.
