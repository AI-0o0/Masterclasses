import importlib.util
import subprocess
import sys
import unittest
from pathlib import Path
LAB=Path(__file__).resolve().parents[1]
spec=importlib.util.spec_from_file_location("legacy_layout",LAB/"layout_check.py")
module=importlib.util.module_from_spec(spec); spec.loader.exec_module(module)

class LayoutTests(unittest.TestCase):
    def test_valid_fixture_records(self):
        lines=(LAB.parents[1]/"world/generated/ledger_fixed_width.dat").read_text().splitlines()
        self.assertEqual(len([module.parse_record(x) for x in lines]),3)
    def test_wrong_width_rejected(self):
        with self.assertRaises(ValueError): module.parse_record("short")
    def test_unknown_status_rejected(self):
        with self.assertRaises(ValueError): module.parse_record("L00001+000125020261025X")
    def test_cli_output(self):
        result=subprocess.run([sys.executable,str(LAB/"layout_check.py")],check=True,capture_output=True,text=True)
        self.assertEqual(result.stdout,(LAB/"expected-output.txt").read_text())

if __name__=="__main__": unittest.main()
