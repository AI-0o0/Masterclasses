#!/bin/sh
set -eu
repo_root="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
python3 - "$repo_root" <<'PY'
from pathlib import Path
import re
import subprocess
import sys

root = Path(sys.argv[1])
manifest = root / "scripts/snippet-map.tsv"
mapping = {}
for line in manifest.read_text().splitlines():
    chapter, ordinal, relative = line.split("\t", 2)
    mapping.setdefault(chapter, {})[int(ordinal)] = relative
errors = []
for path in sorted((root / "chapters").glob("*.md")):
    chapter = path.name.split("-", 1)[0]
    snippets = re.findall(r"^~~~go\s*\n(.*?)^~~~\s*$", path.read_text(), re.MULTILINE | re.DOTALL)
    entries = mapping.get(chapter, {})
    if sorted(entries) != list(range(1, len(snippets) + 1)):
        errors.append(f"{path.name}: {len(snippets)} Go blocks, mapped ordinals {sorted(entries)}")
        continue
    for ordinal, snippet in enumerate(snippets, 1):
        source_path = root / entries[ordinal]
        if not source_path.is_file():
            errors.append(f"{path.name} block {ordinal}: missing {entries[ordinal]}")
        else:
            snippet_fmt = subprocess.run(["gofmt"], input=snippet, text=True, capture_output=True, check=True).stdout
            source_fmt = subprocess.run(["gofmt"], input=source_path.read_text(), text=True, capture_output=True, check=True).stdout
            if source_fmt != snippet_fmt:
                errors.append(f"{path.name} block {ordinal}: source differs from {entries[ordinal]}")
if errors:
    print("Snippet mirror check failed:\n" + "\n".join(errors), file=sys.stderr)
    raise SystemExit(1)
print("All fenced Go snippets match their mapped solution files")
PY
