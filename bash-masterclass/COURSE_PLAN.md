# Bash Masterclass: course plan

Status: autonomous execution authorized; implementation remains partial. The plan describes the intended complete course, while [PROGRESS.md](PROGRESS.md) records the current files and verified evidence. Read [STYLE.md](STYLE.md) for writing and implementation conventions and [VERIFY_LOCALLY.md](VERIFY_LOCALLY.md) for platform checks not verified here.

## Outcome and fixed decisions

A learner who completes all chapters, exercises, and projects should be able to reason about shell parsing and process execution, use the Unix toolchain, and build safe, linted, tested operations automation at junior DevOps/SRE/backend level. Finishing the reading alone is not equivalent to achieving that outcome.

- Target Bash 4.4+ and GNU userland. All Bash entrypoints use `#!/usr/bin/env bash`. Dedicated portability work covers Bash 3.2 and POSIX sh, with dash verification when available.
- Use ShellCheck, shfmt with `-i 2 -ci`, and bats-core with bats-support and bats-assert.
- Production scripts use `set -uo pipefail` and explicit failure handling. Teach `set -e` thoroughly, including exceptions and its interaction with functions and substitutions.
- Use sourceable scripts, `main()`, usage and error helpers, arrays for commands, parsed configuration, guarded temporary directories, stderr logging, and documented exit codes. Never use `eval` in working solutions.
- Tests require no root, real fleet, remote API, or live systemd mutation. Inject command stubs through PATH; separately document real-service validation.
- Freeze Sentinel interfaces and build shared libraries before module workers start. An interface proposal in this plan is not the frozen contract.

## Delivery gates and ownership

The coordinator owns this file, STYLE.md, PROGRESS.md, README.md, VERIFY_LOCALLY.md, repository configuration, root Makefile/CI, and `scripts/`. Chapter workers may write only their assigned chapter, `projects/chNN-<slug>/`, and `solutions/chNN/`. The chosen chapter path is inside its part directory; this resolves the abbreviated `chapters/NN-*.md` ownership notation in the brief.

Before dispatch, the coordinator provides the worker with its row below, STYLE.md, the chapter/project templates, assigned theory entries, an explicit earlier-concepts list, and the project specification. The list contains only concepts accepted from prior waves; an earlier-numbered chapter being written concurrently is not assumed complete. Essential previews must be explained locally and linked forward.

Use independent Git branches/worktrees because this directory belongs to a parent repository. Scope every worker commit to `bash-masterclass/` and its owned paths. Never include sibling-course changes. Start from a coordinator integration commit containing shared conventions and harnesses. The coordinator reviews and merges chapter commits. Workers file cross-chapter issue notes instead of editing others' files.

The current agent capacity is four including the coordinator. Run at most three chapter/module workers at once, reserving audit/verifier turns as slots become available. A wave can contain several batches. Do not claim that all seven Sentinel module workers ran simultaneously.

| Gate | Planned work for the gate | Verification record |
| --- | --- | --- |
| Planning | Environment discovery, local tool bootstrap, COURSE_PLAN.md and STYLE.md | Record implementation status and evidence in PROGRESS.md |
| Wave 1 | Coordinator builds verification foundation; workers write Part I, ch00–ch05 | Verify, theory audit, and record implemented scope |
| Wave 2 | Part II, ch06–ch11 | Verify, theory audit, and record implemented scope |
| Wave 3 | Part III, ch12–ch15 | Verify, theory audit, and record implemented scope |
| Wave 4 | Part IV, ch16–ch19 | Verify and record implemented scope |
| Wave 5A | Coordinator writes ch20 specification and Sentinel contract; builds/tests shared libraries | Freeze and record contract/API version before module dispatch |
| Wave 5B | Seven module assignments in parallel batches against the frozen API | Integrate, verify, theory audit, consistency edit, final learner review |

The verifier reports failures to owners and never edits chapter content. The theory auditor checks each of the 22 topic sections against all five required elements. The final consistency editor reports terminology, links, format, and prerequisite defects; owners/coordinator make fixes and rerun affected checks. No item becomes done solely on a worker's report.

