# Progress and Handoff

Last audited: 2026-12-22 (Africa/Cairo).

## Current status

The planned course has 42 units. Units 00–03 are present; Units 04–41 are not. Units 01–03 have standard-library labs; all four present chapters have calculation records and linked project/exercise answers. The Ledgerly capstone, other required labs, case studies, and most theory coverage remain unwritten. The course is incomplete and is not ready to be presented as a finished masterclass.

## Environment observed

| Tool | Observed version or result |
|---|---|
| Python | 3.14.10 |
| pytest | Not installed; repository tests use `unittest` |
| Node.js | 26.14.0 |
| npm | 12.2.3 |
| Mermaid CLI | 12.2.0 from the pinned npm lockfile |
| Puppeteer browser | `chrome-headless-shell` 158.0.8127.88 installed and used |
| GNU Make | 4.4.1 |
| Git | 2.56.1 |
| Docker | Engine 29.10.2 daemon responded; no Dockerfile or container workflow is present |
| Network | PyPI, npm registry, and GitHub returned HTTP 200 during discovery |

Python content uses only the standard library. Node tooling is used for Mermaid diagram validation. The package manifest declares Node.js >=22.13.0; local verification used Node.js 26.14.0.

## Current verification

The following commands passed on 2026-12-22:

- `python3 scripts/check-math.py` — `Verified 76 calculations across 11 files.`
- `python3 scripts/check-links.py` — `Checked relative links in 36 Markdown files.`
- `python3 scripts/check-structure.py --present` — `Structure passed for 4 present chapter(s).`
- `bash scripts/check-diagrams.sh` — `Parsed 20 Mermaid diagrams with mmdc.`
- `PATH=/tmp/sysd-audit-venv/bin:$PATH make check` — passed ShellCheck, Ruff lint/format, strict mypy for root tools and each lab, Python compilation, all 31 Python tests, deterministic output for all three labs, 76 checked calculations across 11 files, 36 Markdown links, structure for all four present chapters, 20 Mermaid diagrams, npm audit (0 vulnerabilities), and pip-audit (no known vulnerabilities). The isolated virtual environment was used because the system Python is externally managed.

The full gate, `make verify`, ran all three lab suites (17 tests total), verified calculations, passed all 14 repository-verifier tests and checked 36 Markdown links. It then failed at the structure gate because chapter files for Units 04–41 are missing. This is an expected incomplete-curriculum failure; it is not a full pass. Do not mark missing units complete based on the present-content gate. The publication-readiness findings are recorded in `AUDIT_REPORT.md`.

## Authoring guidance

1. Continue in curriculum order, beginning with Unit 04 Scalability Basics.
2. For each unit, write the chapter, model answers, project/model design, calculation records, and required executable lab before marking it complete.
3. Cite factual claims using exact entries in `SOURCES.md`; label scenario figures as assumptions and state units and derivations.
4. Run `make check` after each unit. Run `make verify` when the complete 42-unit curriculum is present.
5. Keep edits scoped to this course directory and never include sibling masterclasses or generated output.
