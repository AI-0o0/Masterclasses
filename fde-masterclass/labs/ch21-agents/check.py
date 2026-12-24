import json, sys
from pathlib import Path
p=Path(sys.argv[1]); policy=json.loads((p/"run-policy.json").read_text())
assert policy["max_steps"] > 0 and policy["write_requires_exact_approval"] is True
assert policy["idempotency_required"] is True and policy["external_effects"] is False
print("Workflow packet check passed: bounded, approval-gated, idempotent, no external effects")
