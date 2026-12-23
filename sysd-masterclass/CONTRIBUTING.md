# Contributing

Thanks for helping improve the System Design Masterclass. The repository is an incomplete work in progress: Units 00–03 and three labs are present; Units 04–41 and most planned labs and projects are not yet authored. Check COURSE_PLAN.md and PROGRESS.md before choosing work.

## Requirements

- Python 3.14.10 was exercised for this audit. Course labs use the standard library; repository lint, type-check, and dependency-audit commands use the pinned packages in `requirements-dev.txt`.
- Bash for repository scripts.
- Node.js/npm only when validating Mermaid diagrams with Mermaid CLI.
- ShellCheck, or Docker with a working daemon for the pinned ShellCheck container fallback.
- make for the documented one-command checks.

Do not add runtime dependencies to labs unless the course requirements and license review are updated.

## Local workflow

From the repository root, install the pinned Python and Mermaid tooling and browser, then run the present-content quality gate:

    python3 -m venv .venv
    . .venv/bin/activate
    python -m pip install --require-hashes -r requirements-dev.txt
    npm ci
    npx puppeteer browsers install chrome-headless-shell
    make check

`make verify` is the full 42-unit completeness gate and currently fails because Units 04–41 and most labs are missing. Do not mark missing content complete to make that command pass. Run underlying checks individually when debugging:

    python3 scripts/check-math.py
    bash scripts/check-links.sh
    bash scripts/check-structure.sh --chapter 0
    bash scripts/check-diagrams.sh

As chapters are added, every lab must provide a README.md, standard-library main.py, tests/test_*.py, and deterministic expected-output.txt. Use fixed random seeds. Run a lab's tests from the lab directory with python3 -m unittest discover -s tests -v; run the lab with python3 main.py and compare the output with the fixture. make check is the quality gate; only report checks that actually ran.

## Content changes

Follow STYLE.md and COURSE_PLAN.md. Keep chapter numbering and case-study heading order exact. Put each checked estimate in calc/ and link it from the prose. Cite factual claims about real systems with an exact source entry in SOURCES.md; mark scenario figures as assumptions. Avoid long quotations and copied diagrams. Use original explanations and examples.

Keep edits focused. Do not include generated caches, browser downloads, node_modules, build output, or unrelated files. A pull request should describe the user-facing learning change, list checks with observed results, and identify any unverified item.

## Licensing

Unless a file says otherwise, original course material is available under the MIT License in LICENSE. Third-party material must retain its own attribution and license notice; see THIRD_PARTY_NOTICES.md. By submitting a contribution, you confirm you have the right to submit it under the repository license.
