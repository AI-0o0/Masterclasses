# Chapter 8 lab: debugging packet

The checker validates a sanitized reproduction packet. It performs no network access and uses no customer data.

```bash
python labs/ch08-debugging/check.py solutions/ch08/repro.md
python -m unittest discover -s labs/ch08-debugging/tests -v
```
