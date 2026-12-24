import sys
from pathlib import Path

def check(folder:Path)->list[str]:
    errors=[]
    backfill=(folder/"backfill-plan.md").read_text(encoding="utf-8").casefold()
    for term in ("range","owner","rollback","checkpoint","reconcile"):
        if term not in backfill: errors.append(f"backfill plan missing {term}")
    alerts=(folder/"alert-matrix.md").read_text(encoding="utf-8").casefold()
    for term in ("failed run","stale","missing expected run","owner","action"):
        if term not in alerts: errors.append(f"alert matrix missing {term}")
    return errors

if __name__=="__main__":
    if len(sys.argv)!=2: raise SystemExit("Usage: python check.py <solution-directory>")
    errors=check(Path(sys.argv[1]))
    if errors: print("Pipeline packet check failed:\n"+"\n".join("- "+e for e in errors)); raise SystemExit(1)
    print("Pipeline packet check passed: bounded backfill, ownership, and distinct alert paths present")
