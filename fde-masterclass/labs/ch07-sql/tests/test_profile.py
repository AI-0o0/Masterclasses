import subprocess
import sys
import unittest
from pathlib import Path

LAB = Path(__file__).resolve().parents[1]


class SQLProfileTests(unittest.TestCase):
    def test_reference_check(self):
        result = subprocess.run([sys.executable, str(LAB / "check.py")], capture_output=True, text=True, check=True)
        self.assertIn("SQL profile check passed", result.stdout)


if __name__ == "__main__":
    unittest.main()
