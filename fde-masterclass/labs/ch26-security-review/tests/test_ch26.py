import copy
import json
import os
from pathlib import Path
import runpy
import subprocess
import sys
import unittest

LAB = Path(__file__).resolve().parents[1]
REFERENCE = LAB.parents[1] / "solutions/ch26/reference.py"
target = LAB / "starter.py" if os.getenv("FDE_EXERCISE") == "26" else REFERENCE
decide = runpy.run_path(str(target))["decide"]
cases = json.loads((LAB / "cases.json").read_text(encoding="utf8"))


class Chapter26Tests(unittest.TestCase):
    def test_reference_output(self):
        result = subprocess.run([sys.executable, str(REFERENCE)], check=True, capture_output=True, text=True)
        self.assertEqual(result.stdout, (LAB / "expected-output.txt").read_text(encoding="utf8"))

    def test_replay_preserves_inputs(self):
        original = copy.deepcopy(cases)
        for name, inputs, expected in cases:
            with self.subTest(name=name):
                self.assertEqual(decide(**inputs), expected)
                self.assertEqual(decide(**inputs), expected)
        self.assertEqual(original, cases)

    def test_distinct_outcomes(self):
        self.assertEqual(len(cases), len({row[0] for row in cases}))
        self.assertGreater(len({decide(**row[1]) for row in cases}), 1)
