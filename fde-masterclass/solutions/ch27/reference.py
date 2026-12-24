"""Chapter 27: Pilot to Production and Adoption. Synthetic, offline demonstration."""
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
LAB = ROOT / "labs/ch27-pilot"

def decide(eligible, attempted, completed, support=True, rollback=True):
    if not 0 <= completed <= attempted <= eligible:
        return "invalid-counts"
    if not eligible:
        return "no-evidence"
    if not support or not rollback:
        return "pause"
    if not attempted:
        return "observe-access"
    if completed < eligible:
        return "review-friction"
    return "wave-review"


if __name__ == "__main__":
    for name, inputs, _ in json.loads((LAB / "cases.json").read_text(encoding="utf8")):
        print(f"{name}: {decide(**inputs)}")
