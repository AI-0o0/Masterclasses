"""Chapter 24: Operating LLM Systems. Synthetic, offline demonstration."""
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
LAB = ROOT / "labs/ch24-llm-operations"

def decide(allowed, enabled, key, cached, usage, budget, timeout=False):
    if allowed is not True:
        return "deny"
    if not enabled:
        return "evidence-only"
    if len(key) == 6 and all(key) and key == cached:
        return "cache"
    if timeout or not usage or any(type(x) is not int or x < 0 for x in usage) or sum(usage) >= budget:
        return "evidence-only"
    return "draft-eligible"


if __name__ == "__main__":
    for name, inputs, _ in json.loads((LAB / "cases.json").read_text(encoding="utf8")):
        print(f"{name}: {decide(**inputs)}")
