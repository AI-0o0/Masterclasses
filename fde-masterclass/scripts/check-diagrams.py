#!/usr/bin/env python3
"""Validate Mermaid fences when mmdc exists; otherwise report explicit unverified status."""
from pathlib import Path
import shutil, subprocess, sys, tempfile
ROOT=Path(__file__).resolve().parents[1]
files=list(ROOT.rglob('*.md'))
diagrams=[]
for f in files:
    text=f.read_text(encoding='utf-8')
    parts=text.split('```mermaid')
    for part in parts[1:]: diagrams.append((f,part.split('```',1)[0]))
exe=shutil.which('mmdc')
if not exe:
    print(f'Diagram syntax unverified: mmdc unavailable; found {len(diagrams)} Mermaid diagrams. Install Mermaid CLI and run: mmdc -i input.mmd -o output.svg')
    sys.exit(0)
errors=[]
for i,(source,code) in enumerate(diagrams):
    with tempfile.TemporaryDirectory() as tmp:
        inp=Path(tmp)/'input.mmd'; out=Path(tmp)/'output.svg'; inp.write_text(code,encoding='utf-8')
        r=subprocess.run([exe,'-i',str(inp),'-o',str(out)],capture_output=True,text=True)
        if r.returncode: errors.append(f'{source.relative_to(ROOT)} diagram {i+1}: {r.stderr.strip()}')
if errors: print('\n'.join('FAIL '+e for e in errors)); sys.exit(1)
print(f'Diagram check passed: {len(diagrams)} Mermaid diagrams parsed')
