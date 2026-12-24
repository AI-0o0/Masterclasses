import sys
import json
import shutil
import tempfile
import unittest
from pathlib import Path
LAB=Path(__file__).resolve().parents[1]; ROOT=LAB.parents[1]
sys.path.insert(0,str(LAB)); from check import check
class ManifestTests(unittest.TestCase):
    def test_clean_copy_missing_changed_and_out_of_scope(self):
        source = ROOT / 'solutions/ch09'
        with tempfile.TemporaryDirectory() as folder:
            manifest = Path(folder) / 'bundle-manifest.json'
            shutil.copyfile(source / manifest.name, manifest)
            self.assertIn('missing, duplicate or out-of-bundle file',check(manifest))
            artifact = manifest.with_name('deployment-plan.md')
            shutil.copyfile(source / artifact.name, artifact)
            self.assertEqual(check(manifest), [])
            artifact.write_bytes(b'changed')
            self.assertIn('file content differs from manifest',check(manifest))
            data = json.loads(manifest.read_text())
            data['files'][0]['path'] = '../other.md'
            manifest.write_text(json.dumps(data))
            self.assertIn('use relative paths inside the bundle',check(manifest))
    def test_reference(self): self.assertEqual(check(ROOT/"solutions/ch09/bundle-manifest.json"),[])
    def test_secret_like_file_rejected(self):
        with tempfile.TemporaryDirectory() as d:
            p=Path(d)/"m.json"; p.write_text('{"version":"x","runtime":"x","offline":true,"files":[{"path":"prod.key"}],"secret_policy":"secret values forbidden","verification":["x"]}')
            self.assertIn("secret-like file in bundle",check(p))
if __name__=='__main__': unittest.main()
