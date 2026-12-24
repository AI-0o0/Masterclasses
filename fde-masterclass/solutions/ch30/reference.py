"""Chapter 30: Case Study: Logistics Data Unification. Synthetic, offline demonstration."""
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
LAB = ROOT / "labs/ch30-logistics"

def decide(dispatch, scans, register, role="reader", method="GET"):
    if role != "reader":
        return "403 denied"
    if method != "GET":
        return "405 read-only"
    known = {code.strip().upper() for code in dispatch}
    if not known or "" in known or not scans:
        return "409 incomplete"
    lookup = {}
    for alias, raw in register:
        code = raw.strip().upper()
        if lookup.setdefault(alias, code) != code or code not in known:
            return "409 alias"
    events = {}
    for event, alias in scans:
        if not event or alias not in lookup or events.setdefault(event, alias) != alias:
            return "409 scan"
    return f"200 delivered={len({lookup[a] for a in events.values()})}"


if __name__ == "__main__":
    for name, inputs, _ in json.loads((LAB / "cases.json").read_text(encoding="utf8")):
        print(f"{name}: {decide(**inputs)}")
