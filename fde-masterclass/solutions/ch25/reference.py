"""Chapter 25: Setting Expectations and Acceptance for AI Work. Synthetic, offline demonstration."""
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
LAB = ROOT / "labs/ch25-ai-acceptance"

def decide(slices, minimum, threshold, severe=False):
    if severe is not False:
        return "contain"
    if not slices or minimum < 1 or not 0 <= threshold <= 1:
        return "hold"
    for correct, eligible in slices:
        if eligible < minimum or not 0 <= correct <= eligible or correct / eligible < threshold:
            return "hold"
    return "pilot-review"


if __name__ == "__main__":
    for name, inputs, _ in json.loads((LAB / "cases.json").read_text(encoding="utf8")):
        print(f"{name}: {decide(**inputs)}")
