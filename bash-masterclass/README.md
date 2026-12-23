# Bash Masterclass

A hands-on course plan and partial set of Bash/Unix exercises for learning shell behavior, safe scripting, and operations automation.

**Status: incomplete course snapshot.** Chapter 00 and Chapter 02 are written and checked. Chapter 01 has selected example assets but no chapter text; Chapters 03–20 and the Sentinel capstone are not implemented. This repository is not yet the complete course described in [COURSE_PLAN.md](COURSE_PLAN.md).

## Tested baseline

The checked snapshot was run on GNU/Linux x86_64 with Bash 5.3.20, ShellCheck 0.12.0, shfmt 3.14.1, and bats-core 1.14.0 with bats-support 0.3.0 and bats-assert 2.2.4. The course's intended target is Bash 4.4 or newer, but Bash 4.4 itself has not been tested. The bootstrap script downloads pinned Linux x86_64 ShellCheck and shfmt artifacts and verifies their SHA-256 digests; it checks out the pinned Bats repositories. Other platforms need their native tools installed and have not been verified here.

## Setup and verification

Prerequisites on Linux x86_64: Bash 4.4+, Git, curl, tar, `sha256sum`, Make, and Python 3. From the repository root, run:

```console
$ bash scripts/bootstrap-tools.sh
version: 0.12.0
v3.14.1
Bats 1.14.0
$ export PATH="$PWD/.tools/bin:$PATH"
$ make check
```

The bootstrap output above is captured from a real run. `make check` runs ShellCheck, shfmt, Bats, example stdout/stderr/status comparisons, and marked chapter snippet checks. The current snapshot's verified gate reports 24 Bats tests, 44 example runners, and 29 marked snippets. The `.tools/` directory is ignored and is not committed.

For macOS, BSD, or another architecture, install compatible Bash, ShellCheck, shfmt, and Bats tools with the platform's trusted package manager, make the Bats libraries available on `BATS_LIB_PATH`, and run `make check`. This path is currently unverified. See [VERIFY_LOCALLY.md](VERIFY_LOCALLY.md) for the explicit gaps.

## Quick example

The Chapter 02 reference tool summarizes the included access-log fixture:

```console
$ bash solutions/ch02/project/bin/logslice.sh --level ERROR projects/ch02-log-pipeline/fixtures/access.log
endpoint count
/api 1
```

The fixture and output are deterministic and checked by Bats.

## Roadmap

The hours below include reading, experiments, tasks, and the planned chapter project. These are estimates for the complete course; only the status noted in the last column is available in this repository snapshot. Full scope and theory ownership are in [COURSE_PLAN.md](COURSE_PLAN.md).

| Chapter | Planned subject | Hours | Snapshot status |
| --- | --- | ---: | --- |
| 00 | Setup, tools, and what a shell is | 5–7 | Written and checked |
| 01 | Command-line fluency | 6–8 | Selected assets only |
| 02 | Streams, pipes, and redirection | 6–8 | Written and checked |
| 03 | Expansion and quoting | 10–14 | Planned |
| 04 | Processes, signals, and jobs | 8–10 | Planned |
| 05 | Permissions and users | 6–8 | Planned |
| 06 | First scripts | 6–8 | Planned |
| 07 | Variables, expansion, and arithmetic | 9–12 | Planned |
| 08 | Control flow and input | 8–10 | Planned |
| 09 | Functions and structure | 6–8 | Planned |
| 10 | Arrays and command construction | 7–9 | Planned |
| 11 | Text processing | 10–14 | Planned |
| 12 | Error handling | 9–12 | Planned |
| 13 | Traps, cleanup, and concurrency | 10–14 | Planned |
| 14 | Debugging and testing | 8–12 | Planned |
| 15 | Security and portability | 10–14 | Planned |
| 16 | Files, archives, and backups | 10–14 | Planned |
| 17 | Networking and APIs | 10–14 | Planned |
| 18 | Scheduling, services, and logs | 8–12 | Planned |
| 19 | Building CLI tools | 10–14 | Planned |
| 20 | Sentinel capstone | 60–90 | Planned |

Estimated total for the complete planned course: 222–312 hours.

## Current repository layout

- `chapters/part1-shell/`: the two written chapters.
- `projects/`: learner project workspaces that currently exist.
- `solutions/`: canonical example runners, expected output, tasks, and reference projects.
- `scripts/`: bootstrap and verification entry points.
- `STYLE.md`: writing and shell conventions.
- `PROGRESS.md`: current implementation and verification status.

## Skills checklist

The full competency checklist is planned, not achieved by this partial snapshot. A learner can use the two written chapters to practice distinguishing shell startup modes, identifying the current command type, tracing descriptor redirection, and reasoning about pipe status and backpressure. The remaining junior DevOps/SRE competencies are not taught here yet.

The intended theory self-assessment covers explaining each of the 22 topics in the [theory coverage ledger](COURSE_PLAN.md#mandatory-theory-coverage-ledger). Those topics include command expansion order, quoting and globbing, process lifecycle, environment inheritance, subshell boundaries, statuses and strict mode, traps, parameters and arrays, arithmetic, text processing, permissions, security, and portability. Most of those chapters have not been written.

## Configuration

There is no installed application or runtime configuration system in the current snapshot. `solutions/ch02/project/bin/logslice.sh` accepts `--level LEVEL FILE`; run it with `--help` for its usage text.

## Known limitations and unverified items

- Chapters 01 and 03–20 and the Sentinel implementation are absent or incomplete.
- Bash 4.4, Bash 3.2, macOS/BSD, and dash compatibility have not been tested.
- Docker service integration, real SSH hosts, systemd, cron, and live webhooks are not implemented or tested.
- The workflow YAML passed local actionlint, but a GitHub-hosted CI run has not occurred because no remote is configured.
- See [VERIFY_LOCALLY.md](VERIFY_LOCALLY.md) for exact checks and environmental limits.

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md). The local quality gate is `make check`.

## License

Course materials are available under the MIT License; see [LICENSE](LICENSE). Third-party audit tools are fetched at setup and are not bundled in the Git repository; see [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