## Chapter map and learner effort

Hours include reading, experiments, tasks, testing, and the chapter project. Total estimate: **222–312 hours**, including 60–90 for Sentinel. Every chapter includes 2–4 tasks between concept sections, a complete project specification, a matching reference solution, a recap, five self-check questions, and further reading.

Paths are relative to the course root. In the table, `I`, `II`, `III`, and `IV` mean `chapters/part1-shell/`, `chapters/part2-scripting/`, `chapters/part3-robust/`, and `chapters/part4-automation/`. Project directories are `projects/chNN-<project slug>/`; examples, task solutions, and project solutions are in `solutions/chNN/{examples,tasks,project}/`.

| Ch / wave | Chapter file | Scope and theory ownership | Project slug and required behavior | Hours |
| --- | --- | --- | --- | --- |
| 00 / 1 | I `00-setup-and-tooling.md` | Linux/macOS/WSL; terminals; Bash installation; editor; CRLF; man/help/info/tldr; type versus which; shell/terminal/TTY/console; startup files (T01) | `environment-report`: report Bash/tool capabilities without installation side effects; missing tools are reported as data and do not fail the report | 5–7 |
| 01 / 1 | I `01-command-line-fluency.md` | Navigation; hierarchy; safe ls/cp/mv/rm; inodes, hard/symbolic links; less/head/tail -f; history/readline; aliases; PATH; all glob options (T04) | `filesystem-detective`: inspect a fixture tree, sizes, links, and permissions with deterministic reports | 6–8 |
| 02 / 1 | I `02-streams-pipes-redirection.md` | FDs and redirection (T09); concurrent pipelines, buffers, SIGPIPE and statuses (T10); tee; here-docs/strings; process substitution; filter composition | `log-slicer`: compose reproducible log filtering/counting pipelines; preserve stdout/stderr contracts | 6–8 |
| 03 / 1 | I `03-expansion-and-quoting.md` | Exact command-processing and expansion order (T02); quoting, positional argument boundaries and IFS (T03); at least 20 progressively harder output puzzles | `bug-museum`: diagnose and fix 20 separate expansion/quoting failures, with one regression assertion per failure | 10–14 |
| 04 / 1 | I `04-processes-signals-jobs.md` | Processes (T05), subshells (T07), job control (T13); environment inheritance preview; ps/top/kill; signal basics; exit status; wait and background children | `process-runner`: run a child with a timeout, report status, and forward termination without orphaning the managed child | 8–10 |
| 05 / 1 | I `05-permissions-and-users.md` | Users/groups; chmod/chown/umask; special bits; sudo; PATH hygiene; find -perm; ACL awareness; shebang/kernel execution (T20) | `permission-auditor`: inspect sandbox permissions and report risky modes without changing the host | 6–8 |
| 06 / 2 | II `06-first-scripts.md` | Arguments, shift, read, printf versus echo; usage/die; executable bit; getopts and manual long options; source guard; first bats test | `cli-template`: implement a documented argument parser with help, missing-value checks, usage errors, and initial tests | 6–8 |
| 07 / 2 | II `07-variables-expansion-arithmetic.md` | Variables/environment and dynamic scope (T06); parameter expansion (T14); integer arithmetic (T16); declare/local/readonly; source versus execute versus exec | `config-loader`: parse an allowlisted key=value format as data; validate values; apply defaults and overrides without sourcing or eval | 9–12 |
| 08 / 2 | II `08-control-flow-and-input.md` | if/case/for/while/until/select; statuses and conditional forms (T08); break/continue; safe file iteration; substitution/input and NUL processing (T18) | `file-organizer`: classify files safely, including spaces, newlines, and leading dashes, with dry-run and collision handling | 8–10 |
| 09 / 2 | II `09-functions-and-structure.md` | Functions/status versus stdout, local and dynamic scope, recursion, lookup, libraries and namespacing (T17); reusable source-guard structure | `ops-library`: reusable logging, arguments, and bounded retry interfaces; no source-time execution or caller option changes | 6–8 |
| 10 / 2 | II `10-arrays-and-command-construction.md` | Indexed/associative/sparse arrays, @ versus *, passing arrays, namerefs (T15); mapfile; command arrays; limits of Bash data structures | `inventory-report`: aggregate inventory data deterministically and construct external commands using arrays | 7–9 |
| 11 / 2 | II `11-text-processing.md` | BRE/ERE/PCRE and stream models (T19); grep, sed pattern/hold spaces, awk records/fields; cut/sort/uniq/tr/paste/join/comm; jq | `log-analyzer`: report status counts, error trends, and slow endpoints using awk/sed/jq against fixed fixtures | 10–14 |
| 12 / 3 | III `12-error-handling.md` | Strict-mode behavior and failure museum (T11); exit-code design; ERR; explicit handling; PIPESTATUS; retries/backoff; timeout; idempotency | `resilient-installer`: stage fixture artifacts, retry transient failures, verify results, and roll back an interrupted/failed install | 9–12 |
| 13 / 3 | III `13-traps-cleanup-concurrency.md` | All required signals/traps and inheritance (T12); cleanup; mktemp; flock; bounded job pools; &/wait; xargs -P; GNU parallel awareness; races | `batch-downloader`: bounded parallel downloads with lock protection, child cleanup, atomic outputs, and fake network tests | 10–14 |
| 14 / 3 | III `14-debugging-and-testing.md` | bash -n; xtrace/PS4/BASH_XTRACEFD; DEBUG; ShellCheck warnings SC2086/SC2046/SC2155/SC2164/SC2181; bats fixtures/stubs/stderr; coverage/kcov awareness | `legacy-test-suite`: characterize a legacy script, repair lint findings, and inject failures through PATH stubs | 8–12 |
| 15 / 3 | III `15-security-and-portability.md` | Security/injection/temp/secret/TOCTOU pitfalls (T21); Bash/GNU/BSD/POSIX portability (T22); dash checks; when to use Python/Go | `hardened-review`: assess and repair sandboxed vulnerable scripts, with threat notes and hostile-input regression tests | 10–14 |
| 16 / 4 | IV `16-files-archives-backups.md` | find -exec/-print0/-newer/-mtime; xargs; tar; gzip/zstd; rsync and --link-dest; checksums; atomic replacement; du/df; diff/patch | `snapshot-backup`: local hardlink snapshots with dry-run, checksum validation, and safe publication/retention | 10–14 |
| 17 / 4 | IV `17-networking-and-apis.md` | curl statuses/retries/timeouts/auth/--fail-with-body; jq; ssh config/keys/agent/ControlMaster/tunnels/quoting; scp/rsync; ss/dig/nc/openssl s_client; webhooks | `api-health-checker`: evaluate fixture HTTP responses, emit JSON, and deduplicate bounded webhook alerts using fakes | 10–14 |
| 18 / 4 | IV `18-scheduling-services-logs.md` | cron environment/MAILTO/locking; systemd services/timers; journalctl/logrotate; log design; one-shots/daemons; provisioning; make; Docker exec/PID 1 | `scheduled-report`: installable user-level report job examples with cron/systemd definitions and stubbed scheduler checks | 8–12 |
| 19 / 4 | IV `19-building-cli-tools.md` | Subcommands; config precedence; TTY/color; completion; man pages; PREFIX/DESTDIR/install; Makefile/tarballs; package-manager awareness; versions; GitHub Actions | `installable-cli`: package a multi-command tool with completion, man page, staging install/uninstall, and CI | 10–14 |
| 20 / 5 | IV `20-capstone-sentinel.md` | Integrate all accepted concepts into Sentinel, complete module specs, architecture/flow diagrams, milestone guide, and final acceptance | `sentinel`: learner project spec in projects/ch20-sentinel; canonical implementation in capstone/sentinel; mirrored reference tree in solutions/ch20/project verified for equality | 60–90 |

