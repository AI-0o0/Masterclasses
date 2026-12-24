import json
import sys
from pathlib import Path

def check(folder:Path)->list[str]:
    errors=[]
    policy=json.loads((folder/"retrieval-policy.json").read_text(encoding="utf-8"))
    if policy.get("permission_filter_stage")!="before_context": errors.append("permission filter must precede context construction")
    if policy.get("retrieval_mode")!="lexical_baseline": errors.append("reference retrieval mode must be labeled lexical baseline")
    if not policy.get("citation_required") or not policy.get("abstain_on_stale_or_empty"):
        errors.append("citation and abstention policy missing")
    report=json.loads((folder/"retrieval-report.json").read_text(encoding="utf-8"))
    if not report.get("scope_limit"): errors.append("retrieval report must state its scope limit")
    if report.get("tool_authority_from_documents") is not False: errors.append("documents must not grant tool authority")
    return errors

if __name__=="__main__":
    if len(sys.argv)!=2: raise SystemExit("Usage: python check.py <solution-directory>")
    errors=check(Path(sys.argv[1]))
    if errors: print("RAG packet check failed:\n"+"\n".join("- "+e for e in errors)); raise SystemExit(1)
    print("RAG packet check passed: permissions, freshness, citations, and injection boundary explicit")
