# Chapter 16 lab: legacy fixed-width contract

The lab reads the frozen synthetic layout `ID[0:6], amount[6:14], date[14:22], status[22:23]`. It is read-only, offline, and does not connect to a legacy system. Format details are fixture-specific and are not a claim about any EDI or enterprise product.

```bash
python labs/ch16-legacy/layout_check.py
python -m unittest discover -s labs/ch16-legacy/tests -v
python labs/ch16-legacy/check.py solutions/ch16
```

Acceptance: output matches `expected-output.txt`; malformed width and status are rejected; reference packet checker passes.
