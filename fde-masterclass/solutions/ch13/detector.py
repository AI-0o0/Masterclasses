"""Reference entry point for the tested Chapter 13 detector."""
from pathlib import Path
import runpy

LAB = Path(__file__).resolve().parents[2] / "labs/ch13-dirty-data/detector.py"
if __name__ == "__main__":
    runpy.run_path(str(LAB), run_name="__main__")
else:
    _module = runpy.run_path(str(LAB))
    detect = _module["detect"]
    EXPECTED_IDS = _module["EXPECTED_IDS"]
