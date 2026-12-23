# Unit 02 Exercise 01 — Throughput to bandwidth

## Model answer

Assumptions: the endpoint completes 75 responses/s and the average body is 24,000 bytes/response. The estimate is payload only; headers, TLS framing, retransmission, and request bytes are excluded. Using 8 bits/byte and decimal Mbps (1,000,000 bits/s):

75 responses/s × 24,000 bytes/response × 8 bits/byte ÷ 1,000,000 bits/Mbps = 14.4 Mbps.

<!-- calc: ch02.exercise01_payload_bandwidth -->
**Verified result:** exercise_payload_bandwidth_mbps=14.4 Mbps.

Throughput remains 75 completed responses/s. Bandwidth is the estimated payload bit rate. A packet capture or link telemetry is needed for total wire traffic.
