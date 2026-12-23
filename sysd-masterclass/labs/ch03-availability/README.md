# Unit 03 availability lab

This standard-library lab uses 100,000 seeded Monte Carlo trials per model to compare a four-stage required serial path, two independent parallel zones with a router in series, and two zones with an explicit common-cause event. The seeds and assumptions are fixed so output can be compared exactly.

The serial component availabilities are 99.99%, 99.98%, 99.95%, and 99.90%, with seed `202603`. The two-zone model uses 99.9% availability per zone and a 99.95% router, with seed `202604`. The common-cause model uses 99.9% per zone and a 0.05% shared-fault probability per abstract interval, with seed `202605`. The model assumes one surviving zone is sufficient and treats local zone failures as independent.

## Run

```sh
python3 -m unittest discover -s tests -v
python3 main.py
```

The repository verifier diffs output against [expected-output.txt](expected-output.txt).

## Model boundaries

Each simulated trial is one abstract availability interval. Components independently return available according to configured probabilities unless the common-cause event is drawn. A serial path succeeds only if each required component succeeds; a parallel pair succeeds if either zone succeeds; a router is required in series. The model has no time axis, repair duration, traffic weighting, partial capacity, state replication, failover delay, or confidence interval. Monte Carlo output varies with seed and trial count; it is an educational approximation, not a measured SLO or provider guarantee.
