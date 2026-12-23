# Unit 02 Exercise 03 — Work in flight

## Model answer

Assumptions: average arrival rate is 4,000 jobs/s, mean time from admission through completion is 80 ms, and both values cover the same stable boundary. Convert 80 ms to 0.08 s. Little’s Law gives L = λW = 4,000 jobs/s × 0.08 s.

<!-- calc: ch02.exercise03_mean_jobs_in_system -->
**Verified result:** exercise_mean_jobs_in_system=320 jobs.

This is average work in the system. It is not a worker recommendation: service capacity, queueing variation, deadline, and concurrency limits are not supplied.
