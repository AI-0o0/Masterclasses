"""Reference entry point for the Chapter 18 assumed-input calculator."""
from pathlib import Path
import runpy
LAB=Path(__file__).resolve().parents[2]/"labs/ch18-llm-fundamentals/cost.py"
if __name__=="__main__": runpy.run_path(str(LAB),run_name="__main__")
else:
    _module=runpy.run_path(str(LAB)); calculate=_module["calculate"]
