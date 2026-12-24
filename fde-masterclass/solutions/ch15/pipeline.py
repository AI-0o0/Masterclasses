"""Reference entry point for the tested Chapter 15 pipeline model."""
from pathlib import Path
import runpy
LAB=Path(__file__).resolve().parents[2]/"labs/ch15-pipelines/pipeline.py"
if __name__=="__main__": runpy.run_path(str(LAB),run_name="__main__")
else:
    _module=runpy.run_path(str(LAB)); Pipeline=_module["Pipeline"]
