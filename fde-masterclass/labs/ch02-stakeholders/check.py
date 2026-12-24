#!/usr/bin/env python3
"""Structural checker for the Chapter 2 stakeholder packet; not a judgment grader."""
from pathlib import Path
import re
import sys

ROOT = Path(__file__).resolve().parents[2]
REQUIRED = {
    'stakeholder-map.md': [
        'Engagement and date', 'Stakeholder register', 'Power-interest assessment',
        'Role (sponsor, champion, user, gatekeeper, blocker, other)',
        'Desired outcome and concern', 'Evidence and confidence',
        'Trust-building action and owner', 'Communication cadence and channel', 'Escalation path',
    ],
    'status-update.md': [
        'Week and date', 'Executive summary (green/amber/red with evidence)', 'Completed',
        'Next', 'Decisions needed (owner and due date)', 'Risks and mitigations (owner)',
        'Blockers and escalation', 'Scope/change requests', 'Customer impact and communication',
    ],
}


def check(folder: Path):
    errors = []
    texts = {}
    for name, required in REQUIRED.items():
        path = folder / name
        if not path.is_file():
            errors.append(f'missing file: {name}')
            continue
        text = path.read_text(encoding='utf-8')
        texts[name] = text
        headings = {re.sub(r'\s+', ' ', line[3:].strip()).casefold()
                    for line in text.splitlines() if line.startswith('## ')}
        missing = [heading for heading in required if heading.casefold() not in headings]
        if missing:
            errors.append(f'{name}: missing headings: {", ".join(missing)}')

    stakeholder = texts.get('stakeholder-map.md', '')
    rows = re.findall(r'^\|\s*[^|]+\s*\|[^\n]*$', stakeholder, re.M)
    data_rows = [row for row in rows if not re.match(r'^\|\s*:?-{2,}', row)]
    if len(data_rows) < 6:  # header plus five role rows
        errors.append('stakeholder-map.md: expected at least five stakeholder rows')
    for label, section in (
        ('trust-building action and owner', 'Trust-building action and owner'),
        ('communication cadence and channel', 'Communication cadence and channel'),
        ('escalation path', 'Escalation path'),
    ):
        body = stakeholder.split('## ' + section, 1)[-1].split('\n## ', 1)[0]
        if not body.strip():
            errors.append(f'stakeholder-map.md: empty {label} section')

    status = texts.get('status-update.md', '')
    decision_rows = re.findall(r'^\|[^\n]*\|[^\n]*\|[^\n]*\|[^\n]*\|[^\n]*\|$', status, re.M)
    risk_rows = re.findall(r'^\|[^\n]*\|[^\n]*\|[^\n]*\|[^\n]*\|[^\n]*\|$', status, re.M)
    # Validate decision and risk tables independently by section.
    decisions = status.split('## Decisions needed (owner and due date)', 1)[-1].split('\n## ', 1)[0]
    risks = status.split('## Risks and mitigations (owner)', 1)[-1].split('\n## ', 1)[0]
    decision_lines = [line for line in decisions.splitlines() if line.startswith('|') and not re.match(r'^\|\s*:?-{2,}', line)]
    risk_lines = [line for line in risks.splitlines() if line.startswith('|') and not re.match(r'^\|\s*:?-{2,}', line)]
    if len(decision_lines) < 3:
        errors.append('status-update.md: expected at least two decision rows')
    if len(risk_lines) < 3:
        errors.append('status-update.md: expected at least two risk rows')
    for label, lines in (('decision', decision_lines[1:]), ('risk', risk_lines[1:])):
        for index, line in enumerate(lines, 1):
            cells = [cell.strip() for cell in line.strip('|').split('|')]
            owner_index = 2 if label == 'decision' else 3
            if len(cells) <= owner_index or not cells[owner_index]:
                errors.append(f'status-update.md: {label} row {index} has empty owner')
    for section, fields in (
        ('Decisions needed (owner and due date)', ('Owner role',)),
        ('Risks and mitigations (owner)', ('Owner role',)),
    ):
        body = status.split('## ' + section, 1)[-1].split('\n## ', 1)[0]
        if not any(re.search(r'\b' + re.escape(field) + r'\b', line, re.I) for line in body.splitlines() for field in fields):
            if 'Owner' not in body:
                errors.append(f'status-update.md: {section} must name an owner field')
    return errors


def main():
    if len(sys.argv) != 2:
        print('Usage: python check.py <packet-directory>')
        return 2
    errors = check(Path(sys.argv[1]))
    if errors:
        print('Stakeholder packet check failed:')
        for error in errors:
            print('- ' + error)
        return 1
    print('Stakeholder packet check passed: required sections, owners, and evidence fields present')
    return 0


if __name__ == '__main__':
    raise SystemExit(main())
