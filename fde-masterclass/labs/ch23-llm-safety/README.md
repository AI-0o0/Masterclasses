# LLM Safety, Security and Privacy — offline lab

Goal: Prevent a document or prompt from expanding access. Use Python 3 from the course root after `python world/generate.py --output world/generated --seed 20261223`. Only synthetic fixtures are used. No live model, identity service, or production system is tested.

Read `cases.json` as [name, keyword arguments, expected result]. Implement `decide` in `starter.py` without reading expected labels. Run your version with Git Bash:

```bash
FDE_EXERCISE=23 python -m unittest discover -s labs/ch23-llm-safety/tests -v
```

Reference and acceptance:

```bash
python solutions/ch23/reference.py
python -m unittest discover -s labs/ch23-llm-safety/tests -v
```

Match `expected-output.txt`, including failure cases. Re-run to reset in-memory state. Compare your reasoning with [the decision record](../../solutions/ch23/decision.md).
