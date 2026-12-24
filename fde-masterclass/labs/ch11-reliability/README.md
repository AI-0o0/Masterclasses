# Chapter 11 lab: bounded retry and support bundle

The lab implements capped exponential backoff with injected jitter, server-directed rate-limit waits bounded by a total deadline, and a circuit breaker with a half-open probe. It also validates an allowlisted support bundle. Tests are local and deterministic; there are no network calls or real secrets. The jitter sample and clock are supplied by the caller so tests do not sleep or depend on randomness.

```bash
python labs/ch11-reliability/check.py solutions/ch11
python -m unittest discover -s labs/ch11-reliability/tests -v
python labs/ch11-reliability/reliability.py
```

Acceptance: packet check passes, all unit tests pass, and the demo output matches `expected-output.txt`. Run from the course root. To reset, remove Python `__pycache__` directories; tests do not modify fixtures.
