# Postmortems, Retrospectives and Product Feedback — offline lab

Goal: Prevent a repeat and turn evidence into a reusable product decision. Use Python 3 from the course root after `python world/generate.py --output world/generated --seed 20261223`. Only synthetic fixtures are used. No live model, identity service, or production system is tested.

Read `cases.json` as [name, keyword arguments, expected result]. Implement `decide` in `starter.py` without reading expected labels. Run your version with Git Bash:

```bash
FDE_EXERCISE=29 python -m unittest discover -s labs/ch29-retrospective/tests -v
```

Reference and acceptance:

```bash
python solutions/ch29/reference.py
python -m unittest discover -s labs/ch29-retrospective/tests -v
```

Match `expected-output.txt`, including failure cases. Re-run to reset in-memory state. Compare your reasoning with [the decision record](../../solutions/ch29/decision.md).
