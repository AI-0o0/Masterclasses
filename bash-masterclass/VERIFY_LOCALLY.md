# Verification outside this environment

The final local run was performed on Linux x86_64 with Bash 5.3.20, ShellCheck 0.12.0, shfmt 3.14.1, and bats-core 1.14.0 (bats-support 0.3.0; bats-assert 2.2.4). `scripts/bootstrap-tools.sh` was tested from an isolated temporary directory and verifies SHA-256 hashes for its downloaded ShellCheck and shfmt artifacts. The repository's target is Bash 4.4+, but Bash 4.4 itself has not been tested.

## Clean clone install and check

On Linux x86_64, after cloning, run:

```console
$ bash scripts/bootstrap-tools.sh
$ export PATH="$PWD/.tools/bin:$PATH"
$ make check
```

The local bootstrap uses Git, curl, tar, sha256sum, and network access. The verification script also requires Python 3 for Markdown reference checks. For other platforms and architecture, use trusted platform packages for ShellCheck and shfmt and install the Bats libraries from their pinned upstream tags before running `make check`; that setup is not verified here.

## Unverified platform and integration checks

- **Bash 4.4 minimum:** with Bash 4.4 selected as `bash`, run `make check`; record `bash --version` first. Bash 4.4 is the intended minimum, but there are no results from this environment.
- **macOS/Bash 3.2 and BSD userland:** no complete portability chapter or automated compatibility matrix exists. On a macOS host, run `bash --version`, `make check`, and the examples under the system Bash; test BSD-specific manual cases as they are added.
- **POSIX `sh` and dash:** no `dash` binary is present. Once POSIX examples are added, run `dash -n PATH/TO/example.sh` and `dash PATH/TO/example.sh`; this snapshot contains no verified POSIX compatibility claim.
- **Docker:** `timeout 5 docker info --format '{{.ServerVersion}}'` returned status 124. There is no capstone Dockerfile in the snapshot. On a host with a daemon, run that command and build the future documented harness.
- **SSH, systemd, cron, and webhooks:** no live integration checks are implemented. Stubs or ordinary local commands do not prove those service integrations. Verify only after the corresponding chapters/modules exist, using a disposable SSH host and user-level service/scheduler configuration.
- **GitHub-hosted workflow:** `.github/workflows/quality.yml` passes actionlint locally, but no remote exists and the workflow was not executed by GitHub Actions. After publishing, inspect the first workflow run.
- **Dependency vulnerability audit:** this snapshot has no application dependency manifest. The bootstrapped tools are executables or test tooling, not application dependencies. Upstream release/tag pinning and artifact hashes were checked, but no automated vulnerability database audit was run. Re-evaluate tool releases and run the relevant scanner before a release.

These are written, unverified in this environment; they are not passes.
