import hashlib
import subprocess
import sys
import unittest
from pathlib import Path
LAB = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(LAB))
from receiver import accept_event, accept_file, sign


class WebhookTests(unittest.TestCase):
    def test_demo_matches_expected_output(self):
        result=subprocess.run([sys.executable,str(LAB/"receiver.py")],check=True,
                              capture_output=True,text=True)
        self.assertEqual(result.stdout,(LAB/"expected-output.txt").read_text(encoding="utf-8"))

    def setUp(self):
        self.secret=b"synthetic-key"
        self.body=b'{"event_id":"evt-1","type":"updated"}'
        self.timestamp=1000

    def send(self, body=None, timestamp=None, signature=None, seen=None, now=1000):
        body=self.body if body is None else body
        timestamp=self.timestamp if timestamp is None else timestamp
        return accept_event(secret=self.secret, timestamp=timestamp, now=now, body=body,
                            signature=sign(self.secret,timestamp,body) if signature is None else signature,
                            seen=set() if seen is None else seen)

    def test_valid_event_accepted(self): self.assertEqual(self.send(),"accepted")
    def test_invalid_signature_rejected(self): self.assertEqual(self.send(signature="00"),"invalid-signature")
    def test_stale_event_rejected(self): self.assertEqual(self.send(now=1400),"stale")
    def test_duplicate_event_rejected(self):
        seen=set(); self.assertEqual(self.send(seen=seen),"accepted"); self.assertEqual(self.send(seen=seen),"duplicate")
    def test_bad_json_rejected(self):
        body=b"not-json"; self.assertEqual(self.send(body=body),"invalid-event")


class FileTests(unittest.TestCase):
    def setUp(self):
        self.content=b"id,amount\na,10\n"
        self.manifest={"complete":True,"sha256":hashlib.sha256(self.content).hexdigest(),"row_count":2}

    def test_complete_file_accepted(self): self.assertEqual(accept_file(self.content,self.manifest)[0],"accepted")
    def test_incomplete_file_rejected(self):
        manifest={**self.manifest,"complete":False}; self.assertEqual(accept_file(self.content,manifest)[0],"incomplete")
    def test_digest_mismatch_rejected(self): self.assertEqual(accept_file(self.content+b"x",self.manifest)[0],"digest-mismatch")
    def test_row_count_mismatch_rejected(self):
        manifest={**self.manifest,"row_count":99}; self.assertEqual(accept_file(self.content,manifest)[0],"row-count-mismatch")


if __name__=="__main__": unittest.main()
