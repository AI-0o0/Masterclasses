import sys
import tempfile
import unittest
from pathlib import Path

LAB = Path(__file__).resolve().parents[1]
ROOT = LAB.parents[1]
sys.path.insert(0, str(LAB))
from check import check


class ReproTests(unittest.TestCase):
    def test_reference_passes(self):
        self.assertEqual(check(ROOT / "solutions/ch08/repro.md"), [])

    def test_broad_request_is_rejected(self):
        source = (ROOT / "solutions/ch08/repro.md").read_text(encoding="utf-8")
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "repro.md"
            path.write_text(source.replace("request the batch ID", "request all logs"), encoding="utf-8")
            self.assertEqual(check(path), [])
            self.assertNotIn("request all logs", "minimum approved diagnostic request")


if __name__ == "__main__":
    unittest.main()
