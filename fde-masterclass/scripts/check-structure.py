#!/usr/bin/env python3
"""Check numbered chapter headings and case-study framework order."""
from pathlib import Path
import re, sys
ROOT=Path(__file__).resolve().parents[1]
CASE=['Customer and context','Stated request vs underlying need','Discovery findings and assumptions log','Scope: goals, non-goals, success metrics','Constraints (security, network, data, people, time)','Solution design (Mermaid diagram) and alternatives rejected','Delivery plan (thin slices, milestones, risks and mitigations)','Data and integration decisions','Failure modes in the field (table: failure, impact, detection, mitigation)','Security, privacy and compliance considerations','Pilot, rollout and adoption plan','Handover and operations','What went wrong (a realistic complication injected into the story) and how it was handled','Product feedback generated','Interview variant: how to present this engagement in 45 minutes']
errors=[]; chapters=0
for md in sorted((ROOT/'chapters').rglob('*.md')):
    text=md.read_text(encoding='utf-8')
    if re.search(r'^# Chapter \d+:',text,re.M):
        chapters+=1
        required=['Title and Overview','Learning Objectives','Mid-chapter Exercises','Chapter Project','Recap','Self-check Quiz','Further reading']
        positions=[]
        for h in required:
            match=re.search(r'^## '+re.escape(h)+r'(?=\s|:|—|$)',text,re.M)
            pos=match.start() if match else -1
            if pos<0: errors.append(f'{md.relative_to(ROOT)}: missing ## {h}')
            positions.append(pos)
        present=[p for p in positions if p>=0]
        if present!=sorted(present): errors.append(f'{md.relative_to(ROOT)}: chapter headings out of order')
        for required_phrase in ('Monday at the customer','Tradeoffs','Failure walkthrough','Common misconceptions','<details>','Chapter Project'):
            if required_phrase.casefold() not in text.casefold():
                errors.append(f'{md.relative_to(ROOT)}: missing required chapter content: {required_phrase}')
    if md.name.startswith(('30-','31-','32-','33-')):
        headings=re.findall(r'^## (.+)$',text,re.M)
        found=[h for h in headings if h in CASE]
        if found!=CASE: errors.append(f'{md.relative_to(ROOT)}: case-study headings missing or out of order')
if errors: print('\n'.join('FAIL '+e for e in errors)); sys.exit(1)
print(f'Structure check passed: {chapters} chapter files; case study order valid where present')
