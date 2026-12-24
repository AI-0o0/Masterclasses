import sys
import tempfile
import unittest
from pathlib import Path

LAB = Path(__file__).resolve().parents[1]
ROOT = Path(__file__).resolve().parents[3]
sys.path.insert(0, str(LAB))
from check import check


class CommunicationPacketTests(unittest.TestCase):
    def test_reference_packet_passes(self):
        self.assertEqual(check(ROOT / "solutions/ch04"), [])

    def test_missing_demo_boundary_is_rejected(self):
        source = ROOT / "solutions/ch04"
        with tempfile.TemporaryDirectory() as tmp:
            target = Path(tmp)
            for name in ("demo-brief.md", "decision-notes.md", "status-update.md"):
                (target / name).write_text((source / name).read_text(encoding="utf-8"), encoding="utf-8")
            demo_path = target / "demo-brief.md"
            demo = demo_path.read_text(encoding="utf-8")
            demo = demo.replace("synthetic", "fixture")
            demo_path.write_text(demo, encoding="utf-8")
            errors = check(target)
        self.assertTrue(any("missing synthetic" in error or "boundary is unclear" in error for error in errors), errors)


if __name__ == "__main__":
    unittest.main()
