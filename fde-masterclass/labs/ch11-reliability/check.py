import json
import sys
from pathlib import Path

REQUIRED={"run_id","client_version","started_utc","ended_utc","http_status_class","retry_attempts","checkpoint_page","validated_row_count","quarantined_count","sanitized_error_code"}
FORBIDDEN={"authorization_header","token","private_key","raw_payload","customer_name"}

def check(folder: Path)->list[str]:
    errors=[]
    runbook=(folder/"runbook.md").read_text(encoding="utf-8").casefold()
    for word in ("401", "503", "quarantine", "checkpoint", "backup", "stop"):
        if word not in runbook: errors.append(f"runbook missing {word}")
    data=json.loads((folder/"support-bundle.json").read_text(encoding="utf-8"))
    fields=set(data.get("fields",[])); excluded=set(data.get("excluded",[]))
    if not REQUIRED.issubset(fields): errors.append("support bundle lacks required allowlist fields")
    if not FORBIDDEN.issubset(excluded): errors.append("support bundle does not exclude all sensitive fields")
    if fields & FORBIDDEN: errors.append("support bundle includes a forbidden field")
    return errors

if __name__=="__main__":
    if len(sys.argv)!=2: raise SystemExit("Usage: python check.py <solution-directory>")
    errors=check(Path(sys.argv[1]))
    if errors: print("Reliability packet check failed:\n"+"\n".join("- "+e for e in errors)); raise SystemExit(1)
    print("Reliability packet check passed: failure branches, checkpoint, and redacted support fields present")
