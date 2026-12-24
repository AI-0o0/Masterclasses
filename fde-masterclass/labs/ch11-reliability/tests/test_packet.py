import sys
import tempfile
import unittest
from pathlib import Path
LAB=Path(__file__).resolve().parents[1]; ROOT=LAB.parents[1]
sys.path.insert(0,str(LAB)); from check import check

class ReliabilityTests(unittest.TestCase):
    def test_reference(self): self.assertEqual(check(ROOT/"solutions/ch11"),[])
    def test_token_field_is_rejected(self):
        source=ROOT/"solutions/ch11"
        with tempfile.TemporaryDirectory() as tmp:
            target=Path(tmp)
            for name in ("runbook.md","support-bundle.json"):
                (target/name).write_text((source/name).read_text(encoding="utf-8"),encoding="utf-8")
            p=target/"support-bundle.json"; d=p.read_text(); d=d.replace('"fields":[','"fields":["token",'); p.write_text(d)
            self.assertTrue(any("forbidden field" in e for e in check(target)))

if __name__=='__main__': unittest.main()
