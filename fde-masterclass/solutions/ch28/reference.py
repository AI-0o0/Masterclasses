"""Chapter 28: Handover and Operations. Synthetic, offline demonstration."""
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
LAB = ROOT / "labs/ch28-handover"

def decide(primary, deputy, access, independent, snapshot, restored):
    if not primary or not deputy or primary == deputy:
        return "ownership-gap"
    if not access or not independent:
        return "repeat-drill"
    if not snapshot or restored != snapshot:
        return "restore-gap"
    return "handover-review"


if __name__ == "__main__":
    for name, inputs, _ in json.loads((LAB / "cases.json").read_text(encoding="utf8")):
        print(f"{name}: {decide(**inputs)}")
