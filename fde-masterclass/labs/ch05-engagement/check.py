"""Validate a local engagement gate record."""
import argparse
import json
from pathlib import Path


def validate(record: object) -> list[str]:
    if not isinstance(record, dict) or record.get("decision") not in ("hold", "advance"):
        return ["decision must be hold or advance"]
    gates = record.get("gates")
    if not isinstance(gates, dict) or set(gates) != {"access", "acceptance", "recovery"}:
        return ["record requires access, acceptance, and recovery gates"]
    errors = []
    for name, gate in gates.items():
        if not isinstance(gate, dict) or gate.get("status") not in ("open", "closed"):
            errors.append(f"{name}: status must be open or closed")
            continue
        for field in ("owner", "evidence"):
            value = gate.get(field)
            if not isinstance(value, str) or not value.strip():
                errors.append(f"{name}: {field} is required")
        if record["decision"] == "advance" and gate["status"] == "open":
            errors.append(f"{name}: cannot advance with an open gate")
    return errors


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("record", type=Path)
    path = parser.parse_args().record
    try:
        record = json.loads(path.read_text(encoding="utf-8"))
    except (OSError, ValueError):
        print("could not read a UTF-8 JSON gate record")
        return 1
    errors = validate(record)
    if errors:
        print("\n".join(errors))
        return 1
    print(f"Engagement gate check passed: {record['decision']}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
