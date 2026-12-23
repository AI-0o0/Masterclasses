#!/usr/bin/env bash
set -euo pipefail
root_dir="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root_dir"
python3 - <<'PY'
from pathlib import Path
import re
import sys

chapter_root = Path("chapters")
marker = re.compile(r"^<!-- source-file: (.+) -->$")
checked = 0
errors = []

for chapter in sorted(chapter_root.rglob("*.md")):
    lines = chapter.read_text(encoding="utf-8").splitlines()
    index = 0
    while index < len(lines):
        match = marker.match(lines[index])
        if not match:
            index += 1
            continue
        source = Path(match.group(1))
        index += 1
        while index < len(lines) and not lines[index].strip():
            index += 1
        if index >= len(lines):
            errors.append(f"{chapter}: source marker is not followed by a labeled code block")
            continue
        fence = lines[index][:3]
        if (
            fence not in ("~~~", chr(96) * 3)
            or len(lines[index]) <= 3
            or not re.fullmatch(r"[A-Za-z0-9_-]+", lines[index][3:])
        ):
            errors.append(f"{chapter}: source marker is not followed by a labeled code block")
            continue
        index += 1
        block = []
        while index < len(lines) and lines[index] != fence:
            block.append(lines[index])
            index += 1
        if index == len(lines):
            errors.append(f"{chapter}: unclosed code fence for {source}")
            break
        index += 1
        if not source.is_file():
            errors.append(f"{chapter}: missing source file {source}")
            continue
        expected = source.read_text(encoding="utf-8").rstrip()
        actual = chr(10).join(block).rstrip()
        if actual != expected:
            errors.append(f"{chapter}: code block differs from {source}")
        else:
            checked += 1

if errors:
    print(*errors, sep=chr(10), file=sys.stderr)
    sys.exit(1)
print(f"Verified {checked} chapter snippets against solution files.")
PY
