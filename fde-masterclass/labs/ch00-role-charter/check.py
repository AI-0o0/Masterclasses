#!/usr/bin/env python3
"""Check role charter structure and minimum safe-boundary statements."""
from pathlib import Path
import sys
REQUIRED=['Engagement','Purpose','FDE owns','FDE does not own','Customer decision owners','Workflow boundaries','First slice','Access and deployment boundary','Escalation','Handover','Evidence categories','Review trigger']
def validate(path: Path) -> list[str]:
    text=path.read_text(encoding='utf-8'); errors=[]
    for h in REQUIRED:
        if f'## {h}' not in text: errors.append(f'missing section: {h}')
    first=text.split('## First slice',1)[1].split('\n## ',1)[0] if '## First slice' in text else ''
    if 'read-only' not in first.casefold(): errors.append('first slice must state read-only')
    if not any(term in first.casefold() for term in ('does not write','no production write','no write to production')):
        errors.append('first slice must explicitly prohibit production writes')
    return errors
def main():
    if len(sys.argv)!=2: print('Usage: python check.py <role-charter.md>'); return 2
    errors=validate(Path(sys.argv[1]))
    if errors:
        print('Role charter check failed:')
        for e in errors: print(f'- {e}')
        return 1
    print('Role charter check passed: required sections and boundaries present')
    return 0
if __name__=='__main__': sys.exit(main())
