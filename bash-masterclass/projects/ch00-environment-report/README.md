# Project: Environment report

Build and explain a small Bash command that reports its shell context and selected tool availability. The files in this directory are a runnable teaching baseline: inspect their behavior and tests, then implement the requirements below yourself in a copy of this directory. The reference implementation is in `../../solutions/ch00/project/`.

## Goals

- Distinguish Bash version, interactive mode, and login mode.
- Report availability without installing tools or contacting the network.
- Provide predictable help, usage errors, and source-safe behavior.
- Test output and status with Bats without assuming fixed tool versions.

## Functional requirements

1. `bin/environment-report --help` prints one usage line and exits 0.
2. No arguments prints `bash_version`, `interactive`, `login_shell`, and availability for `awk`, `jq`, `shellcheck`, `shfmt`, and `bats`.
3. Unknown arguments print usage to stderr and exit 2.
4. Sourcing the file defines its functions without producing output or running the report.
5. A missing tool is printed as `name=missing`; it does not fail the whole report.

## Files

- `bin/environment-report` defines `usage()` and `main(argv)`. It must not require root or access the network.
- `tests/environment-report.bats` covers help, invalid arguments, required output keys, and sourcing.
- This README records the exercise and the exact acceptance commands.

## Build milestones

1. Read the script and identify which checks concern shell mode and which concern the terminal.
2. Implement `usage()` and the guarded `main()` entry point.
3. Add safe tool discovery using `command -v`.
4. Add Bats checks for stdout, stderr, statuses, and source behavior.
5. Run the acceptance commands from the repository root.

## Acceptance commands

```bash
bash projects/ch00-environment-report/bin/environment-report --help
BATS_LIB_PATH="$PWD/.tools" .tools/bats-core/bin/bats projects/ch00-environment-report/tests/environment-report.bats
```

Help must print `Usage: environment-report [--help]` and return 0. The Bats suite must pass without assuming particular versions or installed optional tools. For the course-wide quality gate, run `make check`.

## Optional extensions

- Add JSON output and validate it with `jq` when available.
- Add `--require TOOL` with a distinct documented status when the tool is missing.
- Report the resolved path for present tools while preserving safe output for unusual paths.
