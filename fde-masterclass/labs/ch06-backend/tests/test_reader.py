import importlib.util
import json
import subprocess
import sys
import threading
import unittest
from http.server import HTTPServer
from pathlib import Path

LAB = Path(__file__).resolve().parents[1]
ROOT = LAB.parents[1]
READER = ROOT / "solutions/ch06/project/payment_reader.py"
sys.path.insert(0, str(ROOT))
from world.mock_api import Handler, ROWS

spec = importlib.util.spec_from_file_location("payment_reader", READER)
reader = importlib.util.module_from_spec(spec)
spec.loader.exec_module(reader)


def page(items, next_page=None, version="v1"):
    return 200, json.dumps(dict(items=items, next_page=next_page, schema_version=version)).encode()


class QuietHandler(Handler):
    def log_message(self, fmt, *args):
        pass


class ReaderTests(unittest.TestCase):
    def test_reference_stdout_against_real_mock(self):
        with HTTPServer(("127.0.0.1", 0), QuietHandler) as server:
            thread = threading.Thread(target=server.serve_forever)
            thread.start()
            try:
                result = subprocess.run([sys.executable, str(READER), "--port", str(server.server_port)],
                                        env={"LEDGERLY_TOKEN": "training-token"},
                                        capture_output=True, text=True, timeout=10, check=True)
            finally:
                server.shutdown()
                thread.join()
        self.assertEqual(result.stdout, (LAB / "expected-output.txt").read_text())

    def test_retries_503_then_finishes(self):
        responses = iter([(503, b""), page(ROWS[:2], 2), page(ROWS[2:])])
        self.assertEqual(reader.read_payments(lambda _: next(responses)), ROWS)

    def test_error_budget_and_auth_failure(self):
        for code, count in ((503, 3), (401, 1)):
            with self.subTest(code=code):
                calls = []

                def fetch(number):
                    calls.append(number)
                    return code, b""

                with self.assertRaisesRegex(reader.ReadError, f"http_{code}"):
                    reader.read_payments(fetch)
                self.assertEqual(calls, [1] * count)

    def test_rejects_drift_and_repeated_page(self):
        with self.assertRaisesRegex(reader.ReadError, "unsupported_contract"):
            reader.read_payments(lambda _: page(ROWS[:2], 2, "v2"))
        with self.assertRaisesRegex(reader.ReadError, "invalid_pagination"):
            reader.read_payments(lambda _: page(ROWS[:2], 1))

    def test_equal_duplicate_collapses_and_conflict_fails(self):
        self.assertEqual(reader.read_payments(lambda _: page([ROWS[0], ROWS[0]])), ROWS[:1])
        conflict = dict(ROWS[0], amount_minor=0)
        with self.assertRaisesRegex(reader.ReadError, "conflicting_duplicate"):
            reader.read_payments(lambda _: page([ROWS[0], conflict]))
