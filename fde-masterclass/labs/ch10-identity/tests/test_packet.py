import sys
import tempfile
import unittest
from pathlib import Path
LAB=Path(__file__).resolve().parents[1]; ROOT=LAB.parents[1]
sys.path.insert(0,str(LAB)); from check import check

class IdentityTests(unittest.TestCase):
    def test_reference(self): self.assertEqual(check(ROOT/"solutions/ch10"),[])
    def test_bearer_value_rejected(self):
        source=ROOT/"solutions/ch10"
        with tempfile.TemporaryDirectory() as tmp:
            target=Path(tmp)
            for name in ("access-request.md","identity-matrix.md","rotation-plan.md"):
                (target/name).write_text((source/name).read_text(encoding="utf-8"),encoding="utf-8")
            p=target/"access-request.md"; p.write_text(p.read_text()+"\nBearer synthetic-secret-value\n")
            self.assertTrue(any("credential-like" in e for e in check(target)))

if __name__=='__main__': unittest.main()
