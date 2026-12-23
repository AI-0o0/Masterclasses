# Third-party notices

The repository does not bundle third-party runtime libraries. `scripts/bootstrap-tools.sh` downloads or checks out these audit/test tools into the ignored `.tools/` directory. Their upstream licenses remain with those projects; this course's MIT license does not relicense the tools.

| Tool | Pinned version | Upstream license | Use in this repository |
| --- | --- | --- | --- |
| ShellCheck | 0.12.0 | GNU GPL version 3 or later | Shell static analysis, fetched from the upstream release page and SHA-256 checked |
| shfmt | 3.14.1 | BSD 3-Clause | Shell formatting, fetched from the upstream release page and SHA-256 checked |
| bats-core | 1.14.0, commit `eb7f42f8d608ac693d7a4b67474f6714ea68cfc5` | MIT | Test runner, fetched from the tagged release and commit-verified |
| bats-support | 0.3.0, commit `24a72e14349690bcbf7c151b9d2d1cdd32d36eb1` | CC0 1.0 Universal | Bats test helpers, fetched from the tagged release and commit-verified |
| bats-assert | 2.2.4, commit `f1e9280eaae8f86cbe278a687e6ba755bc802c1a` | CC0 1.0 Universal | Bats assertions, fetched from the tagged release and commit-verified |
| actions/checkout | 4.2.2 commit `11bd71901bbe5b1630ceea73d27597364c9af683` | MIT | GitHub Actions source checkout, pinned by commit in the workflow |
| Contributor Covenant | 2.1 | Creative Commons Attribution 4.0 International (CC BY 4.0) | Adapted Code of Conduct text; attribution and project-specific reporting adaptation are in CODE_OF_CONDUCT.md |

License references checked against the tagged upstream projects: ShellCheck `LICENSE`, mvdan/sh `LICENSE`, bats-core `LICENSE.md`, bats-support `LICENSE`, bats-assert `LICENSE`, and actions/checkout `LICENSE`. The Contributor Covenant attribution and adaptation terms are recorded in CODE_OF_CONDUCT.md; the rest of the course remains under the MIT License.
