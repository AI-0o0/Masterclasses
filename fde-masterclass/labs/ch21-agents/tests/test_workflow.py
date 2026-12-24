import importlib.util, subprocess, sys, unittest
from pathlib import Path
LAB=Path(__file__).resolve().parents[1]
spec=importlib.util.spec_from_file_location("workflow",LAB/"workflow.py"); m=importlib.util.module_from_spec(spec); sys.modules[spec.name]=m; spec.loader.exec_module(m)
class WorkflowTests(unittest.TestCase):
    def test_happy_path(self):
        w=m.Workflow(2); w.step("INV-1"); self.assertEqual(w.step("PAY-1")["result"],"complete")
    def test_budget_has_terminal_state(self):
        w=m.Workflow(1); w.step("INV-1"); self.assertEqual(w.step("PAY-1")["error"],"budget-exhausted"); self.assertEqual(w.state,"incomplete")
    def test_unknown_evidence_fails_closed(self): self.assertEqual(m.Workflow().step("OTHER")["error"],"unknown-evidence")
    def test_approval_and_duplicate_gate(self):
        w=m.Workflow()
        self.assertEqual(w.simulate_action('x', approved=True)['error'],'approval-required')
        w.step('INV-1'); w.step('PAY-1')
        approval=w.proposal('x')
        self.assertEqual(w.simulate_action('y', approved=approval)['error'],'approval-required')
        self.assertEqual(w.simulate_action('x', approved=approval)['result'],'simulated')
        self.assertEqual(w.simulate_action('x', approved=approval)['error'],'duplicate-action')

    def test_incomplete_run_cannot_apply_another_approval(self):
        w=m.Workflow(1)
        w.step('INV-1'); w.step('PAY-1')
        self.assertIsNone(w.proposal('x'))
        self.assertIn('error',w.simulate_action('x',approved=True))
        self.assertFalse(w.actions)
    def test_output(self):
        p=subprocess.run([sys.executable,str(LAB/"workflow.py")],capture_output=True,text=True,check=True); self.assertEqual(p.stdout,(LAB/"expected-output.txt").read_text())
if __name__=="__main__": unittest.main()
