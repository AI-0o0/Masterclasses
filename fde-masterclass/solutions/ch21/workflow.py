"""Reference entry point for the bounded in-memory workflow."""
from pathlib import Path
import runpy

lab = runpy.run_path(str(Path(__file__).resolve().parents[2] / 'labs/ch21-agents/workflow.py'))
Workflow = lab['Workflow']
if __name__ == '__main__':
    lab['demo']()
