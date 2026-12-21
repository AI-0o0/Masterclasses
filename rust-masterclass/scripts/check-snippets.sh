#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
python3 - "$repo_root" <<'PY'
from pathlib import Path
import sys

root = Path(sys.argv[1])
chapters = sorted((root / "chapters").glob("*.md"))
example_sources = [
    path.read_text(encoding="utf-8").rstrip()
    for path in (root / "solutions").glob("ch*/examples/**/*.rs")
]
missing = []
for chapter in chapters:
    lines = chapter.read_text(encoding="utf-8").splitlines()
    inside = False
    block = []
    for line_number, line in enumerate(lines, 1):
        if not inside and line.strip() == "```rust":
            inside = True
            block = []
        elif inside and line.strip() == "```":
            source = "\n".join(block).rstrip()
            if source not in example_sources:
                missing.append(f"{chapter.relative_to(root)}:{line_number}: no exact source mirror under solutions/*/examples")
            inside = False
        elif inside:
            block.append(line)
    if inside:
        missing.append(f"{chapter.relative_to(root)}: unterminated Rust code fence")
if missing:
    print("\n".join(missing), file=sys.stderr)
    raise SystemExit(1)
print(f"Verified Rust source mirrors for {len(chapters)} chapter file(s).")
PY

