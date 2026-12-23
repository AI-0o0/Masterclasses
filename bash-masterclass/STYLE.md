# Bash Masterclass: shared conventions

Status: active conventions for autonomous implementation and repository review. This is the worker contract for writing, examples, projects, and Sentinel; [PROGRESS.md](PROGRESS.md) records what has actually been implemented and verified.

## Writing and teaching

Write as a careful operations engineer teaching a programmer new to the shell. Explain what Bash does, in sequence, rather than giving rules without causes. Distinguish Bash syntax, builtins, external tools, kernel behavior, terminal behavior, and distribution policy. Do not claim the shell itself implements every external command or always forks for every operation.

Use realistic logs, deployments, backups, health checks, and file inventories. A complete treatment includes a runnable example, real captured output, practice, and a mental model. Show a fragile version first, demonstrate its actual failure in a sandbox, then explain the robust version. Keep the fragile file separate from production code. Avoid unexplained abbreviations, vague catch-all phrasing, invented flags, universal claims based on one host, and unsupported historical explanations.

Every chapter follows the template in COURSE_PLAN.md: overview, 4–8 objectives, concept sections with rationale, 2–4 interleaved tasks, project, 5–10 recap points, five self-check questions with hidden answers, and specific further reading. Tasks include requirements, example I/O, hint, difficulty, and a reference-solution link. Project specifications include every required field and every file's contract.

A **Prerequisite preview** explains any later concept used in scaffolding, limits the immediate learner obligation, and links forward. Do not use “you already know” for work in a chapter that has not been accepted. Safe harness scaffolding is explained rather than left as magic.

## Callouts and diagrams

Use Markdown blockquotes with these exact lead labels:

- `> **Tip**` for useful technique.
- `> **Warning**` for a concrete demonstrated hazard.
- `> **Rule of Thumb**` for a practical default with its limits.
- `> **Interview Question**` for a question followed by a model answer.
- `> **Portability**` for shell/tool/platform differences; include “unverified in this environment” where applicable.
- `> **Common mistakes**` for fragile usage and its observed failure.
- `> **Idiomatic way**` for the safe replacement and why it preserves intent.
- `> **Common misconceptions**` for false mental models and corrected explanations.
- `> **Prerequisite preview**` for an explained concept taught fully later.

Use ASCII in text fences or Mermaid in mermaid fences. Diagrams need labels and surrounding explanation. Each theory topic has its own model/diagram, three or more graded predictions, proving experiment, misconception callout, and 3–5 interview questions with answers. Do not count one chapter-wide item repeatedly for different topics.

Puzzles present code before the answer. Use `<details>` with a `<summary>Answer and reasoning</summary>`, a blank line, actual output, and numbered reasoning steps. Explain token/argument counts, statuses, stdout/stderr, and whitespace where relevant. Increase difficulty from one mechanism to interacting mechanisms. Exclude nondeterministic PIDs/timing from literal predictions; predict a relationship and assert it with a deterministic harness.

## Markdown, paths, and source registration

Use UTF-8, LF endings, a final newline, relative repository links, and unique descriptive headings. Number chapters 00–20. Examples and task solutions use the exact solutions/chNN/{examples,tasks,project} layout. Group chapter Markdown under its part directory.

Every fenced block has a language. Runnable Bash uses bash; POSIX examples use sh; captured transcripts use console; literal output/ASCII diagrams use text; configuration uses the correct language. Prompts appear only in console blocks. Never put a `$` prompt in copy-pasteable code. Do not use a fake ellipsis as runnable code.

Every runnable shell block is a complete, copy-pasteable program or command. For a block checked by the current snippet checker, place a `# snippet: solutions/chNN/examples/<id>/run.sh` marker inside the block and keep the block byte-for-byte equal to that source file. The current checker discovers these markers directly; it does not use a TSV registry or extract named regions. Console transcripts show only output captured from a real run. Store automated example stdout, stderr, and status in the corresponding example directory. Mark manual or interactive behavior unverified when the environment cannot prove it.

Each executable example has its own directory containing run.sh, expected-output.txt, expected-stderr.txt, expected-status.txt and declared fixtures. The coordinator owns the shared registries. Workers provide proposed rows in their handoff; they do not edit shared manifests.

Store stdout, stderr, and exit status separately. Use zero-byte expected files for empty streams. Never generate goldens as part of the ordinary verification run. Review output before accepting a new golden. A comparison failure must remain a failure until its cause is understood. Sort unordered data explicitly; do not sort output whose ordering is the lesson.

## Bash target and script structure

