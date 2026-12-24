import importlib.util
import json
import subprocess
import sys
import unittest
from pathlib import Path
LAB=Path(__file__).resolve().parents[1]
spec=importlib.util.spec_from_file_location("llm_cost",LAB/"cost.py")
module=importlib.util.module_from_spec(spec); sys.modules[spec.name]=module; spec.loader.exec_module(module)

class CostTests(unittest.TestCase):
    def test_assumed_scenario_arithmetic(self):
        scenario=json.loads((LAB/"scenario.json").read_text())
        result=module.calculate(scenario)
        self.assertEqual((result["input_tokens"],result["output_tokens"],result["total_tokens"]),(200000,40000,240000))
        self.assertAlmostEqual(result["assumed_cost"],.128)
        self.assertFalse(result["provider_price_claim"])
    def test_negative_inputs_rejected(self):
        with self.assertRaises(ValueError): module.calculate({"calls":-1,"prompt_tokens_per_call":1,"completion_tokens_per_call":1,"assumed_blended_price_per_million":1})
    def test_cli_expected_output(self):
        result=subprocess.run([sys.executable,str(LAB/"cost.py")],check=True,capture_output=True,text=True)
        self.assertEqual(result.stdout,(LAB/"expected-output.txt").read_text(encoding="utf-8"))

if __name__=="__main__": unittest.main()
