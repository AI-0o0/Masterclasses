"""Reference entry point for the tested Chapter 20 retriever."""
from pathlib import Path
import runpy
LAB=Path(__file__).resolve().parents[2]/"labs/ch20-rag/retriever.py"
if __name__=="__main__": runpy.run_path(str(LAB),run_name="__main__")
else:
    _module=runpy.run_path(str(LAB))
    chunk_documents=_module["chunk_documents"]; retrieve=_module["retrieve"]; valid_citations=_module["valid_citations"]