The Sentinel reference mirror contains real files, not a symlink shortcut. The coordinator integrates canonical module work and refreshes the mirror; a verification check rejects drift. No duplicate independent implementation is maintained.

## Prerequisites and early scaffolding

Teach in the requested order. Part I may need tiny functions, conditionals, cleanup traps, or argument printers to make a runnable experiment safe before Part II. Explain these locally in a labeled **Prerequisite preview**, link the owning later chapter, and state which behavior the learner needs now. Do not silently assume they understand arrays, regex, dynamic scope, or strict mode.

Chapter 00 provides a minimal argument/printf/status primer before script examples. The project's functional requirements may guide a learner through supplied, explained scaffolding. Full language teaching remains in Part II. Chapter 02 introduces pipeline status and pipefail locally before ch12's complete strict-mode treatment. Chapter 04 introduces signals and inheritance before the complete ch13/ch07 treatments. Chapter 06 previews input before the full ch08 treatment. Chapter 08 explains the minimal arrays/mapfile bridge needed for T18 and points forward to ch10.

## Mandatory theory coverage ledger

Each row is a dedicated named section in its owning chapter. Every row receives: **M**, a mental model with ASCII/Mermaid diagram; **P**, at least three increasing-difficulty output puzzles, each with a collapsed answer and step-by-step reasoning; **E**, a runnable experiment with captured evidence; **C**, a Common misconceptions callout; **Q**, 3–5 interview questions with model answers. A shared diagram or chapter quiz does not substitute for an individual topic's requirements. The expansion/quoting chapter contains at least 20 puzzles total while meeting both topics' minimums.

