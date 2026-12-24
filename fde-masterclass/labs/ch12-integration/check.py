import sys
from pathlib import Path

REQUIRED={"protocol-decision.md","environment-readiness.md","receiver.py","expected-output.txt"}

def check(folder: Path)->list[str]:
    errors=[]
    for name in REQUIRED:
        if not (folder/name).is_file(): errors.append(f"missing {name}")
    decision=(folder/"protocol-decision.md").read_text(encoding="utf-8").casefold() if (folder/"protocol-decision.md").is_file() else ""
    for term in ("rest", "graphql", "soap", "webhook", "sftp", "queue", "cdc", "assumption", "owner"):
        if term not in decision: errors.append(f"protocol decision missing {term}")
    ready=(folder/"environment-readiness.md").read_text(encoding="utf-8").casefold() if (folder/"environment-readiness.md").is_file() else ""
    for term in ("sandbox", "production", "approval", "unknown"):
        if term not in ready: errors.append(f"environment readiness missing {term}")
    return errors

if __name__=="__main__":
    if len(sys.argv)!=2: raise SystemExit("Usage: python check.py <solution-directory>")
    errors=check(Path(sys.argv[1]))
    if errors: print("Integration packet check failed:\n"+"\n".join("- "+e for e in errors)); raise SystemExit(1)
    print("Integration packet check passed: choices, evidence gaps, and approval boundaries present")
