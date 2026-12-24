# Chapter 14 lab: labeled entity-resolution metrics

Run offline from the course root. The six labeled candidate pairs are fictional and synthetic; they are a calculation exercise, not a representative sample or model-quality claim.

```bash
python labs/ch14-entity-resolution/evaluator.py
python -m unittest discover -s labs/ch14-entity-resolution/tests -v
python labs/ch14-entity-resolution/check.py solutions/ch14
```

Acceptance: deterministic stdout matches `expected-output.txt`; tests cover confusion counts and empty denominators; reference packet checker passes. No external packages or services are needed.
