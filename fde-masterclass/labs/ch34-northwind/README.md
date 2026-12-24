# Capstone: Northwind Engagement — offline lab

Goal: Reconcile invoices, payments and ledger entries under human control. Use Python 3 from the course root after `python world/generate.py --output world/generated --seed 20261223`. Only synthetic fixtures are used. No live model, identity service, or production system is tested.

Read `cases.json` as [name, keyword arguments, expected result]. Implement `decide` in `starter.py` without reading expected labels. Run your version with Git Bash:

```bash
FDE_EXERCISE=34 python -m unittest discover -s labs/ch34-northwind/tests -v
```

Reference and acceptance:

```bash
python solutions/ch34/reference.py
python -m unittest discover -s labs/ch34-northwind/tests -v
```

Match `expected-output.txt`, including failure cases. Re-run to reset in-memory state. Compare your reasoning with [the decision record](../../solutions/ch34/decision.md).
