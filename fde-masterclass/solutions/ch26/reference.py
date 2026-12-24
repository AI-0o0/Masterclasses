"""Chapter 26: Security and Compliance in Practice. Synthetic, offline demonstration."""
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
LAB = ROOT / "labs/ch26-security-review"

def decide(classified, scope, proof, agreement, closed, cab):
    if not all(x is True for x in (classified, scope, proof)):
        return "evidence-gap"
    if agreement is not True:
        return "legal-review"
    if closed is not True or cab is not True:
        return "hold-change"
    return "ready-for-owner-review"


if __name__ == "__main__":
    for name, inputs, _ in json.loads((LAB / "cases.json").read_text(encoding="utf8")):
        print(f"{name}: {decide(**inputs)}")
