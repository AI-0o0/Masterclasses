#!/usr/bin/env python3
"""Check local targets and heading anchors in Markdown inline links."""
from __future__ import annotations

import re
import sys
from pathlib import Path
from urllib.parse import unquote, urlsplit

ROOT = Path(__file__).resolve().parent.parent
LINK = re.compile(r"(?<!!)[[^]]*]((<[^>]+>|[^s)]+)(?:s+[^)]*)?)")
HEADING = re.compile(r"^#{1,6}s+(.+?)s*#*s*$", re.MULTILINE)


def slug(text: str) -> str:
    text = text.replace(chr(96), "")
    text = re.sub(r"[*_]", "", text).strip().lower()
    text = re.sub(r"[^w -]", "", text, flags=re.UNICODE)
    return re.sub(r"s+", "-", text)


errors: list[str] = []
checked = 0
for source in sorted(ROOT.rglob("*.md")):
    if any(part in {"node_modules", "target", ".git"} for part in source.parts):
        continue
    content = source.read_text(encoding="utf-8")
    anchors: set[str] = set()
    for heading in HEADING.findall(content):
        base = slug(heading)
        anchor = base
        suffix = 1
        while anchor in anchors:
            anchor = f"{base}-{suffix}"
            suffix += 1
        anchors.add(anchor)
    for match in LINK.finditer(content):
        target = match.group(1).strip("<>")
        parsed = urlsplit(target)
        if parsed.scheme or target.startswith("//"):
            continue
        checked += 1
        raw_path = unquote(parsed.path)
        destination = source.parent / raw_path if raw_path else source
        if not destination.exists():
            errors.append(f"{source.relative_to(ROOT)}: missing target {target}")
            continue
        if destination.is_dir():
            destination = destination / "README.md"
        if parsed.fragment and destination.is_file():
            try:
                destination_text = destination.read_text(encoding="utf-8")
            except UnicodeDecodeError:
                errors.append(f"{source.relative_to(ROOT)}: non-text anchor target {target}")
                continue
            dest_anchors: set[str] = set()
            for heading in HEADING.findall(destination_text):
                base = slug(heading)
                anchor = base
                suffix = 1
                while anchor in dest_anchors:
                    anchor = f"{base}-{suffix}"
                    suffix += 1
                dest_anchors.add(anchor)
            if parsed.fragment not in dest_anchors:
                errors.append(f"{source.relative_to(ROOT)}: missing anchor {target}")

if errors:
    print("Markdown link check failed:
" + "
".join(errors), file=sys.stderr)
    raise SystemExit(1)
print(f"Checked {checked} local Markdown links")
