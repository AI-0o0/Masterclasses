# Local verification notes

This file lists checks that remain blocked or incomplete. A skipped or unavailable check is unverified, never passed. Commands below assume the repository root and the prerequisites in `README.md`.

## Full course verification is blocked by missing content

The current repository has Units 00–03 and three labs, and no files for Units 04–41. Therefore the full curriculum gate is expected to fail until every planned chapter and lab exists. After completing the course, run:

```sh
make verify
```

Do not treat `make check` as proof that the missing course material exists. `make check` validates the files present now; `make verify` validates the complete planned course. The 2026-12-22 run completed all three lab suites, verified 76 calculations, checked links in 36 Markdown files, and then stopped at structure validation because Units 04–41 are still missing.

## Mermaid CLI and browser

The diagrams currently present were parsed in the audit environment with Mermaid CLI 12.2.0 and Puppeteer 25.19.0. A clean environment can install and run the pinned tooling with:

```sh
npm ci
npx puppeteer browsers install chrome-headless-shell
bash scripts/check-diagrams.sh
```

The checked-in lockfile pins the Node toolchain. The diagram check exits nonzero if no parser is available or any diagram cannot be rendered. It does not silently pass as unverified.

The lint gate runs ShellCheck. It uses a locally installed `shellcheck` command when available, otherwise it runs the digest-pinned `koalaman/shellcheck` image through Docker. Both paths were exercised in this audit.

## Runtime versions

The Python checks were run with Python 3.14.10. Python 3 minimum compatibility has not been declared or tested. Node.js 26.14.0 was used locally; package metadata declares Node.js >=22.13.0, which was not tested locally. To verify that declared lower bound in a clean environment, run:

```sh
node --version
npm --version
npm ci
npx puppeteer browsers install chrome-headless-shell
make check
```

Run those commands with Node.js 22.13.0 installed and report that exact version.

## Action workflow and issue template parsing

The workflow and issue templates are checked into `.github/`. The workflow is located inside this course directory, which is nested in a parent worktree in the audit environment. GitHub Actions will discover it after this directory becomes the root of its own repository. In this audit, `actionlint` and PyYAML parsed the workflow, both issue templates, and Dependabot configuration successfully.

```sh
go run github.com/rhysd/actionlint/cmd/actionlint@v1.7.8 .github/workflows/quality.yml
```

If the YAML parser checks are rerun, install PyYAML in an isolated environment first; it is not a repository dependency.

## Container checks

No Dockerfile or container configuration exists in the current course. Docker was available during discovery, so no container build check applies to this repository state.
