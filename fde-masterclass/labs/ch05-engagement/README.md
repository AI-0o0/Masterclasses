# Chapter 5 lab: engagement gates

Write a synthetic gate record matching the three gate names in the chapter. Use Python 3 from the course root. The reference command reads a local JSON file and neither contacts a service nor changes state.

```bash
python labs/ch05-engagement/check.py solutions/ch05/project/gates.json
python -m unittest discover -s labs/ch05-engagement/tests -v
```

Compare stdout with `expected-output.txt`. Try creating a copy of the JSON with `decision` set to `advance` while an access gate remains open; expect exit status 1. Delete the copy to reset. A structural pass still requires a human to confirm authority and inspect the evidence.
