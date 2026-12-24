"""Chapter 35: Career and Interview Playbook. Synthetic, offline demonstration."""
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
LAB = ROOT / "labs/ch35-career"

def decide(pages, limit=5):
    cursor = "start"
    seen = set()
    rows = {}
    for _ in range(limit):
        if cursor in seen:
            return "cursor-cycle"
        seen.add(cursor)
        page = pages.get(cursor)
        if page is None:
            return "unavailable"
        if not isinstance(page, dict) or set(page) != {"rows", "next"} or not isinstance(page["rows"], list):
            return "invalid-page"
        for row in page["rows"]:
            if not isinstance(row, list) or len(row) != 2:
                return "invalid-row"
            key, value = row
            if not isinstance(key, str) or not key.strip() or type(value) is not int:
                return "invalid-row"
            if rows.setdefault(key, value) != value:
                return "conflict"
        cursor = page["next"]
        if cursor is None:
            return f"complete={len(rows)}"
        if not isinstance(cursor, str) or not cursor:
            return "invalid-page"
    return "budget-exhausted"


if __name__ == "__main__":
    for name, inputs, _ in json.loads((LAB / "cases.json").read_text(encoding="utf8")):
        print(f"{name}: {decide(**inputs)}")
