import sys
import tempfile
import unittest
from pathlib import Path


LAB = Path(__file__).resolve().parents[1]
ROOT = Path(__file__).resolve().parents[3]
sys.path.insert(0, str(LAB))
from check import check


class ScopingPacketTests(unittest.TestCase):
    def test_reference_packet_passes(self):
        self.assertEqual(check(ROOT / "solutions/ch03/project"), [])

    def test_goal_without_acceptance_owner_is_rejected(self):
        source = ROOT / "solutions/ch03/project"
        with tempfile.TemporaryDirectory() as tmp:
            target = Path(tmp)
            for name in ("sow.md", "estimate.md", "decision-log.md"):
                (target / name).write_text((source / name).read_text(encoding="utf-8"), encoding="utf-8")
            path = target / "sow.md"
            text = path.read_text(encoding="utf-8")
            text = text.replace(
                "**Acceptance owner:** finance reviewer/process owner, to be assigned before any customer-specific sample is considered.",
                "Acceptance owner is unassigned.",
                1,
            )
            path.write_text(text, encoding="utf-8")
            errors = check(target)
        self.assertTrue(any("acceptance criterion for goal 1 must name an owner" in error for error in errors), errors)


if __name__ == "__main__":
    unittest.main()
