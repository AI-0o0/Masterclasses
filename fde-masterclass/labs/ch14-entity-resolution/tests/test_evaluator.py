import importlib.util
import subprocess
import sys
import unittest
from pathlib import Path
LAB=Path(__file__).resolve().parents[1]
spec=importlib.util.spec_from_file_location("entity_eval",LAB/"evaluator.py")
module=importlib.util.module_from_spec(spec); spec.loader.exec_module(module)

class EvaluatorTests(unittest.TestCase):
    def test_confusion_metrics_at_threshold(self):
        result=module.evaluate(module.PAIRS,.70)
        self.assertEqual((result["tp"],result["fp"],result["fn"],result["tn"]),(2,2,1,1))
        self.assertEqual(result["precision"],.5)
        self.assertAlmostEqual(result["recall"],2/3)
    def test_no_predictions_has_undefined_precision(self):
        result=module.evaluate(module.PAIRS,1.0)
        self.assertIsNone(result["precision"])
    def test_empty_truth_has_undefined_recall(self):
        result=module.evaluate([{"score":.2,"same_entity":False}],.5)
        self.assertIsNone(result["recall"])
    def test_invalid_threshold_rejected(self):
        with self.assertRaises(ValueError): module.evaluate(module.PAIRS,1.2)
    def test_cli_expected_output(self):
        result=subprocess.run([sys.executable,str(LAB/"evaluator.py")],check=True,capture_output=True,text=True)
        self.assertEqual(result.stdout,(LAB/"expected-output.txt").read_text(encoding="utf-8"))

if __name__=="__main__": unittest.main()
