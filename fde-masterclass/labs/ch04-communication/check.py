#!/usr/bin/env python3
"""Structural checks for the Chapter 4 communication packet."""
from pathlib import Path
import re
import sys


FILES = ("demo-brief.md", "decision-notes.md", "status-update.md")


def check(folder: Path) -> list[str]:
    errors = []
    texts = {}
    for name in FILES:
        path = folder / name
        if not path.is_file():
            errors.append(f"missing file: {name}")
        else:
            texts[name] = path.read_text(encoding="utf-8")
    demo = texts.get("demo-brief.md", "").casefold()
    for field in ("audience", "decision question", "synthetic", "limitations", "requested response"):
        if field not in demo:
            errors.append(f"demo-brief.md: missing {field}")
    if not re.search(r"no customer data|generated synthetic|synthetic fixture", demo):
        errors.append("demo-brief.md: data/environment boundary is unclear")

    notes = texts.get("decision-notes.md", "").casefold()
    for field in ("## decision", "## actions", "## open question", "owner", "due date"):
        if field not in notes:
            errors.append(f"decision-notes.md: missing {field}")
    status = texts.get("status-update.md", "").casefold()
    for field in ("executive summary", "evidence", "decisions needed", "owner", "due", "risk", "safe work"):
        if field not in status:
            errors.append(f"status-update.md: missing {field}")
    if not any(phrase in status for phrase in ("not approved", "not been granted", "not assigned")):
        errors.append("status-update.md: must keep approval status explicit")
    return errors


def main() -> int:
    if len(sys.argv) != 2:
        print("Usage: python check.py <packet-directory>")
        return 2
    errors = check(Path(sys.argv[1]))
    if errors:
        print("Communication packet check failed:")
        for error in errors:
            print("- " + error)
        return 1
    print("Communication packet check passed: demo boundary, decisions, owners, and status actions present")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
