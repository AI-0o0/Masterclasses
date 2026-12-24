# Chapter 15 lab: incremental pipeline state

This standard-library in-memory model demonstrates source-offset checkpointing, repeat-safe event identity, late event visibility, validation failure, and distinct stale/missing-run alerts. It performs no network or file writes.

```bash
python labs/ch15-pipelines/pipeline.py
python -m unittest discover -s labs/ch15-pipelines/tests -v
python labs/ch15-pipelines/check.py solutions/ch15
```

Acceptance: demo output matches `expected-output.txt`; tests cover repeat, lateness, failed validation, and alert conditions. Values are teaching fixtures and not production freshness targets.
