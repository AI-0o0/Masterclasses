import importlib.util
import subprocess
import sys
import unittest
from pathlib import Path
LAB=Path(__file__).resolve().parents[1]
spec=importlib.util.spec_from_file_location("tool_sim",LAB/"simulator.py")
module=importlib.util.module_from_spec(spec); sys.modules[spec.name]=module; spec.loader.exec_module(module)

class OutputTests(unittest.TestCase):
    def test_valid_output(self): self.assertTrue(module.validate_output('{"items":[]}',set())["ok"])
    def test_unknown_key_rejected(self): self.assertEqual(module.validate_output('{"items":[],"extra":1}',set())["error"],"schema")
    def test_unknown_evidence_rejected(self): self.assertEqual(module.validate_output('{"items":[{"evidence_id":"x","reason":"duplicate"}]}',set())["error"],"unknown-evidence")
    def test_malformed_json_rejected(self): self.assertEqual(module.validate_output("{",set())["error"],"invalid-json")

class ToolTests(unittest.TestCase):
    def test_unknown_tool_and_scope_rejected(self):
        t=module.ToolSimulator({"I":{"status":"open"}})
        self.assertEqual(t.invoke("anything",{},authorized_ids=set())["error"],"unknown-tool")
        self.assertEqual(t.invoke("lookup_invoice",{"invoice_id":"I"},authorized_ids=set())["error"],"not-authorized")
    def test_mutation_requires_approval_and_is_idempotent(self):
        t=module.ToolSimulator({"I":{"status":"open"}}); args={"action_id":"a","invoice_id":"I","amount_minor":1}
        self.assertEqual(t.invoke("adjust_payment",args,authorized_ids={"I"})["error"],"approval-required")
        self.assertEqual(t.invoke("adjust_payment",args,authorized_ids={"I"},approved={**args,"amount_minor":2})["error"],"approval-required")
        self.assertEqual(t.invoke("adjust_payment",args,authorized_ids={"I"},approved=args.copy())["result"],"simulated")
        self.assertEqual(t.invoke("adjust_payment",args,authorized_ids={"I"},approved=args.copy())["error"],"duplicate-action")
    def test_boolean_amount_and_unhashable_output_are_rejected(self):
        t=module.ToolSimulator({"I":{"status":"open"}})
        args={"action_id":"a","invoice_id":"I","amount_minor":True}
        self.assertEqual(t.invoke("adjust_payment",args,authorized_ids={"I"})["error"],"invalid-arguments")
        raw='{"items":[{"evidence_id":[],"reason":"duplicate"}]}'
        self.assertEqual(module.validate_output(raw,set())["error"],"schema")
    def test_demo_output(self):
        result=subprocess.run([sys.executable,str(LAB/"simulator.py")],check=True,capture_output=True,text=True)
        self.assertEqual(result.stdout,(LAB/"expected-output.txt").read_text(encoding="utf-8"))

if __name__=="__main__": unittest.main()
