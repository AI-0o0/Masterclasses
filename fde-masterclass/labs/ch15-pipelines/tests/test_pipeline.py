import importlib.util
import subprocess
import sys
import unittest
from pathlib import Path
LAB=Path(__file__).resolve().parents[1]
spec=importlib.util.spec_from_file_location("pipeline_model",LAB/"pipeline.py")
module=importlib.util.module_from_spec(spec); sys.modules[spec.name]=module; spec.loader.exec_module(module)

class PipelineTests(unittest.TestCase):
    def test_repeated_source_id_has_no_second_effect(self):
        p=module.Pipeline(); event={"event_id":"e1","offset":1,"event_time":5,"amount_minor":10}
        p.process([event]); replay=p.process([event])
        self.assertEqual(len(p.applied),1); self.assertEqual(replay["applied"],0)
    def test_same_event_at_later_offset_is_not_applied_twice(self):
        p=module.Pipeline()
        p.process([{"event_id":"e1","offset":1,"event_time":5,"amount_minor":10}])
        run=p.process([{"event_id":"e1","offset":2,"event_time":5,"amount_minor":10}])
        self.assertEqual(run["applied"],0); self.assertEqual(p.checkpoint,2)
        self.assertEqual(p.applied,{"e1":10})
    def test_conflicting_value_for_seen_event_id_holds_without_advancing(self):
        p=module.Pipeline()
        p.process([{"event_id":"e1","offset":1,"event_time":5,"amount_minor":10}])
        run=p.process([{"event_id":"e1","offset":2,"event_time":6,"amount_minor":11}])
        self.assertEqual(run["status"],"conflicting-event-id")
        self.assertEqual(p.checkpoint,1); self.assertEqual(p.applied,{"e1":10})
    def test_late_event_is_visible_and_checkpointed_by_source_offset(self):
        p=module.Pipeline(); p.process([{"event_id":"e1","offset":1,"event_time":10,"amount_minor":10}])
        run=p.process([{"event_id":"e2","offset":2,"event_time":9,"amount_minor":5}])
        self.assertEqual(run["status"],"late-event-included"); self.assertEqual(p.checkpoint,2)
    def test_failed_validation_does_not_advance_or_apply(self):
        p=module.Pipeline(); run=p.process([{"event_id":"e1","offset":1,"event_time":1,"amount_minor":10}],validation_ok=False)
        self.assertEqual(p.checkpoint,0); self.assertEqual(p.applied,{}); self.assertEqual(run["status"],"failed-validation")
    def test_failure_stale_and_silence_are_separate_alerts(self):
        p=module.Pipeline(); p.process([],validation_ok=False)
        self.assertEqual(p.alerts(now=30,last_validated=10,expected_run_missing=True),["failed-run","stale-data","missing-expected-run"])
    def test_cli_output(self):
        result=subprocess.run([sys.executable,str(LAB/"pipeline.py")],check=True,capture_output=True,text=True)
        self.assertEqual(result.stdout,(LAB/"expected-output.txt").read_text(encoding="utf-8"))

if __name__=="__main__": unittest.main()
