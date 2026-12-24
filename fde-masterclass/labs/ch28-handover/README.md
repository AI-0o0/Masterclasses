# Handover and Operations — offline lab

Goal: Transfer recovery authority to a customer operator. Use Python 3 from the course root after `python world/generate.py --output world/generated --seed 20261223`. Only synthetic fixtures are used. No live model, identity service, or production system is tested.

Read `cases.json` as [name, keyword arguments, expected result]. Implement `decide` in `starter.py` without reading expected labels. Run your version with Git Bash:

```bash
FDE_EXERCISE=28 python -m unittest discover -s labs/ch28-handover/tests -v
```

Reference and acceptance:

```bash
python solutions/ch28/reference.py
python -m unittest discover -s labs/ch28-handover/tests -v
```

Match `expected-output.txt`, including failure cases. Re-run to reset in-memory state. Compare your reasoning with [the decision record](../../solutions/ch28/decision.md).
