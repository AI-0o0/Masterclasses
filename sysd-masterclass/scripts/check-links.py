#!/usr/bin/env python3
from __future__ import annotations

import os
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
LINK = re.compile(r"!?\[[^\]]*\]\(\s*(?:<([^>]+)>|([^\s)]+))(?:\s+[^)]*)?\)")
HEADING = re.compile(r"^#{1,6}\s+(.+?)\s*#*\s*$", re.M)
HTML_ID = re.compile(r"<a\s+[^>]*id=[\"']([^\"']+)[\"'][^>]*>", re.I)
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


def slug(value: str) -> str:
    value = re.sub(r"<[^>]*>", "", value).strip().lower()
    value = re.sub(r"[^\w\- ]", "", value, flags=re.UNICODE)
    return re.sub(r"\s+", "-", value)


def outside_root(path: Path) -> bool:
    try:
        path.relative_to(ROOT)
    except ValueError:
        return True
    return False


def without_fenced_code(content: str) -> str:
    """Blank fenced blocks while preserving offsets and line numbers."""
    lines = content.splitlines(keepends=True)
    result: list[str] = []
    fence: tuple[str, int] | None = None
    for line in lines:
        marker = re.match(r"^ {0,3}(`{3,}|~{3,})", line)
        if fence is None:
            if marker:
                fence = (marker.group(1)[0], len(marker.group(1)))
                result.append("\n" if line.endswith("\n") else "")
            else:
                result.append(line)
        else:
            char, width = fence
            closing = re.match(
                rf"^ {{0,3}}{re.escape(char)}{{{width},}}\s*(?:\n)?$", line
            )
            result.append("\n" if line.endswith("\n") else "")
            if closing:
                fence = None
    return "".join(result)


errors: list[str] = []
files = markdown_files()
for source in files:
    content = source.read_text(encoding="utf-8")
    searchable = without_fenced_code(content)
    for match in LINK.finditer(searchable):
        destination = (match.group(1) or match.group(2) or "").strip()
        if not destination or destination.startswith(
            ("http://", "https://", "mailto:", "data:")
        ):
            continue
        target_text, _, fragment = destination.partition("#")
        target_text = target_text.split("?", 1)[0]
        if not target_text:
            target = source
        else:
            target = (source.parent / target_text).resolve()
        line = content.count("\n", 0, match.start()) + 1
        if outside_root(target):
            errors.append(
                f"{source.relative_to(ROOT)}:{line}: target escapes repository root: {destination}"
            )
            continue
        if not target.exists():
            errors.append(f"{source.relative_to(ROOT)}:{line}: missing {destination}")
            continue
        if fragment and target.is_file() and target.suffix.lower() == ".md":
            target_content = without_fenced_code(target.read_text(encoding="utf-8"))
            anchors = {slug(heading) for heading in HEADING.findall(target_content)}
            anchors.update(HTML_ID.findall(target_content))
            if fragment not in anchors:
                errors.append(
                    f"{source.relative_to(ROOT)}:{line}: missing anchor #{fragment} in {target.relative_to(ROOT)}"
                )
if errors:
    print("Broken relative links:", file=sys.stderr)
    print("\n".join(f"- {e}" for e in errors), file=sys.stderr)
    sys.exit(1)
print(f"Checked relative links in {len(files)} Markdown files.")
