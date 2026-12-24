# Chapter 6 lab: local payment reader

Use Python 3 from the course root. The mock API listens on loopback and requires only the training token. Never connect this exercise to an external endpoint. Use the starter to implement the contract in the chapter; the reference is in `solutions/ch06/project/`.

```bash
python -m unittest discover -s labs/ch06-backend/tests -v
```

The tests start and stop a disposable loopback server and compare the reference output with `expected-output.txt`. For a manual run start `python world/mock_api.py` in one terminal, then run `python solutions/ch06/project/payment_reader.py` in a second. Stop the mock with Ctrl+C. If the default port is occupied use the same unused `--port` in both commands.
