"""Reference CLI and importable evaluation function."""
from pathlib import Path
import runpy

lab = runpy.run_path(str(Path(__file__).resolve().parents[2] / 'labs/ch22-evaluation/evaluator.py'))
evaluate = lab['evaluate']
if __name__ == '__main__':
    lab['main']()
