import sys
from pathlib import Path

def check(folder:Path)->list[str]:
    errors=[]
    interface=(folder/"interface-review.md").read_text(encoding="utf-8").casefold()
    for term in ("supported", "direct database", "owner", "sandbox", "production", "approval"):
        if term not in interface: errors.append(f"interface review missing {term}")
    plan=(folder/"change-plan.md").read_text(encoding="utf-8").casefold()
    for term in ("rollback", "replay", "operator", "stop"):
        if term not in plan: errors.append(f"change plan missing {term}")
    return errors

if __name__=="__main__":
    if len(sys.argv)!=2: raise SystemExit("Usage: python check.py <solution-directory>")
    errors=check(Path(sys.argv[1]))
    if errors: print("Legacy packet check failed:\n"+"\n".join("- "+e for e in errors)); raise SystemExit(1)
    print("Legacy interface packet check passed: supported surface, owners, and change boundaries present")
