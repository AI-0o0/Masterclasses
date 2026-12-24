import sys
import tempfile
import unittest
from pathlib import Path

LAB = Path(__file__).resolve().parents[1]
ROOT = Path(__file__).resolve().parents[3]
sys.path.insert(0, str(LAB))
from check import check


class StakeholderPacketTests(unittest.TestCase):
    def test_reference_packet_passes(self):
        self.assertEqual(check(ROOT / 'solutions/ch02/project'), [])

    def test_missing_decision_owner_is_rejected(self):
        source = ROOT / 'solutions/ch02/project'
        with tempfile.TemporaryDirectory() as tmp:
            target = Path(tmp)
            for name in ('stakeholder-map.md', 'status-update.md'):
                (target / name).write_text((source / name).read_text(encoding='utf-8'), encoding='utf-8')
            status_path = target / 'status-update.md'
            status = status_path.read_text(encoding='utf-8')
            status = status.replace('| Finance director (sponsor) |', '|  |', 1)
            status_path.write_text(status, encoding='utf-8')
            errors = check(target)
        self.assertTrue(any('decision row' in error or 'owner' in error for error in errors), errors)


if __name__ == '__main__':
    unittest.main()
