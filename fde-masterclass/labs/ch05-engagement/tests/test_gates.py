import json
import subprocess
import sys
import unittest
from pathlib import Path

LAB = Path(__file__).resolve().parents[1]
ROOT = LAB.parents[1]
REFERENCE = ROOT / "solutions/ch05/project/gates.json"
sys.path.insert(0, str(LAB))
from check import validate


class GateTests(unittest.TestCase):
    def test_reference_stdout(self):
        result = subprocess.run([sys.executable, str(LAB / "check.py"), str(REFERENCE)],
                                capture_output=True, text=True, check=True)
        self.assertEqual(result.stdout, (LAB / "expected-output.txt").read_text())

    def test_advance_requires_closed_gates(self):
        record = json.loads(REFERENCE.read_text())
        record["decision"] = "advance"
        self.assertIn("access: cannot advance with an open gate", validate(record))

    def test_owner_cannot_be_blank(self):
        record = json.loads(REFERENCE.read_text())
        record["gates"]["recovery"]["owner"] = " "
        self.assertEqual(validate(record), ["recovery: owner is required"])
