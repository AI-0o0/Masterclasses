"""Check final curriculum inventory and the case, capstone and interview contracts."""
import json
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def require(condition, message):
    if not condition:
        raise SystemExit(message)


def read(path):
    return path.read_text(encoding='utf8')


chapters = {}
for path in (ROOT / 'chapters').rglob('*.md'):
    match = re.search(r'^# Chapter (\d+):', read(path), re.M)
    if match:
        number = int(match[1])
        require(number not in chapters, f'Duplicate chapter {number}')
        chapters[number] = path
require(set(chapters) == set(range(36)), 'Expected chapters 0 through 35 exactly')
total = 0
for number in range(23, 36):
    lab, = (ROOT / 'labs').glob(f'ch{number}-*')
    solution = ROOT / 'solutions' / f'ch{number}'
    for path in [lab/'README.md',lab/'starter.py',lab/'expected-output.txt',lab/'tests'/f'test_ch{number}.py',
                 solution/'reference.py',solution/'decision.md']:
        require(path.is_file() and read(path).strip(), f'Missing deliverable: {path.name}')
    cases = json.loads(read(lab/'cases.json'))
    total += len(cases)
    require(len(cases) >= 3, f'Insufficient fixtures: {number}')
    exercises = list((ROOT/'exercises'/f'ch{number}').glob('*.md'))
    require(2 <= len(exercises) <= 4, f'Exercise count: {number}')
    for exercise in exercises:
        require((solution/f'exercise-{exercise.name}').is_file(), f'Missing answer: {exercise.name}')
    if 30 <= number <= 33:
        headings = re.findall('^## (.+)$',read(lab/'engagement.md'),re.M)
        require(len(headings)==15 and all('## '+h+'\n' in read(chapters[number]) for h in headings), f'Case framework: {number}')
capstone = read(ROOT/'capstone/northwind-engagement/README.md')
require(capstone.count('```mermaid') == 5, 'Capstone views')
require(len(re.findall(r'^\| [1-8] \|',capstone,re.M)) == 8, 'Capstone schedule')
bank = read(chapters[35]).split('## Practice bank: 30 prompts\n')[1].split('### Portfolio, levels')[0]
require(re.findall(r'^(\d+)\. ', bank, re.M) == list(map(str,range(1,31))), 'Interview bank numbering')
print(f'Inventory passed: chapters 0-35, {total} lab cases in 23-35, four case studies, five capstone views, 30 prompts')