| ID | Owner / dedicated section | Required scope for auditor |
| --- | --- | --- |
| T01 | ch00 / What a shell is and how it starts | Shell/terminal/TTY/console; independent login and interactive dimensions; /etc/profile; first readable user login profile; ~/.bashrc; BASH_ENV; distribution-specific rc behavior; sh/bash/dash/zsh; POSIX versus extensions |
| T02 | ch03 / How Bash processes a command | Read/tokenize/parse; aliases during reading; expansion order: brace, tilde, parameter/command/arithmetic together, process substitution when supported at that stage, splitting, pathname expansion, quote removal; contexts/assignment exceptions; no reparsing expanded data as shell syntax |
| T03 | ch03 / Quoting and argument boundaries | Single/double/ANSI-C quotes; backslash; quoted variables; splitting/globbing; "$@"/"$*"/unquoted $@; IFS including unset/empty and whitespace/non-whitespace separators; zero arguments |
| T04 | ch01 / Globs and filename generation | Globs versus regex; unmatched patterns; extglob parse-time requirement; globstar/nullglob/failglob/dotglob; dotfiles and deterministic ordering |
| T05 | ch04 / Process lifecycle | fork/exec/wait conceptual model and Bash optimizations; PID/PPID; groups/sessions; zombies/orphans; exec builtin; $$/$!/$?/$BASHPID without hardcoded PIDs |
| T06 | ch07 / Variables and environment | Shell variables/exported copies; parent/child boundary; declare/local/readonly; dynamic scoping; source/execution/exec; temporary command environments |
| T07 | ch04 / Subshell boundaries | Parentheses, pipelines, command substitution, asynchronous commands; disappearing cd/assignments; pipeline while-read bug; lastpipe with job control disabled |
| T08 | ch08 / Statuses and conditional commands | 0 success; capture $? immediately; !; equal-precedence left-associative &&/||; a && b || c trap; test/[ versus [[ versus ((; strings/integers; patterns/regex and quoting |
| T09 | ch02 / File descriptors and redirection | 0/1/2; >, >>, <; descriptor duplication and left-to-right ordering; /dev/null; exec/custom descriptors; here-docs including <<- tabs; quoted delimiters; here-strings; tee; process substitution and /dev/fd |
| T10 | ch02 / Pipes and backpressure | Kernel buffers of implementation-dependent capacity; blocking/backpressure; concurrent processes; SIGPIPE/EPIPE; yes/head; PIPESTATUS capture; pipefail; no universal buffer-size claims |
| T11 | ch12 / Strict mode and explicit failure handling | -e/-u/pipefail independently; ignored -e contexts: if, loops' tests, &&/||, !, pipelines; functions called in tested contexts; assignments versus local masking; command substitution/inherit_errexit/POSIX mode; controversy and explicit handling |
| T12 | ch13 / Signals and traps | INT/TERM/HUP/KILL/PIPE/CHLD; EXIT/ERR/INT/TERM/DEBUG/RETURN; trap inheritance/reset, errtrace/functrace; cleanup; untrappable KILL; signal forwarding; child ownership; wait/$! |
| T13 | ch04 / Job control and sessions | jobs/fg/bg; foreground/background groups; terminal-delivered signals; disown/nohup/setsid; default noninteractive job-control behavior; explicit set -m caveat |
| T14 | ch07 / Parameter expansion as a language | :-/:=/:?/:+ with unset versus null; #/##/%/%% patterns; replacement; case conversion; substring/length; indirect expansion; @Q and Bash-version notes |
| T15 | ch10 / Arrays and namerefs | Indexed/associative; Bash 4+ requirement; sparse indices; @ versus *; empty elements; safe iteration; passing arrays; declare -n and aliasing hazards |
| T16 | ch07 / Arithmetic evaluation | $(( )) versus (( )) status; recursive variable evaluation and untrusted input; integer-only; base prefixes/08/10# validation; fixed-width overflow; awk/bc for fractions |
| T17 | ch09 / Functions and command lookup | Status versus stdout; local/dynamic scope; recursion; return/exit; aliases as read-time substitution; functions/builtins/hashed PATH search; type/command/builtin/hash |
| T18 | ch08 / Command substitution and lossless input | Trailing newline removal; read -r; IFS=; final non-newline line; while-read; mapfile/readarray; find -print0/xargs -0/read -d ''; file versus pipe; Bash variables cannot store NUL |
| T19 | ch11 / Text processing models | BRE/ERE/PCRE tool/implementation support; grep/sed/awk differences; newline-oriented streams; sed cycle/pattern/hold spaces; awk records/fields; regex versus literal data |
| T20 | ch05 / Permissions and script execution | UID/GID; mode bits/octal; directory semantics; umask; setuid/setgid/sticky; sudo/least privilege; PATH ordering/hijack; kernel shebang and env tradeoffs; script setuid caveats |
| T21 | ch15 / Security boundaries | Splitting/glob injection versus actual shell-syntax injection; eval; option injection/--; spaces/newlines; mktemp/races/symlinks; argv/history secrets; TOCTOU; curl-pipe-shell; safe sandbox exercises |
| T22 | ch15 / Portability boundaries | Bash 3.2/4.x/5.x features and feature detection; GNU/BSD sed -i/date/stat/readlink/xargs; POSIX mode versus actual sh portability; dash verification; choosing sh |

The auditor records M/P/E/C/Q individually for every ID in PROGRESS.md with section links and evidence paths. Nothing is pre-marked covered.

## Chapter template given to each worker

1. **Title and overview**: operational motivation and scope; prerequisites with backward/forward links.
2. **Learning objectives**: 4–8 observable skills.
3. **Concept sections**: fragile example first, robust replacement, exact captured output, and step-by-step explanation. Include a “Why the shell works this way” history/rationale subsection, Common mistakes and Idiomatic way callouts, and all M/P/E/C/Q elements for assigned theory topics. Use precise source references rather than invented historical claims.
4. **Mid-chapter tasks**: 2–4 tasks placed between concept sections. Each states title, scenario, requirements, example input/output, hint, Easy/Medium/Hard, and linked reference solution.
5. **Chapter project**: full specification using the template below; build guide supplies milestones/signatures/hints without inlining the solution.
6. **Recap**: 5–10 takeaways.
7. **Self-check quiz**: five questions, answers under details; at least one output prediction in Parts I–III.
8. **Further reading**: specific Bash manual sections, POSIX Shell Command Language sections, Wooledge FAQ/Pitfalls entries, ShellCheck wiki entries, man sections such as bash(1)/execve(2)/pipe(7), and applicable tool manuals. Identify reference-only material ahead of current prerequisites.

Every puzzle is registered as an executable example; hidden answers show real captured results. Include whitespace-visible rendering where plain output would be ambiguous.

## Project specification template and acceptance contract

Every chapter project and Sentinel must contain all of these, with no placeholder sections:

- Overview and learning goals tied to current and prior chapters.
- Numbered functional requirements, including --help/status 0, invalid options/status 2 and stderr usage, every operation, inputs, outputs, and failure behavior.
- Non-functional requirements: lint/format, no-root tests, filename safety, idempotency where relevant, explicit exit-code contract, deterministic behavior, resource bounds, and side-effect boundaries.
- Full file tree including scripts, libraries, tests, fixtures, docs, and configuration. The reference implementation matches the tree exactly; generated runtime/build artifacts are explicitly separate.
- A row for every file: responsibility; named function signatures with arguments, stdout/stderr, and return statuses; forbidden responsibilities. Data/docs list “no functions” with their schema/responsibility. No unspecified catch-all files.
- Ordered build milestones with hints and function signatures, rather than full solutions.
- Acceptance commands with captured expected output and the names/behaviors of bats tests to pass, including failure injection and hostile filenames where relevant.
- Two or three optional stretch goals, clearly outside required acceptance.
- Reference links into solutions/chNN/project; learner starter files expose TODOs clearly and are never mistaken for finished reference scripts.

For project progression, the chapter table fixes each project's purpose. Worker handoffs expand that purpose into the complete contract before implementation; the coordinator checks prerequisite use and interfaces. Learner workspaces contain README specs and honest starter files; reference solutions contain complete code/tests/fixtures/docs/config matching the specified tree.

## Planned verification architecture

The files below describe the intended complete-course harness. The current partial snapshot implements ShellCheck, shfmt, Bats, expected-output comparison, marked-snippet comparison, and documentation-link checks in `scripts/verify.sh`; it does not yet implement the TSV registries or all validation listed here.

`make lint test` is the single quality gate and invokes the same tools as scripts/verify.sh. The coordinator owns all shared harness files and manifests. Missing tools or missing registrations fail, rather than silently skipping required work.

| File | Required responsibility |
| --- | --- |
| scripts/verify.sh | Check dependencies; syntax-check all Bash/POSIX entrypoints appropriately; run ShellCheck, shfmt, bats, expected-output, snippet, contract/mirror, and registration checks; aggregate real statuses |
| scripts/check-expected.sh | Execute each registered example in an isolated controlled environment; compare stdout, stderr, and status; assert intentional failures separately; never bless output automatically |
| scripts/check-snippets.sh | Check every chapter shell block against its registered complete file or exact named source region; reject unmapped shell blocks and missing source files; validate transcript/output references |
| scripts/examples.tsv | Coordinator-maintained registry: ID, chapter, runner, shell, expected files, expected status, class, timeout, prerequisites; reject duplicate/unregistered examples |
| scripts/snippets.tsv | Coordinator-maintained mapping: chapter, block ID, source file, optional named region, kind; no fuzzy code matching |
| .shellcheckrc / .editorconfig | Bash target, source checking, LF/newline/UTF-8, two-space indentation; no blanket diagnostic exclusions |
| VERIFY_LOCALLY.md | Blocked capability, exact command(s), prerequisites, expected assertion, and explicit unverified status |

Example layout: `solutions/chNN/examples/<id>/run.sh`, `expected-output.txt`, `expected-stderr.txt`, `expected-status.txt`, plus declared fixtures. Empty output files are real zero-byte files. Commands producing variable host output get deterministic fixture experiments as well as clearly separate host-observation exercises. Golden outputs are captured from real runs, reviewed, and stored; failures are not normalized away.

Use a controlled temporary HOME, fixture working directory, LC_ALL=C, TZ=UTC, a documented PATH, bounded timeouts, and a clean Bash launch without user startup files. Do not leak BASH_ENV into ordinary examples; startup-file experiments opt in explicitly. Tests use fixed inputs/clock wrappers, observable synchronization instead of sleep races, and deterministic formatting. Output comparison includes stderr/status so a command cannot fail unnoticed while matching empty stdout.

Intentional bugs live in `bug-museum/` or `*.fail.sh`, excluded only from the production ShellCheck/shfmt gate; they still receive syntax checks unless syntax failure is the specific lesson, bounded execution, exact expected behavior, and tests asserting the failure. Every exclusion is registered and justified. Fixed counterparts pass the ordinary gate. Dangerous demos run only in guarded mktemp directories. Non-executable prose is never used to hide unverified executable examples.

Verify Bash 4.4 and 5.x when available. An installed modern Bash passing does not prove 4.4 compatibility. POSIX examples run under dash when available. Real Docker/systemd/cron/SSH/macOS checks remain explicitly unverified until executed with evidence. A passing stub is reported as a stub test.

## Sentinel wave: contract before implementation

Canonical tree: capstone/sentinel with bin/, lib/, libexec/, tests/{unit,integration,hostile,stubs,fixtures}/, docs/, config/, deploy/, completion/, man/, Makefile, Dockerfile, and CI integration. The full ch20 spec will enumerate every actual file and function; this plan does not pretend those interfaces are frozen already.

The coordinator first writes and versions docs/interface-contract.md with CLI grammar, options, config allowlist/types/defaults, wrapper APIs, library signatures, state-file schemas/versioning, permissions, log format, JSON schemas, lock names/order, time semantics, signal behavior, atomic publication, and failure/rollback contracts. Example config files are parsed as data and never sourced. Freeze the contract after review and shared-library tests, before assigning modules; record the version and commit in PROGRESS.md. Changes then require coordinator reconciliation and affected-owner review.

Fixed config precedence: built-ins < /etc/sentinel/sentinel.conf < ~/.config/sentinel/sentinel.conf < SENTINEL_* environment < CLI. Fixed statuses: 0 success, 1 runtime, 2 usage, 3 config, 4 precondition/lock, 5 verification, 10+ explicitly registered module-specific. Monitor's Nagios mode must have a documented adapter so its 0/1/2/3 meaning does not silently conflict with the general CLI contract.

The coordinator builds shared logging, argument helpers, config validation, flock locking, bounded retry/backoff/jitter, trap-stack cleanup, jq helpers, GNU date/time helpers, job pool, run/run_dry and external command wrappers, and the exit registry. Each library has unit tests and clear sourcing behavior. Modules depend only on stable documented APIs; do not duplicate competing helpers.

| Worker assignment | Required module behavior |
| --- | --- |
| backup | rsync --link-dest snapshots; include/exclude lists; atomic latest switch; checksum manifests; daily/weekly/monthly retention with date arithmetic; flock; dry-run; verify; safe restore/nonempty --force policy; optional established gpg/age hooks with explicit skipped status |
| deploy | Validate/extract artifact into releases; reject traversal and unsafe members; pre/post hooks; health check; atomic current switch; automatic/manual rollback; retention; lock and partial-failure cleanup |
| monitor | Disk/inode/load/memory/process/systemd/TCP/HTTP checks; config directory; table/JSON/Nagios output; latency/body matching; webhook retry/timeouts; alert dedup/rate state |
| logs | Policy-based size/age rotation, compression, pruning; streaming reports across plain/gzip rotations; top errors, rate buckets, slow endpoints, status histogram |
| fleet | Inventory parsing; safe ssh invocation and remote quoting; timeout; bounded pure-Bash job pool; per-host outputs/status aggregation; fail-fast with specified in-flight behavior |
| provision | Declarative package/file/mode/unit/user ensures; changed/ok/failed; idempotence; --check/diff; --root sandbox; adapters prevent host mutation during tests |
| doctor / packaging / docs | Tool/Bash/config/state-permission checks; selftest; installation targets; completion/man; examples for systemd/timers/cron; Docker harness; architecture/ADRs/threat model/runbook/rewrite note |

The dispatcher is thin and sources lib/ and source-guarded libexec/sentinel-<cmd> modules. All mutations support --dry-run; provision --check is its specified inspection mode. External effects use wrappers and PATH stubs. Commands use arrays; no eval, sourced configuration, path traversal, or credential logging. Timestamp uniqueness, manifest filename encoding (including newlines), same-filesystem atomic rename, symlink validation, and retention's calendar/timezone rules must be settled in the frozen contract.

### Capstone milestones

1. Conventions, threat boundaries, complete file tree, library skeleton, and draft contract.
2. Logging, argument parsing, configuration precedence/validation, exit registry, and unit tests.
3. Locking, bounded retry/jitter, cleanup/trap stack, GNU time wrappers, and deterministic test clock.
4. External command wrappers, dry-run rendering, PATH stubs, hostile fixtures, and contract/API freeze.
5. Backup snapshot staging, rsync hardlinks, locking, manifest creation, atomic latest publication.
6. Backup daily/weekly/monthly retention, verify, restore, and optional compression/encryption integration.
7. Deploy extraction validation, hooks, health checks, atomic activation, retention, and rollback.
8. Monitor checks, typed results, output schemas, webhook alerts, deduplication/rate limiting.
9. Logs rotation/compression/pruning and streaming analysis of rotated/gzipped inputs.
10. Fleet inventory, timeout/quoting contract, bounded fan-out, capture, aggregate statuses, fail-fast.
11. Provision parsed plans, sandbox root, ensure adapters, check/diff mode, idempotency tests.
12. Doctor/selftest, completion/man, PREFIX/DESTDIR staging, CI, deploy examples, operator docs.
13. Final failure-injection/hostile-input audit, full quality gate, consistency edit, and acceptance evidence.

Place these tasks between milestones: backup failure-mode analysis before retention work; lock/deploy race review before monitor; fleet quoting security review before provision; ShellCheck and hostile-input audit before final acceptance. Each has inputs, requirements, hint, difficulty, and a linked worked solution.

Required Mermaid diagrams show backup stage/verify/publish/failure flow, deploy activation/health/rollback flow, and fleet fan-out/fan-in. Architecture documentation additionally maps dispatcher, libraries, modules, state, and external boundaries.

Final acceptance requires every library unit suite, every module integration suite with stubs, and a hostile-input suite. Inject termination mid-backup and prove latest remains valid; fail deployment health and prove rollback; reject concurrent lock acquisition; test spaces/newlines/leading-dash filenames and malicious config/archive/inventory values. Verify make lint test, staged installation, help/status contracts, JSON schemas, dry-run side effects, docs/file inventory, reference-mirror equality, and CI declarations. Record real-host checks separately without calling skips passes.

## Final course acceptance

All 21 chapters and project/reference trees exist and meet their templates. All 22 theory rows have auditor-confirmed M/P/E/C/Q evidence. All runnable blocks are registered and verified, including at least 20 ch03 puzzles and 20 fixed bug-museum cases. Every owned working script passes the configured checks; intentional failures are separately asserted. No unfinished scaffold is counted as a reference solution.

README.md will contain the roadmap and hours above, prerequisites/tool bootstrap, Bash 4.4+/GNU target, verification commands, practical skills checklist, and a “can you explain” theory self-assessment for every topic ID. PROGRESS.md records worker paths, commits, actual commands/results, unresolved issues, and unverified capabilities. VERIFY_LOCALLY.md contains executable verification instructions for every remaining environmental gap. Final reports state both successful checks and material limits honestly.
