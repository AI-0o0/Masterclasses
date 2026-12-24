#!/usr/bin/env python3
"""Structural checker for the Chapter 3 scope packet; not a judgment grader."""
from pathlib import Path
import re
import sys


REQUIRED_FILES = ("sow.md", "estimate.md", "decision-log.md")
REQUIRED_SOW_HEADINGS = (
    "Problem statement and evidence", "Goals", "Non-goals", "Deliverables",
    "Assumptions (each with owner and validation plan)",
    "Dependencies and customer responsibilities", "Risks (each with owner and mitigation)",
    "Acceptance criteria (measurable criterion for every goal)",
    "Success metrics and measurement method", "Change control",
    "Security and data boundaries", "Sign-off and decision owners",
)


def headings(text: str) -> set[str]:
    return {re.sub(r"\s+", " ", line[3:].strip()).casefold()
            for line in text.splitlines() if line.startswith("## ")}


def section(text: str, title: str) -> str:
    marker = "## " + title
    return text.split(marker, 1)[1].split("\n## ", 1)[0] if marker in text else ""


def table_rows(text: str) -> list[list[str]]:
    rows = []
    for line in text.splitlines():
        if line.startswith("|") and not re.match(r"^\|\s*:?-{2,}", line):
            rows.append([cell.strip() for cell in line.strip("|").split("|")])
    return rows


def check(folder: Path) -> list[str]:
    errors: list[str] = []
    documents: dict[str, str] = {}
    for name in REQUIRED_FILES:
        path = folder / name
        if not path.is_file():
            errors.append(f"missing file: {name}")
        else:
            documents[name] = path.read_text(encoding="utf-8")

    sow = documents.get("sow.md", "")
    missing = [title for title in REQUIRED_SOW_HEADINGS if title.casefold() not in headings(sow)]
    if missing:
        errors.append("sow.md: missing headings: " + ", ".join(missing))

    goals = section(sow, "Goals")
    criteria = section(sow, "Acceptance criteria (measurable criterion for every goal)")
    if len(re.findall(r"^\s*\d+\.\s+", goals, re.M)) < 2:
        errors.append("sow.md: expected at least two numbered goals")
    if not re.search(r"\b(?:acceptance|criterion|fixture|test|trace|reviewer|owner)\b", criteria, re.I):
        errors.append("sow.md: acceptance criteria must describe observable evidence and ownership")
    if not re.search(r"\b(?:production access|live data|writes|posting)\b", section(sow, "Non-goals"), re.I):
        errors.append("sow.md: non-goals must state the production/write boundary")
    goal_criteria = re.findall(r"^[-*]\s+\*\*Goal\s+\d+:\*\*.+$", criteria, re.M)
    if len(goal_criteria) < 2:
        errors.append("sow.md: acceptance criteria must map to each goal")
    for index, line in enumerate(goal_criteria, 1):
        if not re.search(r"\*\*Acceptance owner:\*\*\s*\S", line, re.I):
            errors.append(f"sow.md: acceptance criterion for goal {index} must name an owner")

    assumptions = section(sow, "Assumptions (each with owner and validation plan)")
    assumption_rows = table_rows(assumptions)
    if len(assumption_rows) < 4:
        errors.append("sow.md: expected at least three assumption rows")
    for index, row in enumerate(assumption_rows[1:], 1):
        if len(row) < 4 or any(not cell for cell in row[:4]):
            errors.append(f"sow.md: assumption row {index} needs owner, validation plan, and consequence")

    if len(table_rows(section(sow, "Risks (each with owner and mitigation)"))) < 3:
        errors.append("sow.md: expected at least two risk rows with owners and mitigations")

    estimate = documents.get("estimate.md", "")
    if not re.search(r"\b(?:low|high)\b.*\bperson-days\b|\bperson-days\b.*\b(?:low|high)\b", estimate, re.I | re.S):
        errors.append("estimate.md: must state a low/high person-day range")
    if not re.search(r"not calendar|calendar duration|elapsed", estimate, re.I):
        errors.append("estimate.md: must distinguish effort from calendar time")
    if not re.search(r"re-estimate|reestimate|trigger", estimate, re.I):
        errors.append("estimate.md: must name re-estimation triggers")

    decision = documents.get("decision-log.md", "")
    for label in ("Decision question", "Input", "Output evidence", "Acceptance owner", "Stop condition", "Fallback/rollback"):
        if label not in decision:
            errors.append(f"decision-log.md: missing field: {label}")
    if not re.search(r"not approved|not yet|open gates", decision, re.I):
        errors.append("decision-log.md: must state an open or unapproved gate")
    return errors


def main() -> int:
    if len(sys.argv) != 2:
        print("Usage: python check.py <packet-directory>")
        return 2
    errors = check(Path(sys.argv[1]))
    if errors:
        print("Scoping packet check failed:")
        for error in errors:
            print("- " + error)
        return 1
    print("Scoping packet check passed: goals, criteria, owners, assumptions, estimate, and decision gate present")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
