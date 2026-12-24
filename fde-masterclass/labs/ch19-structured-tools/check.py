import json
import sys
from pathlib import Path

def check(folder:Path)->list[str]:
    errors=[]
    contract=json.loads((folder/"tool-contract.json").read_text(encoding="utf-8"))
    if contract.get("mode")!="read-only" or not contract.get("argument_schema"):
        errors.append("tool contract must declare read-only mode and argument schema")
    if contract.get("result_limit",0)<=0: errors.append("tool result bound missing")
    decision=(folder/"decision-record.md").read_text(encoding="utf-8").casefold()
    for term in ("approval", "idempotency", "fallback", "audit"):
        if term not in decision: errors.append(f"decision record missing {term}")
    return errors

if __name__=="__main__":
    if len(sys.argv)!=2: raise SystemExit("Usage: python check.py <solution-directory>")
    errors=check(Path(sys.argv[1]))
    if errors: print("Structured tool packet check failed:\n"+"\n".join("- "+e for e in errors)); raise SystemExit(1)
    print("Structured tool packet passed: narrow schema, bounded lookup, approval, and audit present")
