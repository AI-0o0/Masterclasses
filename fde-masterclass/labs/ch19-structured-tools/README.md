# Chapter 19 lab: structured output and scoped tools

Offline deterministic simulator. It does not call an LLM, database, or external service; mutation is recorded only in in-memory teaching state.

```bash
python labs/ch19-structured-tools/simulator.py
python -m unittest discover -s labs/ch19-structured-tools/tests -v
python labs/ch19-structured-tools/check.py solutions/ch19
```

Acceptance: exact demo output matches `expected-output.txt`, tests cover schema/reference/tool/approval/idempotency errors, and packet checker passes. This simulator is not production authorization or an audit system.
