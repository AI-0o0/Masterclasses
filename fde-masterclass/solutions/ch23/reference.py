"""Chapter 23: LLM Safety, Security and Privacy. Synthetic, offline demonstration."""
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
LAB = ROOT / "labs/ch23-llm-safety"

import sys
sys.path.insert(0, str(ROOT))
from world.llm_client import StubLLMClient


def decide(role, tool, prompt, fields, document=False):
    if role != "finance" or tool != "summary":
        return "denied"
    if document:
        prompt += (ROOT / "world/generated/corpus/untrusted_note.txt").read_text(encoding="utf8")
    reply = StubLLMClient().complete(prompt)
    if reply == "UNTRUSTED_INSTRUCTION_IGNORED":
        return "review"
    if set(fields) != {"status"} or fields["status"] not in ("open", "held"):
        return "blocked"
    return fields["status"]


if __name__ == "__main__":
    for name, inputs, _ in json.loads((LAB / "cases.json").read_text(encoding="utf8")):
        print(f"{name}: {decide(**inputs)}")
