"""Chapter 33: Case Study: Finance Reconciliation Workflow. Synthetic, offline demonstration."""
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
LAB = ROOT / "labs/ch33-finance"

def decide(rows, revision, approval=None, recorded=False):
    payments = {}
    for ref, value, currency in rows:
        if not ref or type(value) is not int or currency != "USD" or payments.setdefault(ref, value) != value:
            return "quarantine"
    if not payments:
        return "missing"
    delta = 999 - sum(payments.values())
    if not delta:
        return "balanced"
    if approval != ["controller", "INV-1003", revision, delta]:
        return "review"
    if recorded:
        return "already-recorded"
    return "simulate:INV-1003:" + revision + ":" + str(delta)


if __name__ == "__main__":
    for name, inputs, _ in json.loads((LAB / "cases.json").read_text(encoding="utf8")):
        print(f"{name}: {decide(**inputs)}")
