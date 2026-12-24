"""Reference entry point for the tested Chapter 14 evaluator."""
from pathlib import Path
import runpy
LAB=Path(__file__).resolve().parents[2]/"labs/ch14-entity-resolution/evaluator.py"
if __name__=="__main__": runpy.run_path(str(LAB),run_name="__main__")
else:
    _module=runpy.run_path(str(LAB)); evaluate=_module["evaluate"]; PAIRS=_module["PAIRS"]
