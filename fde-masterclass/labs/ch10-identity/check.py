import sys
from pathlib import Path

FILES = ("access-request.md", "identity-matrix.md", "rotation-plan.md")


def check(folder: Path) -> list[str]:
    errors=[]; text={}
    for name in FILES:
        path=folder/name
        if not path.is_file(): errors.append(f"missing {name}")
        else: text[name]=path.read_text(encoding="utf-8").casefold()
    request=text.get("access-request.md", "")
    for field in ("purpose", "resource", "read only", "duration", "approval", "revocation"):
        if field not in request: errors.append(f"access request missing {field}")
    matrix=text.get("identity-matrix.md", "")
    if "human reviewer" not in matrix or "workload" not in matrix: errors.append("human and workload identities must be separated")
    if "does not imply" not in matrix: errors.append("identity matrix must state approval is not implied")
    rotation=text.get("rotation-plan.md", "")
    for field in ("owner", "expiry", "validate", "revoke", "stop"):
        if field not in rotation: errors.append(f"rotation plan missing {field}")
    for name, content in text.items():
        if "training-token" in content or "bearer " in content: errors.append(f"{name}: credential-like value must not appear")
    return errors


if __name__ == "__main__":
    if len(sys.argv)!=2: raise SystemExit("Usage: python check.py <packet-directory>")
    errors=check(Path(sys.argv[1]))
    if errors: print("Identity packet check failed:\n"+"\n".join("- "+e for e in errors)); raise SystemExit(1)
    print("Identity packet check passed: scope, owners, lifecycle, and secret hygiene present")
