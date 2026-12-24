# Chapter 18 lab: assumed token and cost scenario

This offline calculator uses only the checked-in fictional scenario assumptions. The blended rate is not provider pricing; no model call, tokenizer, network, or credential is used.

```bash
python labs/ch18-llm-fundamentals/cost.py
python -m unittest discover -s labs/ch18-llm-fundamentals/tests -v
python labs/ch18-llm-fundamentals/check.py solutions/ch18
python scripts/check-math.py
```

Acceptance: deterministic stdout matches `expected-output.txt`, tests pass, reference packet check passes, and math records recompute. Replace assumptions only for a clearly labeled scenario; consult current provider terms before any real estimate.
