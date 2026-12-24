# Chapter 10 lab: access and credential hygiene

Run the structural checker and tests from the course root. They read fictional packet files only; no identity provider or secret is contacted.

```bash
python labs/ch10-identity/check.py solutions/ch10
python -m unittest discover -s labs/ch10-identity/tests -v
```
