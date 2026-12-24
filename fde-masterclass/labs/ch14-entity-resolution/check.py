import csv
import json
import sys
from pathlib import Path

def check(folder:Path)->list[str]:
    errors=[]
    try:
        with (folder/"mapping.csv").open(encoding="utf-8",newline="") as stream:
            rows=list(csv.DictReader(stream))
    except OSError as exc: return [f"cannot read mapping.csv: {exc}"]
    required={"source_path","target_path","type_unit","transform","null_rule","owner","validation"}
    if not rows or not required.issubset(rows[0]): errors.append("mapping.csv lacks required mapping fields")
    lineage=json.loads((folder/"lineage-example.json").read_text(encoding="utf-8"))
    for key in ("source_record_ids","mapping_version","run_id","output_id"):
        if not lineage.get(key): errors.append(f"lineage example missing {key}")
    metrics=json.loads((folder/"metrics.json").read_text(encoding="utf-8"))
    if len(metrics.get("threshold_results",[]))<2: errors.append("metrics need at least two thresholds")
    if not all(k in metrics for k in ("sample_limit","production_claim")): errors.append("metrics must state sample limits and claim boundary")
    policy=(folder/"resolution-policy.md").read_text(encoding="utf-8").casefold()
    for term in ("false merge","review","owner","not production"):
        if term not in policy: errors.append(f"resolution policy missing {term}")
    return errors

if __name__=="__main__":
    if len(sys.argv)!=2: raise SystemExit("Usage: python check.py <solution-directory>")
    errors=check(Path(sys.argv[1]))
    if errors: print("Mapping packet check failed:\n"+"\n".join("- "+e for e in errors)); raise SystemExit(1)
    print("Mapping packet check passed: typed fields, lineage, metrics, and review policy present")
