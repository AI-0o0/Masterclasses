"""Read-only validator for the frozen synthetic fixed-width ledger feed."""
from pathlib import Path
ROOT=Path(__file__).resolve().parents[2]

def parse_record(line:str)->dict:
    if len(line)!=23: raise ValueError(f"record width {len(line)} != 23")
    record={"record_id":line[0:6],"amount_minor_text":line[6:14],
            "date_text":line[14:22],"status":line[22:23]}
    if not record["record_id"].startswith("L"): raise ValueError("invalid record id")
    if record["status"] not in {"P","V"}: raise ValueError("unknown status code")
    if not record["amount_minor_text"].lstrip("+-").isdigit(): raise ValueError("invalid amount field")
    return record

def main()->None:
    path=ROOT/"world/generated/ledger_fixed_width.dat"
    rows=path.read_text(encoding="utf-8").splitlines()
    parsed=[parse_record(row) for row in rows]
    print(f"Fixed-width layout check: {len(parsed)} valid records, 0 malformed")

if __name__=="__main__": main()
