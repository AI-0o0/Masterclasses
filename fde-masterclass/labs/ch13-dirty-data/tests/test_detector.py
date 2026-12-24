import hashlib
import importlib.util
import json
import tempfile
import unittest
from pathlib import Path

MODULE_PATH = Path(__file__).resolve().parents[1] / "detector.py"
spec = importlib.util.spec_from_file_location("dirty_detector", MODULE_PATH)
detector = importlib.util.module_from_spec(spec)
spec.loader.exec_module(detector)
ROOT = Path(__file__).resolve().parents[3]
WORLD = ROOT / "world/generated"


class DirtyDataTests(unittest.TestCase):
    def test_all_manifested_defects_are_detected(self):
        findings = detector.detect(WORLD)
        self.assertEqual({item["id"] for item in findings}, detector.EXPECTED_IDS)
        self.assertTrue(all(item["detected"] and item["evidence"] for item in findings))

    def test_source_files_are_unchanged(self):
        paths = [WORLD / "finance_export.csv", WORLD / "customers_latin1.tsv",
                 WORLD / "ledger_fixed_width.dat", WORLD / "ledgerly.sqlite",
                 WORLD / "file_drop/batch-002.uploading", WORLD / "corpus/untrusted_note.txt"]
        before = {path: hashlib.sha256(path.read_bytes()).hexdigest() for path in paths}
        detector.detect(WORLD)
        self.assertEqual(before, {path: hashlib.sha256(path.read_bytes()).hexdigest() for path in paths})

    def test_missing_manifest_fails_visibly(self):
        with tempfile.TemporaryDirectory() as tmp:
            with self.assertRaises(FileNotFoundError):
                detector.detect(Path(tmp))

    def test_cli_output_matches_expected(self):
        import subprocess, sys
        result = subprocess.run([sys.executable, str(MODULE_PATH)], cwd=ROOT,
                                check=True, capture_output=True, text=True)
        expected = (MODULE_PATH.parent / "expected-output.txt").read_text(encoding="utf-8")
        self.assertEqual(result.stdout, expected)


if __name__ == "__main__":
    unittest.main()
