"""Reference entry point for the tested Chapter 19 simulator."""
from pathlib import Path
import runpy
LAB=Path(__file__).resolve().parents[2]/"labs/ch19-structured-tools/simulator.py"
if __name__=="__main__": runpy.run_path(str(LAB),run_name="__main__")
else:
    _module=runpy.run_path(str(LAB)); validate_output=_module["validate_output"]; ToolSimulator=_module["ToolSimulator"]
