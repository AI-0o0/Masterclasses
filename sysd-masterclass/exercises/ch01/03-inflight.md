# Model answer: Estimate mean work in flight

Assumptions: (1) the system is stable over the interval being estimated; (2) average arrival rate is 12,000 requests/s; (3) mean time in the system is 25 ms; (4) the arrival and latency measurements use the same request boundary. Convert time to seconds: `25 ms ÷ 1,000 ms/s = 0.025 s`. Little’s Law gives `L = λW = 12,000 requests/s × 0.025 s = 300 requests` in the system on average.

<!-- calc: ch01.exercise03_inflight -->
**Verified result:** exercise_mean_inflight=300 requests.

This does not mean a pool of 300 workers is sufficient: some requests may be queued, and service-time variance and concurrency limits affect throughput. If mean time rises to 100 ms while arrivals remain 12,000/s, the stable-system estimate becomes 1,200 in flight. If service capacity is below arrival rate, however, the system is not stable and the queue grows without bound until backpressure, admission control, or capacity changes the conditions.
