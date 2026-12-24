"""Northwind read-only comparison and local human review simulation."""
from collections import defaultdict
from pathlib import Path
import hashlib
import json
import sqlite3
import sys

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT))
from world.llm_client import StubLLMClient

WORLD = ROOT / 'world/generated'
MAPPING = Path(__file__).with_name('mapping.json')


def compare(world=WORLD, mapping=MAPPING):
    crosswalk = json.loads(mapping.read_text(encoding='utf8'))
    source = (world / 'ledgerly.sqlite').resolve().as_uri() + '?mode=ro'
    db = sqlite3.connect(source, uri=True)
    try:
        db.execute('BEGIN')
        active = {(ref, currency): gross for ref, currency, gross in db.execute(
            'SELECT invoice_no,currency,gross_minor FROM billing_invoice WHERE deleted_at IS NULL')}
        payments = defaultdict(list)
        issues = []
        for pid, ref, currency, value in db.execute(
                "SELECT payment_ref,invoice_no,currency,settled_minor FROM payment_record WHERE status='settled' ORDER BY payment_ref"):
            key = ref, currency
            if key not in active:
                issues.append('unmatched:' + pid)
            else:
                payments[key].append((pid, value))
    finally:
        db.close()
    ledger = {}
    seen = set()
    lines = (world / 'ledger_fixed_width.dat').read_text(encoding='ascii').splitlines()
    if not lines or not active:
        raise ValueError('missing batch')
    for line in lines:
        if len(line) != 23 or line[22] not in 'PV' or line[6] not in '+-' or not line[7:22].isdigit():
            raise ValueError('layout')
        lid = line[:6]
        if lid in seen:
            raise ValueError('duplicate ledger ID')
        seen.add(lid)
        if line[22] == 'V':
            continue
        if lid not in crosswalk:
            issues.append('unmapped:' + lid)
            continue
        key = tuple(crosswalk[lid])
        if key not in active or key in ledger:
            raise ValueError('ambiguous ledger mapping')
        ledger[key] = (lid, int(line[6:14]))
    rows = []
    for key, gross in sorted(active.items()):
        lid, posted = ledger.get(key, (None, None))
        settled = sum(amount for _, amount in payments[key])
        state = 'missing-ledger' if lid is None else 'balanced' if gross == settled == posted else 'difference'
        rows.append(dict(invoice=key[0], currency=key[1], gross=gross, settled=settled,
                         components=payments[key], ledger=lid, posted=posted, state=state))
    return {'rows': rows, 'issues': sorted(issues)}


def revision(report):
    return hashlib.sha256(json.dumps(report, sort_keys=True).encode()).hexdigest()


def proposal(report, invoice, requester):
    if not requester or not any(row['invoice'] == invoice and row['state'] != 'balanced' for row in report['rows']):
        raise ValueError('no reviewable exception')
    return (invoice, revision(report), 'mark-reviewed', requester)


def review(db, current, requested, approved, identity, *, interrupt=False):
    """identity is supplied by a simulated trusted SSO adapter; no money moves."""
    user, role = identity
    if role != 'controller' or not user or user == requested[3] or approved != requested:
        return 'denied'
    if requested != proposal(current, requested[0], requested[3]):
        return 'stale'
    with db:
        db.execute('''CREATE TABLE IF NOT EXISTS audit (
            invoice TEXT, revision TEXT, action TEXT, requester TEXT, reviewer TEXT,
            PRIMARY KEY(invoice,revision,action))''')
        result = db.execute('INSERT INTO audit VALUES (?,?,?,?,?) ON CONFLICT DO NOTHING', (*requested, user))
        if interrupt:
            raise RuntimeError('interrupted before commit')
        return 'recorded' if result.rowcount else 'duplicate'


def decide(fault):
    report = compare()
    if fault == 'baseline':
        return ','.join(row['state'] for row in report['rows']) + ';' + ','.join(report['issues'])
    request = proposal(report, 'INV-1001', 'operator')
    if fault == 'advisory':
        return json.loads(StubLLMClient().complete('review', purpose='approval'))['action']
    if fault not in {'changed', 'denied', 'replay', 'approved'}:
        raise ValueError('unrecognized drill')
    if fault == 'changed':
        report['rows'][0]['posted'] += 1
    db = sqlite3.connect(':memory:')
    try:
        args = (db, report, request, request if fault != 'denied' else None, ('reviewer', 'controller'))
        outcome = review(*args)
        return review(*args) if fault == 'replay' else outcome
    finally:
        db.close()
