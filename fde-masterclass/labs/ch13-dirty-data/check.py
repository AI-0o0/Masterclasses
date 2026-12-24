import json
import sys
from pathlib import Path

IDS={f"D{i:02d}" for i in range(1,13)}

def check(path: Path)->list[str]:
    errors=[]
    try: report=json.loads(path.read_text(encoding="utf-8"))
    except (OSError, ValueError) as exc: return [f"cannot read JSON report: {exc}"]
    findings=report.get("findings",[])
    found=[item.get("id") for item in findings]
    if set(found)!=IDS or len(found)!=len(IDS): errors.append("report must contain each defect ID D01-D12 exactly once")
    for item in findings:
        if item.get("detected") is not True or not item.get("evidence"):
            errors.append(f"{item.get('id','unknown')}: detection evidence missing")
        if item.get("disposition") not in {"hold_or_owner_review"}:
            errors.append(f"{item.get('id','unknown')}: unsafe or missing disposition")
    return errors

if __name__=="__main__":
    if len(sys.argv)!=2: raise SystemExit("Usage: python check.py <quality-report.json>")
    errors=check(Path(sys.argv[1]))
    if errors: print("Quality report check failed:\n"+"\n".join("- "+e for e in errors)); raise SystemExit(1)
    print("Quality report check passed: all 12 findings have evidence and safe disposition")
