from pathlib import Path
import sys, tempfile, unittest
sys.path.insert(0,str(Path(__file__).resolve().parents[1]))
from check import validate

class RoleCharterTests(unittest.TestCase):
    def test_reference_charter_passes(self):
        root=Path(__file__).resolve().parents[3]
        charter=root/'solutions/ch00/project/role-charter.md'
        self.assertEqual(validate(charter),[])
    def test_missing_boundary_fails(self):
        source=Path(__file__).resolve().parents[3]/'solutions/ch00/project/role-charter.md'
        text=source.read_text(encoding='utf-8')
        before, rest=text.split('## First slice',1)
        _, after=rest.split('## Access and deployment boundary',1)
        text=before+'## First slice\n\nAutomatically match payments.\n\n## Access and deployment boundary'+after
        with tempfile.TemporaryDirectory() as d:
            p=Path(d)/'charter.md'; p.write_text(text,encoding='utf-8')
            errors=validate(p)
        self.assertIn('first slice must state read-only',errors)
        self.assertIn('first slice must explicitly prohibit production writes',errors)

if __name__=='__main__': unittest.main()
