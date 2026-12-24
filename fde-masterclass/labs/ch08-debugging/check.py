import re
import sys
from pathlib import Path


FIELDS = ("symptom", "observed facts", "safe reproduction", "hypotheses", "diagnostic request", "containment", "verification", "handover")


def check(path: Path) -> list[str]:
    text = path.read_text(encoding="utf-8").casefold()
    errors = [f"missing {field}" for field in FIELDS if field not in text]
    for phrase in ("no customer data", "redact", "retention", "owner", "stop"):
        if phrase not in text:
            errors.append(f"missing safety field: {phrase}")
    if not re.search(r"unconfirmed|hypothes", text):
        errors.append("hypothesis confidence is missing")
    return errors


def main() -> int:
    if len(sys.argv) != 2:
        print("Usage: python check.py <repro.md>")
        return 2
    errors = check(Path(sys.argv[1]))
    if errors:
        print("Debugging packet check failed:\n" + "\n".join("- " + e for e in errors))
        return 1
    print("Debugging packet check passed: reproduction, evidence, safety, recovery, and handover present")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
