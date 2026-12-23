# Model answer: Convert a daily count into a peak rate

Assumptions: (1) the API receives 3,000,000 requests in a 24-hour day; (2) the daily count is spread uniformly only for the average-rate calculation; (3) peak is provisionally 8× average; (4) retries are excluded from the stated request count.

There are `24 h/day × 60 min/h × 60 s/min = 86,400 s/day`. Average rate is `3,000,000 requests/day ÷ 86,400 s/day = 34.7222 requests/s`. Applying the exercise's explicit peak assumption gives `34.7222 requests/s × 8 = 277.7776 requests/s`, or about 278 requests/s after sensible rounding.

<!-- calc: ch01.exercise01_average_qps -->
**Verified result:** exercise_average_qps=34.7222 requests/s.

<!-- calc: ch01.exercise01_peak_qps -->
**Verified result:** exercise_peak_qps=277.7778 requests/s.

The 8× factor is an exercise assumption, not a general property of traffic. Before capacity planning, replace it with a measured peak over a named interval and include retries, scheduled bursts, and tenant skew. A daily count cannot reveal whether the peak lasts one second or one hour; those scenarios need different queue capacity and recovery plans.
