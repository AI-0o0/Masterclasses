#!/usr/bin/env python3
"""Scan learner-facing deliverables for unfinished markers."""
from pathlib import Path
import re, sys
ROOT=Path(__file__).resolve().parents[1]
PATTERNS=[r'\bTODO\b',r'\bTBD\b',r'\bFIXME\b',r'\[INSERT\b',r'\bPLACEHOLDER\b']
errors=[]; checked=0
for folder in ('chapters','labs','solutions','exercises','capstone'):
    for p in (ROOT/folder).rglob('*'):
        if not p.is_file() or p.suffix.lower() not in {'.md','.py','.txt','.json','.sh'}: continue
        checked+=1
        text=p.read_text(encoding='utf-8',errors='replace')
        for n,line in enumerate(text.splitlines(),1):
            if any(re.search(pattern,line,re.I) for pattern in PATTERNS):
                errors.append(f'{p.relative_to(ROOT)}:{n}: unfinished placeholder marker')
if errors: print('\n'.join('FAIL '+e for e in errors)); sys.exit(1)
print(f'Placeholder scan passed: {checked} learner-facing files scanned; no unfinished markers')