Production Bash scripts target 4.4+ and GNU tools, using `#!/usr/bin/env bash`. Runtime feature checks should issue a useful diagnostic when the required version is absent. Do not use 5.x-only syntax in an allegedly 4.4-compatible example. POSIX alternatives are explicitly labeled and use `#!/bin/sh`; run them with dash when available. Explain that `sh script.sh` ignores the Bash shebang.

Every executable script has a standard comment header immediately after its shebang: Description, Usage, Exit codes, and Dependencies. Provide --help/status 0. Invalid invocation prints diagnostic and usage to stderr and exits 2. Use meaningful documented nonzero runtime/precondition statuses. If an example demonstrates a special status contract, document it in its header and tests.

Use main() with the guard `[[ "${BASH_SOURCE[0]}" == "$0" ]]`. Enable `set -uo pipefail` for execution in the guard before calling main, so sourcing definitions for tests does not silently change caller shell options. Libraries define namespaced functions and may declare documented constants; they do not perform I/O, parse arguments, install traps, or exit at source time. A directly executable library provides help through a guarded main. POSIX examples have a separately documented execution/library pattern because BASH_SOURCE is a Bash extension.

Production entrypoints have usage() and die() helpers, or documented namespaced library equivalents. Logging uses stderr with levels. Functions return statuses, print intentional data to stdout, and do not exit a sourcing caller. Reserve exit for the entrypoint boundary. Prefer small functions with explicit inputs and narrow effects. Name public library functions with a stable prefix and document private helpers.

Standard-header/source-guard boilerplate may be outside a displayed teaching excerpt, but it exists in the linked runnable file. Pedagogical experiments whose subject is shell options, startup, exec, or exit may require a special driver; register and explain that exception. Never add strict settings that invalidate the behavior being taught.

## Variables, arguments, and commands

