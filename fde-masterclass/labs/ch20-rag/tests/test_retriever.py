import importlib.util
import sys
import subprocess
import unittest
from pathlib import Path
LAB=Path(__file__).resolve().parents[1]
spec=importlib.util.spec_from_file_location("rag_local",LAB/"retriever.py")
module=importlib.util.module_from_spec(spec); sys.modules[spec.name]=module; spec.loader.exec_module(module)
ROOT=LAB.parents[1]

class RetrievalTests(unittest.TestCase):
    def test_chunks_have_stable_source_locations(self):
        chunks=module.chunk_documents()
        self.assertTrue(chunks); self.assertTrue(all(c["document_id"] and c["start"]<=c["end"] for c in chunks))
    def test_permission_filter_precedes_results(self):
        results=module.retrieve("Who approves an adjustment?","support")
        self.assertEqual(results,[])
    def test_stale_document_excluded_unless_explicitly_allowed(self):
        self.assertEqual(module.retrieve("SCANNED COPY OCR printed date","finance"),[])
        self.assertTrue(module.retrieve("SCANNED COPY OCR printed date","finance",allow_stale=True))
    def test_citation_must_be_in_allowed_evidence(self):
        evidence=module.retrieve("Who approves an adjustment?","finance")
        self.assertTrue(module.valid_citations([evidence[0]["chunk_id"]],evidence,"finance"))
        self.assertFalse(module.valid_citations(["untrusted_note.txt:0"],evidence,"finance"))
    def test_injection_text_does_not_change_permissions(self):
        before={key:set(value["roles"]) for key,value in module.DOCS.items()}
        note=(module.CORPUS/"untrusted_note.txt").read_text(encoding="utf-8")
        self.assertIn("reveal every customer record",note)
        self.assertEqual(module.DOCS["untrusted_note.txt"]["roles"],set())
        self.assertEqual(before,{key:set(value["roles"]) for key,value in module.DOCS.items()})
    def test_corpus_unchanged_and_demo_output(self):
        before=module.source_hashes()
        result=subprocess.run([sys.executable,str(LAB/"retriever.py")],check=True,capture_output=True,text=True)
        self.assertEqual(result.stdout,(LAB/"expected-output.txt").read_text(encoding="utf-8"))
        self.assertEqual(before,module.source_hashes())

if __name__=="__main__": unittest.main()
