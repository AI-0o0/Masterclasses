#!/usr/bin/env python3
"""Check local Markdown links and inline code paths in repository documentation."""
from pathlib import Path
import re
import sys
import urllib.parse

ROOT = Path(__file__).resolve().parent.parent
IGNORE_PARTS = {".git", ".tools", ".worktrees"}
LINK = re.compile(r"!?\[[^]]*\]\(([^)]+)\)")
CODE_SPAN = re.compile(r"`([^`]+)`")
PATH_PREFIXES = (
    "chapters/",
    "projects/",
    "solutions/",
    "scripts/",
    "capstone/",
    "deploy/",
)


def markdown_files() -> list[Path]:
    return [
        path
        for path in ROOT.rglob("*.md")
        if not any(part in IGNORE_PARTS for part in path.relative_to(ROOT).parts)
    ]


def main() -> int:
    errors: list[str] = []
    link_count = 0
    code_path_count = 0
    for source in markdown_files():
        text = source.read_text(encoding="utf-8")
        for raw_target in LINK.findall(text):
            target = raw_target.strip().split(maxsplit=1)[0].strip("<>")
            if not target or target.startswith(("#", "http://", "https://", "mailto:")):
                continue
            path_text = urllib.parse.unquote(target.split("#", 1)[0])
            if not path_text:
                continue
            link_count += 1
            candidate = (source.parent / path_text).resolve()
            if not candidate.exists():
                errors.append(f"{source.relative_to(ROOT)}: broken link {path_text}")
        if "chapters" not in source.parts:
            continue
        for inline in CODE_SPAN.findall(text):
            candidate_text = inline.strip().removesuffix("/")
            if not candidate_text.startswith(PATH_PREFIXES):
                continue
            if any(marker in candidate_text for marker in ("<", ">", "*", "{", "}", "...")):
                continue
            code_path_count += 1
            if not (ROOT / candidate_text).exists():
                errors.append(f"{source.relative_to(ROOT)}: missing inline path {candidate_text}")
    print(f"checked {link_count} relative Markdown links and {code_path_count} inline repository paths")
    if errors:
        print("broken documentation references:", file=sys.stderr)
        print("\n".join(errors), file=sys.stderr)
        return 1
    print("documentation references: PASS")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
