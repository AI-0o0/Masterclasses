import sys, tempfile, unittest
from pathlib import Path
sys.path.insert(0,str(Path(__file__).resolve().parents[1]))
from check import check
ROOT=Path(__file__).resolve().parents[3]
class DiscoveryPacketTests(unittest.TestCase):
    def test_reference_packet_passes(self):
        self.assertEqual(check(ROOT/'solutions/ch01/project'),[])
    def test_missing_assumption_owner_fails(self):
        source=ROOT/'solutions/ch01/project'
        with tempfile.TemporaryDirectory() as d:
            target=Path(d)
            for name in ('discovery-notes.md','stakeholder-map.md','discovery-decision.md'):
                (target/name).write_text((source/name).read_text(encoding='utf-8'),encoding='utf-8')
            assumptions=(source/'assumptions-log.md').read_text(encoding='utf-8')
            assumptions=assumptions.replace('## Owner\n\nFinance sponsor to assign processor export owner; until then, finance process owner is accountable for finding the owner.','## Owner\n\n',1)
            (target/'assumptions-log.md').write_text(assumptions,encoding='utf-8')
            errors=check(target)
        self.assertTrue(any('empty owner' in e for e in errors),errors)
if __name__=='__main__': unittest.main()
