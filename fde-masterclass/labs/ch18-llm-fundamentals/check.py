import json
import sys
from pathlib import Path

def check(folder:Path)->list[str]:
    errors=[]
    decision=(folder/"decision-record.md").read_text(encoding="utf-8").casefold()
    for term in ("deterministic", "no-model", "fallback", "owner"):
        if term not in decision: errors.append(f"decision record missing {term}")
    data=json.loads((folder/"cost-scenario.json").read_text(encoding="utf-8"))
    if data.get("provider_price_claim") is not False: errors.append("scenario must disclaim provider price claim")
    if data.get("assumed_inputs") is None: errors.append("scenario assumptions missing")
    return errors

if __name__=="__main__":
    if len(sys.argv)!=2: raise SystemExit("Usage: python check.py <solution-directory>")
    errors=check(Path(sys.argv[1]))
    if errors: print("LLM fundamentals packet check failed:\n"+"\n".join("- "+e for e in errors)); raise SystemExit(1)
    print("LLM decision packet passed: deterministic baseline, fallback, and assumed inputs explicit")
