# Setting Expectations and Acceptance for AI Work — offline lab

Goal: Define a defensible pilot decision under uncertainty. Use Python 3 from the course root after `python world/generate.py --output world/generated --seed 20261223`. Only synthetic fixtures are used. No live model, identity service, or production system is tested.

Read `cases.json` as [name, keyword arguments, expected result]. Implement `decide` in `starter.py` without reading expected labels. Run your version with Git Bash:

```bash
FDE_EXERCISE=25 python -m unittest discover -s labs/ch25-ai-acceptance/tests -v
```

Reference and acceptance:

```bash
python solutions/ch25/reference.py
python -m unittest discover -s labs/ch25-ai-acceptance/tests -v
```

Match `expected-output.txt`, including failure cases. Re-run to reset in-memory state. Compare your reasoning with [the decision record](../../solutions/ch25/decision.md).
