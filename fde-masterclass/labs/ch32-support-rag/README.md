# Case Study: Support Operations RAG — offline lab

Goal: Give support a cited policy excerpt or a safe handoff. Use Python 3 from the course root after `python world/generate.py --output world/generated --seed 20261223`. Only synthetic fixtures are used. No live model, identity service, or production system is tested.

Read `cases.json` as [name, keyword arguments, expected result]. Implement `decide` in `starter.py` without reading expected labels. Run your version with Git Bash:

```bash
FDE_EXERCISE=32 python -m unittest discover -s labs/ch32-support-rag/tests -v
```

Reference and acceptance:

```bash
python solutions/ch32/reference.py
python -m unittest discover -s labs/ch32-support-rag/tests -v
```

Match `expected-output.txt`, including failure cases. Re-run to reset in-memory state. Compare your reasoning with [the decision record](../../solutions/ch32/decision.md).
