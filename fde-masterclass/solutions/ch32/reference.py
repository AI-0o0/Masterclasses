"""Chapter 32: Case Study: Support Operations RAG. Synthetic, offline demonstration."""
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
LAB = ROOT / "labs/ch32-support-rag"

import runpy

rag = runpy.run_path(str(ROOT / "labs/ch20-rag/retriever.py"))


def decide(query, role):
    hits = rag["retrieve"](query, role)
    for hit in hits:
        if not rag["valid_citations"]([hit["chunk_id"]], hits, role):
            continue
        text = hit["text"]
        if hit["document_id"] == "exception_guide.txt":
            if query.casefold() == "void" and "excluded from active totals" in text:
                return "exclude: " + hit["chunk_id"]
            if query.casefold() == "missing paid_at" and "unknown, not zero" in text:
                return "unknown: " + hit["chunk_id"]
    return "abstain"


if __name__ == "__main__":
    for name, inputs, _ in json.loads((LAB / "cases.json").read_text(encoding="utf8")):
        print(f"{name}: {decide(**inputs)}")
