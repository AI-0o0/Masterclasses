import json
import sqlite3
import tempfile
import unittest
from pathlib import Path
from shutil import copyfile
from reconcile import WORLD, MAPPING, compare, decide, proposal, review, revision


class Acceptance(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory(dir=Path(__file__).parent)
        self.addCleanup(tmp.cleanup)
        self.folder = Path(tmp.name)
        for name in ('ledgerly.sqlite', 'ledger_fixed_width.dat'):
            copyfile(WORLD / name, self.folder / name)
        self.path = self.folder / 'ledger_fixed_width.dat'
        self.report = compare(self.folder)
        self.request = proposal(self.report, 'INV-1001', 'operator')
        self.db = sqlite3.connect(self.folder / 'decisions.sqlite')
        self.addCleanup(self.db.close)

    def test_finance_controls(self):
        a, b, c = self.report['rows']
        self.assertEqual((a['currency'], a['gross'], a['settled'], a['posted']), ('EUR',125050,125050,1250))
        self.assertEqual((b['gross'], b['posted'], b['state']), (0,None,'missing-ledger'))
        self.assertEqual((len(c['components']), c['settled'], c['state']), (2,999,'balanced'))
        self.assertEqual(self.report['issues'], ['unmatched:PAY-04'])
        self.assertEqual(revision(self.report), revision(compare(self.folder)))

    def test_incomplete_or_conflicting_ledger(self):
        original = self.path.read_text()
        for broken in ('', original[:-4], original + original):
            self.path.write_text(broken)
            with self.assertRaises(ValueError):
                compare(self.folder)

    def test_missing_crosswalk(self):
        p = self.folder / 'map.json'
        p.write_text('{}')
        self.assertIn('unmapped:L00003',compare(self.folder,p)['issues'])

    def test_no_model_or_self_approval(self):
        for identity, consent in [(('operator','controller'),self.request), (('viewer','reader'),self.request),
                                  (('lead','controller'),decide('advisory')), (('lead','controller'),None)]:
            self.assertEqual(review(self.db,self.report,self.request,consent,identity),'denied')

    def test_stale_approval(self):
        self.path.write_text(self.path.read_text().replace('+0001250','+0001251'))
        self.assertEqual(review(self.db,compare(self.folder),self.request,self.request,('lead','controller')),'stale')

    def test_atomic_recovery_and_restart(self):
        args = (self.report,self.request,self.request,('lead','controller'))
        with self.assertRaises(RuntimeError):
            review(self.db,*args,interrupt=True)
        self.assertEqual(self.db.execute('select count(*) from audit').fetchone()[0],0)
        self.assertEqual(review(self.db,*args),'recorded')
        self.db.close()
        reopened = sqlite3.connect(self.folder / 'decisions.sqlite')
        self.addCleanup(reopened.close)
        self.assertEqual(review(reopened,*args),'duplicate')
        self.assertEqual(reopened.execute('select requester,reviewer from audit').fetchall(),[('operator','lead')])

    def test_sources_unchanged(self):
        for p in (self.path, self.folder/'ledgerly.sqlite'):
            self.assertEqual(p.read_bytes(), (WORLD/p.name).read_bytes())


if __name__ == '__main__':
    unittest.main(verbosity=2)
