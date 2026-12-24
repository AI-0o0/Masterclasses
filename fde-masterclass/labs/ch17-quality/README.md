# Chapter 17 lab: quality and reconciliation

The evaluator opens only the generated fictional SQLite file in read-only mode. It reports orphan/split/component findings and applies no adjustments.

```bash
python world/generate.py --output world/generated --seed 20261223
python labs/ch17-quality/evaluator.py
python -m unittest discover -s labs/ch17-quality/tests -v
python labs/ch17-quality/check.py solutions/ch17
```

Acceptance: exact output matches the expected file, all tests pass, and the reference report checker confirms unresolved exceptions remain visible. No production truth or financial adjustment is inferred.
