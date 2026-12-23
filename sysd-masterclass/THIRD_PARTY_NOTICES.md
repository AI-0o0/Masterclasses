# Third-Party Notices

## Software dependencies

Course examples and labs use only the Python standard library. `requirements-dev.txt` contains pinned development tools for linting, strict type checking, and Python dependency auditing. `package.json` and `package-lock.json` declare Mermaid CLI 12.2.0 and Puppeteer 25.19.0 as development-only diagram-validation tools; these tools and their transitive packages are not runtime dependencies of course examples and are not vendored or redistributed.

The transitive npm tree was reviewed on 2026-12-22 using `npx --yes license-checker --summary` and `npx --yes license-checker --json`. The summary reported 191 packages: 116 MIT, 37 ISC, 21 Apache-2.0, 9 BSD-3-Clause, 2 OFL-1.1, and eight with other or compound license identifiers. The notable package metadata was: `@fontsource-variable/recursive` and `@fontsource/open-sans` (OFL-1.1); `@fortawesome/fontawesome-free` (CC-BY-4.0 AND OFL-1.1 AND MIT); `dompurify` (MPL-2.0 OR Apache-2.0); `elkjs` (EPL-2.0 OR GPL-3.0-or-later); `robust-predicates` (Unlicense); and `tslib` (0BSD). `khroma` metadata did not declare a license, although its installed license file began with the MIT license. These are transitive development dependencies. The font and icon license identifiers matter if their assets are copied or redistributed; no such assets are included in this repository. Re-run the review whenever the lockfile changes.

The locked Python development dependency set was reviewed on 2026-12-22 with `pip-licenses --format=json`, filtering the output to package names in `requirements-dev.txt` (33 packages). Metadata included MIT, Apache-2.0, BSD-2-Clause, BSD-3-Clause, Python Software Foundation licenses, and MPL-2.0. The notable Python entries were `certifi` and `pathspec` (MPL-2.0), and `packaging` (Apache-2.0 OR BSD-2-Clause). These are development-only tools and transitive dependencies, not code bundled into the course. Re-run the license review after changing the Python lockfile.

## Documentation and other material

- CODE_OF_CONDUCT.md is an original summary adapted from the Contributor Covenant, version 2.1 (https://www.contributor-covenant.org/version/2/1/code_of_conduct.html). Version 2.1 is licensed CC BY 4.0; this adaptation is also made available under CC BY 4.0. The full third-party text is not reproduced.
- SOURCES.md is a bibliography of works used for research and further reading. Bibliographic references and links are attribution; course explanations should remain original and must not reproduce substantial copyrighted passages, diagrams, or tables.

No third-party images, fonts, datasets, or binary assets are currently included. Re-audit this file whenever a dependency or asset is added.
