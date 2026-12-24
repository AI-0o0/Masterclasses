"""Read-only quality and reconciliation checks over the synthetic SQLite fixture."""
import json
import sqlite3
from pathlib import Path
ROOT=Path(__file__).resolve().parents[2]

def evaluate(database:Path)->dict:
    if not database.is_file(): raise FileNotFoundError(database)
    con=sqlite3.connect(f"file:{database}?mode=ro",uri=True)
    try:
        invoice_count,active_count=con.execute("SELECT COUNT(*),SUM(deleted_at IS NULL) FROM billing_invoice").fetchone()
        payment_count=con.execute("SELECT COUNT(*) FROM payment_record").fetchone()[0]
        orphans=con.execute("""SELECT p.payment_ref,p.invoice_no,p.settled_minor,p.currency
          FROM payment_record p LEFT JOIN billing_invoice i USING(invoice_no) WHERE i.invoice_no IS NULL""").fetchall()
        splits=con.execute("""SELECT i.invoice_no,COUNT(*),SUM(p.settled_minor),i.gross_minor
          FROM billing_invoice i JOIN payment_record p USING(invoice_no) WHERE p.status='settled'
          GROUP BY i.invoice_no HAVING COUNT(*)>1""").fetchall()
        component=con.execute("""SELECT i.invoice_no,i.gross_minor,p.settled_minor,i.gross_minor-p.settled_minor
          FROM billing_invoice i JOIN payment_record p USING(invoice_no) WHERE p.payment_ref='PAY-02'""").fetchone()
        totals=con.execute("SELECT currency,SUM(settled_minor) FROM payment_record WHERE status='settled' GROUP BY currency ORDER BY currency").fetchall()
    finally: con.close()
    findings=[]
    if orphans:
        for ref,invoice,amount,currency in orphans:
            findings.append({"id":ref,"kind":"orphan_payment","amount_minor":amount,"currency":currency,"reason":f"invoice {invoice} absent","disposition":"owner_review"})
    for invoice,count,total,gross in splits:
        findings.append({"id":invoice,"kind":"split_payment","payment_count":count,"settled_minor":total,"invoice_minor":gross,"disposition":"reconcile_as_group"})
    if component and component[3] != 0:
        findings.append({"id":"PAY-02","kind":"component_gap","gap_minor":component[3],"disposition":"owner_review; no adjustment"})
    return {"schema_version":1,"invoice_count":invoice_count,"active_invoice_count":active_count,
            "payment_count":payment_count,"payment_totals_by_currency":[{"currency":c,"amount_minor":v} for c,v in totals],
            "findings":findings,"complete":False,"adjustments_applied":0}

def main()->None:
    result=evaluate(ROOT/"world/generated/ledgerly.sqlite")
    print(f"Quality checks: invoices={result['invoice_count']} active={result['active_invoice_count']} payments={result['payment_count']}")
    print(f"Findings: orphan={sum(f['kind']=='orphan_payment' for f in result['findings'])} split={sum(f['kind']=='split_payment' for f in result['findings'])} component_gap={sum(f['kind']=='component_gap' for f in result['findings'])}")
    print(f"Disposition: owner_review; adjustments_applied={result['adjustments_applied']}")

if __name__=="__main__": main()
