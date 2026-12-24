#!/usr/bin/env python3
"""Check relative Markdown links and fenced code language labels."""
from pathlib import Path
import re, sys
ROOT=Path(__file__).resolve().parents[1]
errors=[]; links=0
for md in ROOT.rglob('*.md'):
    if any(x in {'.git','__pycache__'} for x in md.parts): continue
    text=md.read_text(encoding='utf-8')
    if 'chapters' in md.relative_to(ROOT).parts:
        for ref in re.findall(r'`((?:solutions|labs|exercises|calc|world)/[^`\s]+)`',text):
            if not (ROOT/ref).exists(): errors.append(f'{md.name}: missing course file {ref}')
    for match in re.finditer(r'(?<!!)\[[^\]]+\]\(([^)]+)\)',text):
        target=match.group(1).split('#',1)[0]
        if not target or re.match(r'^[a-z]+://',target) or target.startswith('mailto:'): continue
        links+=1
        if not (md.parent/target).exists(): errors.append(f'{md.relative_to(ROOT)}: broken link {target}')
    in_fence=False
    for i,line in enumerate(text.splitlines(),1):
        if line.startswith('```'):
            if not in_fence:
                if line.strip() == '```': errors.append(f'{md.relative_to(ROOT)}:{i}: fenced block has no language tag')
                in_fence=True
            else:
                in_fence=False
    if in_fence: errors.append(f'{md.relative_to(ROOT)}: unclosed code fence')
if errors: print('\n'.join('FAIL '+e for e in errors)); sys.exit(1)
print(f'Link check passed: {links} relative links; fenced code blocks tagged')
