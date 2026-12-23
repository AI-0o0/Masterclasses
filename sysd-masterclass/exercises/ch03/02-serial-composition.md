# Unit 03 Exercise 02 — Serial composition

## Model answer

Assumptions: all three services are required and their availability events are independent for this estimate. Product: 0.9999 × 0.9990 × 0.9995 × 100.

<!-- calc: ch03.exercise02_serial_availability -->
**Verified result:** exercise_serial_availability_pct=99.8401%.

The complements are 0.01%, 0.10%, and 0.05%; the 99.90% service has the largest individual unavailability contribution. Correlated failures and recovery semantics can change the parent result.
