import importlib.util
import subprocess
import sys
import unittest
from pathlib import Path
LAB=Path(__file__).resolve().parents[1]
spec=importlib.util.spec_from_file_location("quality_eval",LAB/"evaluator.py")
module=importlib.util.module_from_spec(spec); sys.modules[spec.name]=module; spec.loader.exec_module(module)
ROOT=LAB.parents[1]

class QualityTests(unittest.TestCase):
    def test_fixture_findings_and_no_adjustment(self):
        report=module.evaluate(ROOT/"world/generated/ledgerly.sqlite")
        kinds={f["kind"] for f in report["findings"]}
        self.assertEqual(kinds,{"orphan_payment","split_payment","component_gap"})
        self.assertEqual(report["adjustments_applied"],0); self.assertFalse(report["complete"])
    def test_split_reconciles_as_group(self):
        report=module.evaluate(ROOT/"world/generated/ledgerly.sqlite")
        split=next(f for f in report["findings"] if f["kind"]=="split_payment")
        self.assertEqual(split["settled_minor"],split["invoice_minor"])
    def test_missing_database_fails(self):
        with self.assertRaises(FileNotFoundError): module.evaluate(ROOT/"missing.sqlite")
    def test_cli_expected_output(self):
        result=subprocess.run([sys.executable,str(LAB/"evaluator.py")],check=True,capture_output=True,text=True)
        self.assertEqual(result.stdout,(LAB/"expected-output.txt").read_text(encoding="utf-8"))

if __name__=="__main__": unittest.main()
