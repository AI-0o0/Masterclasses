# Chapter 12 lab: webhook and file-drop boundaries

Run from the course root. This is an offline pure-function lab: it starts no server and uses no real credentials or external service. The key and event/file data are synthetic examples. The in-memory replay set is for teaching only; production dedupe state must be durable and shared according to the approved design.

```bash
python labs/ch12-integration/receiver.py
python -m unittest discover -s labs/ch12-integration/tests -v
python labs/ch12-integration/check.py solutions/ch12
```

Acceptance: all tests pass, demo output exactly matches `expected-output.txt`, and the reference packet checker passes. Tests do not establish provider behavior, production readiness, durable storage, or an approved authentication scheme. Reset requires no cleanup; Python may create disposable `__pycache__` directories.
