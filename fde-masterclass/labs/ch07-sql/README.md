# Chapter 7 lab: read-only SQLite profile

Run from the course root. The lab regenerates the synthetic database in a temporary directory, opens it read-only, and verifies split payments, the orphan, soft deletion, and the documented index. It makes no network calls and no persistent database changes.

```bash
python labs/ch07-sql/check.py
python -m unittest discover -s labs/ch07-sql/tests -v
```
