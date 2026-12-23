# Estimation lab

This standard-library lab turns stated workloads into average and peak rates, retained storage, outbound bandwidth, and mean in-flight work. Its primary scenario is Relay: 1,200,000 events/day, 12,000,000 status reads/day, 25,000 bytes/event, 90 days of retention, six destinations/event, a six-times ingest peak factor, three replicas, 20% index/metadata allowance, 15% wire overhead, and 0.3 seconds mean delivery time. It also compares a URL shortener, chat, object storage, and payments with separate assumptions. These are teaching scenarios, not measurements or universal sizing rules. Storage uses decimal MB/GB/TB and network rates use decimal Mbps.

## Run

Run these commands from this lab directory (`labs/ch01-estimation`):

```sh
python3 -m unittest discover -s tests -v
python3 main.py
```

The output is deterministic. It should match `expected-output.txt`; the repository verifier checks that exact diff.

## Model boundaries

The model assumes a steady daily average, a fixed peak multiplier, constant record size, constant destination count, and stable service time. It does not model burst duration, retries, compression, packet/TLS distributions, replication lag, retention deletion delay, per-tenant skew, queue scheduling, or hardware throughput. The power-of-two result is a quick upper bound for mental arithmetic; it is not a storage provisioning recommendation. Little's Law estimates average work in flight over a stable interval; it does not size a worker pool by itself.

## Change-the-model exercise

Change the destination count from six to twelve and explain which outputs double. Then model a 10-minute burst at twice the assumed peak: add a separate burst-duration calculation and explain why average QPS alone cannot size queue capacity.
