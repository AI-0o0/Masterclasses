import sqlite3
import tempfile
from pathlib import Path
import sys

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "world"))
from generate import generate


def main():
    with tempfile.TemporaryDirectory() as tmp:
        out = Path(tmp)
        generate(out)
        db = out / "ledgerly.sqlite"
        con = sqlite3.connect(f"file:{db}?mode=ro", uri=True)
        try:
            active = con.execute("SELECT COUNT(*) FROM billing_invoice WHERE deleted_at IS NULL").fetchone()[0]
            split = con.execute("SELECT SUM(settled_minor) FROM payment_record WHERE invoice_no='INV-1003'").fetchone()[0]
            orphan = con.execute("SELECT COUNT(*) FROM payment_record p LEFT JOIN billing_invoice i ON i.invoice_no=p.invoice_no WHERE i.invoice_no IS NULL").fetchone()[0]
            plan = " ".join(row[3] for row in con.execute("EXPLAIN QUERY PLAN SELECT * FROM payment_record WHERE invoice_no='INV-1003'"))
        finally:
            con.close()
    if (active, split, orphan) != (3, 999, 1) or "idx_payment_invoice" not in plan:
        print("SQL profile check failed")
        return 1
    print("SQL profile check passed: active rows, split payment, orphan, and index plan present")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
