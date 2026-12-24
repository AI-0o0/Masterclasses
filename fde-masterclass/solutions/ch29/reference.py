"""Chapter 29: Postmortems, Retrospectives and Product Feedback. Synthetic, offline demonstration."""
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
LAB = ROOT / "labs/ch29-retrospective"

def decide(reconciled, owner, drill, contexts, invariant):
    if not reconciled:
        return "recovery-open"
    if not owner or not owner.strip() or drill is not True:
        return "action-open"
    if len(set(contexts)) > 1 and invariant:
        return "product-review"
    return "owned-adapter"


if __name__ == "__main__":
    for name, inputs, _ in json.loads((LAB / "cases.json").read_text(encoding="utf8")):
        print(f"{name}: {decide(**inputs)}")
