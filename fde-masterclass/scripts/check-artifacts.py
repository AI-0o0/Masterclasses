#!/usr/bin/env python3
"""Validate course human artifacts against template section headings."""
from pathlib import Path
import re, sys
ROOT=Path(__file__).resolve().parents[1]
TEMPLATES=ROOT/'templates'

def headings(path):
    # A document title is not a template field; compare section headings only.
    return {re.sub(r'\s+',' ',line[3:].strip()).casefold() for line in path.read_text(encoding='utf-8').splitlines() if line.startswith('## ')}

def check():
    errors=[]; checked=0
    for template in sorted(TEMPLATES.glob('*.md')):
        expected=headings(template)
        candidates=[]
        for folder in ('solutions','capstone','chapters'):
            candidates.extend((ROOT/folder).rglob('*.md'))
        # Match the artifact's full name, not a generic first word that can
        # incorrectly classify an entire chapter or neighboring artifact.
        key=template.stem.casefold()
        relevant=[p for p in candidates if key in p.stem.casefold()]
        for doc in relevant:
            got=headings(doc); missing=expected-got
            if missing: errors.append(f'{doc.relative_to(ROOT)}: missing headings: {", ".join(sorted(missing))}')
            else: checked+=1
    # Cross-field SOW checks: strict syntax for learner model answers, where present.
    for doc in (ROOT/'solutions').rglob('*.md'):
        text=doc.read_text(encoding='utf-8')
        if '## Goals' in text and '## Non-goals' in text:
            goals=text.split('## Goals',1)[1].split('## Non-goals',1)[0]
            criteria=text.split('## Acceptance criteria',1)[-1]
            if re.search(r'^\s*[-*] ',goals,re.M) and not re.search(r'\b(?:at least|at most|equals|within|must|passes|%|[0-9])\b',criteria,re.I):
                errors.append(f'{doc.relative_to(ROOT)}: SOW goals lack measurable acceptance criteria')
    if errors:
        print('\n'.join('FAIL '+e for e in errors)); return 1
    print(f'Artifact check passed: {checked} matching artifacts; templates present: {len(list(TEMPLATES.glob("*.md")))}')
    return 0
if __name__=='__main__': sys.exit(check())
