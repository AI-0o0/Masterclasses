#!/usr/bin/env python3
"""Check a Chapter 1 discovery packet. Heuristic structure check, not a judgment grader."""
from pathlib import Path
import re, sys
ROOT=Path(__file__).resolve().parents[2]
TEMPLATE=ROOT/'templates'
FILES=['discovery-notes.md','assumptions-log.md','stakeholder-map.md','discovery-decision.md']
def headings(path):
    # Compare section structure, not the document title (which should describe the artifact).
    return [re.sub(r'\s+',' ',x.lstrip('#').strip()).casefold() for x in path.read_text(encoding='utf-8').splitlines() if x.startswith('## ')]
def check(folder: Path):
    errors=[]
    for name in FILES:
        p=folder/name
        if not p.exists(): errors.append(f'missing file: {name}'); continue
        text=p.read_text(encoding='utf-8'); got=set(headings(p))
        template_name={'discovery-notes.md':'discovery-notes.md','assumptions-log.md':'assumptions-log.md','stakeholder-map.md':'stakeholder-map.md'}.get(name)
        if template_name:
            expected=set(headings(TEMPLATE/template_name)); missing=expected-got
            if missing: errors.append(f'{name}: missing template headings: {", ".join(sorted(missing))}')
        if name=='assumptions-log.md':
            entries=re.split(r'(?=^## Assumption ID and statement\s*$)',text,flags=re.M)
            entries=[x for x in entries if x.strip() and '## Assumption ID and statement' in x]
            if len(entries)<5: errors.append('assumptions-log.md: expected at least five assumptions')
            for i,e in enumerate(entries,1):
                for field in ('## Owner','## Validation plan'):
                    section=e.split(field,1)[-1].split('\n## ',1)[0] if field in e else ''
                    if not section.strip(): errors.append(f'assumptions-log.md: assumption {i} has empty {field[3:].lower()}')
        if name=='discovery-decision.md':
            for phrase in ('## Underlying-need hypothesis','## Supporting and disconfirming evidence','## First slice','## Non-goals','## Risks and mitigations','## Next decision gate'):
                if phrase.casefold() not in text.casefold(): errors.append(f'discovery-decision.md: missing {phrase}')
            risks=re.findall(r'^\|\s*R\d+\s*\|',text,re.M)
            if len(risks)<4: errors.append('discovery-decision.md: expected at least four risk table rows with IDs')
    if errors: return errors
    return []
def main():
    if len(sys.argv)!=2: print('Usage: python check.py <packet-directory>'); return 2
    errors=check(Path(sys.argv[1]))
    if errors:
        print('Discovery packet check failed:')
        for e in errors: print('- '+e)
        return 1
    print('Discovery packet check passed: required artifacts and ownership fields present'); return 0
if __name__=='__main__': sys.exit(main())
