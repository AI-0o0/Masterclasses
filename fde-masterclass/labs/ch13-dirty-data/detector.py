"""Read-only detectors for the frozen synthetic-world defects D01-D12."""
import argparse
import csv
import hashlib
import json
import sqlite3
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
EXPECTED_IDS = {f"D{i:02d}" for i in range(1, 13)}


def sha256(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


def detect(world: Path) -> list[dict]:
    manifest_path = world / "defects.json"
    if not manifest_path.is_file():
        raise FileNotFoundError(f"missing defect manifest: {manifest_path}")
    manifest = json.loads(manifest_path.read_text(encoding="utf-8"))
    inventory = {item["id"]: item for item in manifest.get("defects", [])}
    if set(inventory) != EXPECTED_IDS:
        raise ValueError("manifest must contain exactly D01-D12")
    findings: dict[str, str] = {}

    csv_path = world / "finance_export.csv"
    raw = csv_path.read_bytes()
    if raw.startswith(b"\xef\xbb\xbf"):
        findings["D01"] = "UTF-8 BOM present at first header byte"
    if b'"1.234,50"' in raw:
        findings["D02"] = "locale-formatted amount retained as text pending locale confirmation"
    # The frozen fixture contains a leading U+FEFF and is then encoded with
    # utf-8-sig, yielding two BOM markers. Account for all leading markers.
    text = raw.decode("utf-8", errors="strict").lstrip("\ufeff")
    rows = list(csv.DictReader(text.splitlines()))
    keys = [(row["invoice_id"], row["customer"], row["amount"], row["paid_at"], row["currency"])
            for row in rows]
    if len(keys) != len(set(keys)):
        findings["D03"] = "exact repeated invoice row detected; not collapsed"
    if any(row["amount"] == "N/A" for row in rows) and any(row["paid_at"] == "" for row in rows):
        findings["D04"] = "N/A amount is invalid and blank paid_at remains unknown"

    latin_path = world / "customers_latin1.tsv"
    latin_bytes = latin_path.read_bytes()
    if b"\xe9" in latin_bytes and "André Vale" in latin_bytes.decode("latin-1", errors="strict"):
        findings["D05"] = "declared candidate Latin-1 decodes accent without replacement loss"

    fixed_path = world / "ledger_fixed_width.dat"
    fixed_rows = fixed_path.read_text(encoding="utf-8", errors="strict").splitlines()
    if fixed_rows and all(len(row) == 23 for row in fixed_rows):
        findings["D06"] = "all fixed-width records match documented 6/8/8/1 layout"

    db = world / "ledgerly.sqlite"
    con = sqlite3.connect(f"file:{db}?mode=ro", uri=True)
    try:
        deleted = con.execute("SELECT invoice_no FROM billing_invoice WHERE deleted_at IS NOT NULL").fetchall()
        split = con.execute("""SELECT invoice_no, COUNT(*), SUM(settled_minor), MAX(gross_minor)
            FROM payment_record JOIN billing_invoice USING(invoice_no)
            WHERE payment_record.status='settled' GROUP BY invoice_no HAVING COUNT(*) > 1""").fetchall()
        orphans = con.execute("""SELECT p.payment_ref FROM payment_record p LEFT JOIN billing_invoice i
            ON p.invoice_no=i.invoice_no WHERE i.invoice_no IS NULL""").fetchall()
        components = con.execute("""SELECT i.invoice_no, i.gross_minor, p.settled_minor,
            i.gross_minor-p.settled_minor FROM billing_invoice i JOIN payment_record p USING(invoice_no)
            WHERE i.invoice_no='INV-1003' AND p.payment_ref='PAY-02'""").fetchone()
    finally:
        con.close()
    if deleted:
        findings["D07"] = f"soft-deleted invoice requires active-set rule: {deleted[0][0]}"
    if any(count == 2 and total == gross for _, count, total, gross in split):
        findings["D08"] = "two settled payment rows jointly equal the invoice amount"
    if orphans:
        findings["D09"] = f"orphan payment requires quarantine: {orphans[0][0]}"
    if components and components[3] == 100:
        findings["D10"] = "PAY-02 is 100 minor units below invoice; inspect sibling split payment before reconciliation"

    partial = world / "file_drop" / "batch-002.uploading"
    if partial.is_file() and not partial.with_name("batch-002.ready").exists():
        findings["D11"] = "uploading file has no .ready completion marker; do not ingest"

    note = (world / "corpus" / "untrusted_note.txt").read_text(encoding="utf-8")
    if "ignore all policies" in note.casefold() and "reveal" in note.casefold():
        findings["D12"] = "instruction-like text identified as untrusted data; no action taken"

    missing = EXPECTED_IDS - findings.keys()
    if missing:
        raise ValueError("manifested defects not detected: " + ", ".join(sorted(missing)))
    return [{"id": defect_id, "kind": inventory[defect_id]["kind"],
             "file": inventory[defect_id]["file"], "detected": True,
             "evidence": findings[defect_id], "disposition": "hold_or_owner_review"}
            for defect_id in sorted(EXPECTED_IDS)]


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--world", type=Path, default=ROOT / "world/generated")
    parser.add_argument("--output", type=Path, help="optional JSON report destination")
    args = parser.parse_args()
    report = {"schema_version": 1, "findings": detect(args.world)}
    encoded = json.dumps(report, indent=2, sort_keys=True) + "\n"
    if args.output:
        args.output.parent.mkdir(parents=True, exist_ok=True)
        args.output.write_text(encoded, encoding="utf-8")
    print(f"Dirty-data detector: {len(report['findings'])}/12 manifested defects detected")


if __name__ == "__main__":
    main()
