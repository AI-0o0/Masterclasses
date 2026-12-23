# Model answer: Repair a rushed design review

I would first ask: (1) does the API acknowledgment mean the event is durably accepted or fully delivered; (2) may deliveries be duplicated or reordered; and (3) what is the peak/burst shape and payload size? I would also ask about tenant isolation and retention if either changes the storage boundary.

For 100,000 events/day, average QPS is `100,000 / 86,400`.

<!-- calc: ch00.exercise_average_events_per_second -->
**Verified result:** exercise_average_events_per_second=1.1574 events/s, about 1.16 events/s. If, as a provisional assumption, peak is 10× average:

<!-- calc: ch00.exercise_peak_events_per_second -->
**Verified result:** exercise_peak_events_per_second=11.574 events/s before accounting for retries. This is a starting estimate, not evidence that Kafka or microservices are needed.

The core invariant is: once the API acknowledges an event as accepted, a process crash must not erase the event. I would compare a transactional outbox in the existing relational database with direct broker publication and explain the dual-write gap before choosing. The first deep dive should be the commit/ack failure window, followed by retry and dedup behavior.

I would ask the proposer to map each named tool to a requirement and revisit service decomposition only after the data ownership and scaling bottleneck are understood.
