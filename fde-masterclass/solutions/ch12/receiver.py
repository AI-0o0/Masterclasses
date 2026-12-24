"""Reference solution; see labs/ch12-integration/receiver.py for the tested implementation."""
from pathlib import Path
import runpy

LAB_RECEIVER = Path(__file__).resolve().parents[2] / "labs/ch12-integration/receiver.py"
if __name__ == "__main__":
    runpy.run_path(str(LAB_RECEIVER), run_name="__main__")
else:
    _namespace = runpy.run_path(str(LAB_RECEIVER))
    sign = _namespace["sign"]
    accept_event = _namespace["accept_event"]
    accept_file = _namespace["accept_file"]
