"""Chapter 34: Capstone: Northwind Engagement. Synthetic, offline demonstration."""
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
LAB = ROOT / "labs/ch34-northwind"

import runpy

engine = runpy.run_path(str(ROOT / "capstone/northwind-engagement/reconcile.py"))


def decide(fault):
    return engine["decide"](fault)


if __name__ == "__main__":
    for name, inputs, _ in json.loads((LAB / "cases.json").read_text(encoding="utf8")):
        print(f"{name}: {decide(**inputs)}")