- Declare function variables local. Declare constants readonly after validating/determining their values. Avoid accidental exported globals, mutable unnamespaced globals, and global name collisions.
- Separate declaration from command substitution when its status matters: declaration builtins can mask a failed substitution. Explain the reason in the relevant chapter.
- Quote expansions by default. Pass arguments with "$@" and arrays with "\${array[@]}". Intentional pattern/regex/arithmetic contexts get a precise explanation instead of a blanket “always quote everything” claim.
- Prefer [[ ]] for Bash tests. Distinguish its pattern/regex rules from external test/[ and from arithmetic evaluation. Validate untrusted text before treating it as an arithmetic expression or array subscript.
- Use printf for data. A data value is an argument to a fixed format, never the format string. Do not rely on echo -e/-n behavior.
- Build external commands with arrays and invoke the array. Never build executable command strings or use eval in working code. Unquoted expansion usually causes splitting/globbing, not automatic reparsing of semicolons as shell grammar; explain actual command-injection paths accurately.
- Use -- before filename operands where supported. Tools that do not support -- need their documented alternative. Protect leading-dash paths with an appropriate ./ or absolute path when necessary. Do not invent -- support for every builtin.
- Preserve filenames with spaces, newlines, wildcards, and leading dashes. Do not parse ls. Use NUL delimiters for machine filename streams; Bash variables cannot hold NUL. Use `IFS= read -r` with a documented final-line policy for text records.
- Use getopts for suitable short options or an explicit long-option parser. Reject unknown options, missing values, invalid integers, and unexpected operands. Do not shift before checking availability under nounset.

## Failure handling and cleanup

The course default is set -uo pipefail with explicit status checks at critical operations. It is not a correctness proof. A failing command can be accidentally followed by success under this policy; check all operations whose failure affects validity or safety. Teach why -e can help in limited, understood contexts and why it is not a universal replacement for control flow.

Use `if command; then ... else ... fi` or explicit status capture. Do not overwrite $? before inspecting it. If ! is used, explain that the status inside the branch is the negated result; capture the original status using a different structure. Capture PIPESTATUS immediately, before another command changes it. Document pipelines in which SIGPIPE is expected.

Use mktemp for unpredictable temporary files/directories, check creation, and register cleanup with traps. A destructive demo must record and validate its sandbox boundary before deletion. Refuse empty paths, root, paths outside the recorded workspace, and symlink escapes. A textual prefix test alone is not sufficient to prove containment.

Cleanup preserves the original failure status, is idempotent, tolerates partial initialization, and handles only resources owned by the current invocation. Test early failure, normal exit, INT/TERM, child failure, and repeated cleanup. SIGKILL cannot trigger cleanup. Avoid claiming that a trap alone makes crash consistency guaranteed.

Track child PIDs explicitly, forward intended signals, and reap owned children with wait. Do not kill an unvalidated process group. Avoid depending on Bash 5.x wait features in 4.4 code. Use flock for advisory local locks; document lock scope/order, timeout, and filesystem assumptions.

Use atomic same-filesystem rename for publication after verifying staging contents. Specify behavior around symlinks and malicious archives. Validate all artifacts before making them current. Keep TOCTOU limits explicit; do not claim a check followed by an arbitrary path operation eliminates races.

## Security and external effects

No root required for any test. Use temporary fixture trees and a controlled PATH with stubs for ssh, curl, systemctl, rsync, and other effects. Restore test environment reliably; test stubs never fall through to real destructive commands. Source configuration as data through an allowlisted parser, never as shell code.

Do not place real secrets in examples, fixtures, CLI args, expected outputs, or debug logs. Discuss argv/history/process visibility and safer service-specific credential channels. Disable or redact tracing around secret handling. Demonstrate injection only with inert sandboxed markers. curl-pipe-shell is discussed and analyzed, never used as the bootstrap method.

Scripts expose dry-run where they mutate state; tests compare filesystem/state before and after dry-run. Quoted dry-run rendering is for human inspection, never a string to evaluate. Retry policies are bounded with retryable statuses, attempt limits, timeouts, and backoff. Fake time/randomness in tests where needed.

## Formatting and linting

The exact Bash formatter policy is shfmt -i 2 -ci; check mode uses `shfmt -d -i 2 -ci`. Use two spaces, no tabs in shell source except a verified here-doc tab lesson, and normal shfmt layout. Preserve formats needing literal tabs, such as Make recipes. All files use LF; CRLF failures belong in a byte-generated fixture.

Run bash -n on Bash files; POSIX syntax checking and dash execution are separate. ShellCheck runs with source following and the appropriate declared dialect. A suppression is narrow, adjacent to the affected line/block, names the diagnostic, and explains why it is safe for that demonstrated intent. Do not globally disable common warnings. Use ShellCheck-supported source directives for statically resolvable libraries and document justified dynamic-source exceptions.

The production lint/format gate includes scripts, libraries, test helpers/stubs, examples, task solutions, project solutions, and Sentinel. bats tests are linted/formatted with the tool versions' supported Bash/bats parsing and executed with bats; do not assume ordinary bash -n accepts the bats @test syntax. Third-party .tools code is outside authored-code lint scope; upstream provenance is recorded.

Intentional-bug files are separately registered and excluded from production lint/format as needed. Their failure behavior remains tested. A syntax-error lesson is explicitly classified and asserts its parse failure; all other failure demonstrations must parse. Unfinished learner starter files are clearly labeled incomplete rather than being claimed as working solutions.

## Tests and deterministic experiments

Use bats-core, bats-support, and bats-assert. setup/teardown create and remove per-test resources. Cover successful behavior, usage/status contracts, stderr, missing dependencies, hostile filenames, transient/permanent failures, cleanup, dry-run, and idempotency where relevant. Tests should verify useful behavior and failure boundaries rather than merely mirror lines of implementation.

Tests run with fixture HOME, LC_ALL=C, TZ=UTC, fixed data and deterministic wrappers. Do not depend on the user's shell startup files, credentials, locale, network, current date, or root. Restore PATH and shell options. Do not impose -e as a harness assumption on tests that teach its exceptions. The expected-output runner uses bounded clean subprocesses and checks stdout/stderr/status independently.

Concurrency tests synchronize using observable files/pipes/locks and bounded polling; do not assert exact timing or lucky scheduler order. Validate relationships between PIDs rather than literal PID values. Feature checks report missing optional dependencies as skipped/unverified; missing required dependencies fail the gate. A skip never counts as a pass.

Compatibility claims require evidence on the named version/platform. Stub tests prove the contract against a fake, not that real SSH/systemd/Docker works. Keep exact real-host commands in VERIFY_LOCALLY.md and separate them from no-root acceptance.

## Worker handoff and completion vocabulary

Workers report owned files and commit, actual commands with statuses and relevant real output, new example/snippet registry rows, expected-output artifacts, theory M/P/E/C/Q locations, unresolved issues, and everything unverified. Cross-chapter concerns go to the coordinator without editing the other chapter.

Use statuses “planned”, “in progress”, “written, awaiting verification”, “verified” and “written, unverified in this environment”. Only the independent verifier can advance an implementation checklist to verified. Theory and consistency acceptance also require their respective audits. The coordinator records evidence in PROGRESS.md after each completed unit.
