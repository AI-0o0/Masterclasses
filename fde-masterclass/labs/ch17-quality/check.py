import json
import sys
from pathlib import Path

def check(folder:Path)->list[str]:
    errors=[]
    try: report=json.loads((folder/"reconciliation-report.json").read_text(encoding="utf-8"))
    except (OSError,ValueError) as exc: return [f"cannot read reconciliation report: {exc}"]
    kinds={f.get("kind") for f in report.get("findings",[])}
    for kind in ("orphan_payment","split_payment","component_gap"):
        if kind not in kinds: errors.append(f"report missing {kind}")
    if report.get("adjustments_applied")!=0: errors.append("reference must not apply unapproved adjustments")
    if report.get("complete") is not False: errors.append("unresolved reference report must not claim completion")
    if not report.get("payment_totals_by_currency"): errors.append("currency-specific totals missing")
    return errors

if __name__=="__main__":
    if len(sys.argv)!=2: raise SystemExit("Usage: python check.py <solution-directory>")
    errors=check(Path(sys.argv[1]))
    if errors: print("Quality report check failed:\n"+"\n".join("- "+e for e in errors)); raise SystemExit(1)
    print("Quality report check passed: currency controls and unresolved exceptions visible")
