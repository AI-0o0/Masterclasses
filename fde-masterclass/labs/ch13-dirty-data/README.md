# Chapter 13 lab: detect dirty-data findings

This offline, read-only lab inspects generated synthetic fixtures and reports all manifested defects D01–D12. It retains source values and never rewrites them. An optional `--output` path writes a JSON findings report. No production data or external services are used.

```bash
python world/generate.py --output world/generated --seed 20261223
python labs/ch13-dirty-data/detector.py
python -m unittest discover -s labs/ch13-dirty-data/tests -v
```

Acceptance: summary output matches `expected-output.txt`, each ID is present exactly once in JSON report mode, and tests confirm missing fixtures fail and source hashes remain unchanged. The findings are observations about this fixed synthetic fixture only.
