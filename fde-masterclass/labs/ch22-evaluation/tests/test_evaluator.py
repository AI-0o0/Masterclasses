import importlib.util, sys, unittest, subprocess
from pathlib import Path
ROOT=Path(__file__).resolve().parents[3]; sys.path.insert(0,str(ROOT))
spec=importlib.util.spec_from_file_location("ch22_evaluator", ROOT/"labs/ch22-evaluation/evaluator.py")
module=importlib.util.module_from_spec(spec); sys.modules[spec.name]=module; spec.loader.exec_module(module)
evaluate=module.evaluate

class EvaluationTests(unittest.TestCase):
    def test_all_fixture_cases_pass(self):
        r=evaluate(); self.assertEqual(r["n"],3); self.assertEqual(r["task_passes"],3); self.assertEqual(r["retrieval_passes"],3)
    def test_regression_fails_on_wrong_label(self):
        p=Path(__file__).parents[1]/"golden.json"; import json,tempfile
        data=json.loads(p.read_text()); data[0]["expected_source"]="wrong"
        with tempfile.TemporaryDirectory(dir=p.parent) as tmp:
            path=Path(tmp)/'regression.json'
            path.write_text(json.dumps(data))
            self.assertEqual(evaluate(path)['retrieval_passes'],2)
            run=subprocess.run([sys.executable,module.__file__,path],capture_output=True,text=True)
            self.assertNotEqual(run.returncode,0)
            self.assertIn(data[0]['id'],run.stderr)
            for invalid in ([],[data[0],data[0]]):
                path.write_text(json.dumps(invalid))
                with self.assertRaises(ValueError): evaluate(path)

    def test_reference_stdout(self):
        run=subprocess.run([sys.executable,module.__file__],capture_output=True,text=True,check=True)
        self.assertEqual(run.stdout,module.CASES.with_name('expected-output.txt').read_text())
if __name__=="__main__": unittest.main()
