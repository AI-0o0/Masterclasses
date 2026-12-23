#!/usr/bin/env python3
from __future__ import annotations

import os
import re
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
IGNORED_DIRS = {
    ".git",
    ".venv",
    "venv",
    "__pycache__",
    "node_modules",
    "build",
    "dist",
    "target",
}


def markdown_files() -> list[Path]:
    """Return authored Markdown while pruning dependency and build trees."""
    result: list[Path] = []
    for current, directories, names in os.walk(ROOT):
        directories[:] = sorted(
            name for name in directories if name not in IGNORED_DIRS
        )
        result.extend(
            Path(current) / name for name in names if name.lower().endswith(".md")
        )
    return sorted(result)


MMDC = shutil.which("mmdc")
local_mmdc = (
    ROOT / "node_modules" / ".bin" / ("mmdc.cmd" if sys.platform == "win32" else "mmdc")
)
if not MMDC and local_mmdc.is_file():
    MMDC = str(local_mmdc)
if not MMDC:
    npx = shutil.which("npx")
    if npx:
        resolved = subprocess.run(
            [
                npx,
                "--yes",
                "--package",
                "@mermaid-js/mermaid-cli@12.2.0",
                "-c",
                "command -v mmdc",
            ],
            text=True,
            capture_output=True,
            check=False,
        )
        if resolved.returncode == 0 and resolved.stdout.strip():
            MMDC = resolved.stdout.strip().splitlines()[-1]
if not MMDC:
    print(
        "UNVERIFIED: neither mmdc nor an npx-resolvable Mermaid CLI is available; diagrams were not parsed. See VERIFY_LOCALLY.md."
    )
    sys.exit(2)

diagrams = []
for path in markdown_files():
    content = path.read_text(encoding="utf-8")
    for index, match in enumerate(
        re.finditer(r"```mermaid\s*\n(.*?)\n```", content, flags=re.S), start=1
    ):
        diagrams.append((path, index, match.group(1)))
if not diagrams:
    print("FAIL: no Mermaid diagrams found", file=sys.stderr)
    sys.exit(1)
errors = []
with tempfile.TemporaryDirectory(prefix="sysd-mermaid-") as tmp:
    for number, (path, index, source) in enumerate(diagrams):
        inp = Path(tmp) / f"diagram-{number}.mmd"
        out = Path(tmp) / f"diagram-{number}.svg"
        inp.write_text(source + "\n", encoding="utf-8")
        result = subprocess.run(
            [MMDC, "-i", str(inp), "-o", str(out), "-q"], text=True, capture_output=True
        )
        if result.returncode:
            errors.append(
                f"{path.relative_to(ROOT)} diagram {index}: {result.stderr.strip()}"
            )
if errors:
    print("Mermaid validation failed:", file=sys.stderr)
    print("\n".join(f"- {e}" for e in errors), file=sys.stderr)
    sys.exit(1)
print(f"Parsed {len(diagrams)} Mermaid diagrams with mmdc.")
