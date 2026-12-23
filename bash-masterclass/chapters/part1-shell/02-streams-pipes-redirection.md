# Chapter 02: Streams, Pipes, and Redirection

## 1. Overview

Unix commands communicate through byte streams. Bash connects these streams to terminals, files, pipes, and other processes using file descriptors. Once you understand that model, redirection order, missing output, and SIGPIPE become predictable. This chapter builds a deterministic access-log pipeline with bounded examples.

Target: Bash 4.4+ with GNU/Linux as the tested baseline. The learner should know ordinary command invocation and basic file operations from Chapter 01. Chapter 03 explains expansion order in depth.

## 2. Learning objectives

- Identify descriptors 0, 1, and 2 and describe their usual roles.
- Predict left-to-right redirection behavior and descriptor duplication.
- Use files, here-documents, here-strings, tee, custom FDs, and /dev/null.
- Explain kernel pipe buffering, concurrency, blocking, and SIGPIPE.
- Capture pipeline component statuses and choose a pipefail policy.
- Build a deterministic, streaming log-count pipeline.

## 3. File descriptors and redirection

A file descriptor (FD) is a small integer a process uses to refer to an open endpoint. By convention, FD 0 is standard input, FD 1 standard output, and FD 2 standard error. They are separate: diagnostics on FD 2 do not enter a pipe wired to FD 1.

```text
keyboard or upstream ──> process FD 0 (stdin)
process FD 1 (stdout) ──> terminal, file, or downstream pipe
process FD 2 (stderr) ──> terminal or independently redirected log
```

Bash applies redirections from left to right. With >out 2>&1, stdout first refers to out and stderr is then duplicated from that destination. With 2>&1 >out, stderr first copies the original stdout destination, then only stdout changes. A descriptor copy is a snapshot of an endpoint, not a live link to another FD.

### Runnable experiment: a custom descriptor

```bash
#!/usr/bin/env bash
# snippet: solutions/ch02/examples/fd-basics/run.sh
set -uo pipefail

tmp_dir=$(mktemp -d)
trap 'rm -rf -- "$tmp_dir"' EXIT
exec 3>"$tmp_dir/audit.log"
printf 'visible\n'
printf 'audit-line\n' >&3
exec 3>&-
printf 'audit='
cat -- "$tmp_dir/audit.log"
```

Real output from running this file:

```text
visible
audit=audit-line
```

Descriptor 3 is opened by a bare exec redirection in this same Bash process. The printf redirected with >&3 writes to the file. Closing descriptor 3 stops further use but does not remove the file. The exit trap removes only the private temporary directory. /dev/null is the discard device: sending output there discards bytes but still runs the command and preserves its exit status.

**Common misconceptions** — FD 3 is not inherently a log descriptor; the script assigns it a purpose. Stderr does not inherently mean a terminal. /dev/null does not make a failing program successful.

**Common mistakes:** redirecting only stdout while expecting diagnostics to disappear; leaving a custom descriptor open; combining streams in an unintended order.

**Idiomatic way:** reserve stdout for data, send diagnostics to stderr, and open/close a named custom descriptor only when a separate stream is needed.

**Why the shell works this way:** Unix processes use small descriptor numbers to read and write terminals, files, sockets, and pipes through a common interface. Bash configures this per-process descriptor table before running a command. Bare exec applies that configuration to the current shell.

### Predict the output 1 — merge both streams

```bash
#!/usr/bin/env bash
# snippet: solutions/ch02/examples/puzzle-01/run.sh
set -uo pipefail
tmp_dir=$(mktemp -d)
trap 'rm -rf -- "$tmp_dir"' EXIT
{
  printf 'A'
  printf 'B' >&2
} >"$tmp_dir/result" 2>&1
printf '%s\n' "$(cat -- "$tmp_dir/result")"
```

<details><summary>Answer and step-by-step reasoning</summary>

Output is AB. First >result points stdout to the file. Then 2>&1 copies that file destination to stderr. The first printf writes A to stdout and the second writes B to stderr, so the file contains AB. cat reads those bytes; the outer printf adds the newline.

</details>

### Predict the output 2 — duplicate first, then redirect

```bash
#!/usr/bin/env bash
# snippet: solutions/ch02/examples/puzzle-02/run.sh
set -uo pipefail
tmp_dir=$(mktemp -d)
trap 'rm -rf -- "$tmp_dir"' EXIT
{
  printf 'A'
  printf 'B' >&2
} 2>&1 >"$tmp_dir/result" 2>"$tmp_dir/error"
printf 'result=%s error=%s\n' "$(cat -- "$tmp_dir/result")" "$(cat -- "$tmp_dir/error")"
```

<details><summary>Answer and step-by-step reasoning</summary>

Output is result=A error=B. First stderr copies the original stdout endpoint. Then stdout is changed to result. Finally stderr is changed to error. The two printf operations therefore reach separate files, which the final printf reports.

</details>

### Predict the output 3 — descriptor lifetime

```bash
#!/usr/bin/env bash
# snippet: solutions/ch02/examples/puzzle-03/run.sh
set -uo pipefail
tmp_dir=$(mktemp -d)
trap 'rm -rf -- "$tmp_dir"' EXIT
exec 3>"$tmp_dir/log"
printf 'one\n' >&3
exec 3>&-
printf 'bytes=%s\n' "$(wc -c <"$tmp_dir/log")"
```

<details><summary>Answer and step-by-step reasoning</summary>

Output is bytes=4. The line contains three letters and one newline byte. Closing FD 3 closes the handle, not the file. wc therefore counts all four bytes in the file.

</details>

### Task 1 — separate data and an audit record

Extend the custom-FD exercise so rows go to stdout and a run summary goes to a file through an allocated descriptor.

- Requirements: close the descriptor, preserve row output, and require no root.
- Example input: two lines. Example output: the same two lines; audit file contains rows=2.
- Hint: a bare exec with a redirection changes the current shell's descriptor table.
- Difficulty: Easy.
- Reference: [fd-report task](../../solutions/ch02/tasks/fd-report.sh).

### Redirection order example

```bash
#!/usr/bin/env bash
# snippet: solutions/ch02/examples/redirection-order/run.sh
set -uo pipefail

tmp_dir=$(mktemp -d)
trap 'rm -rf -- "$tmp_dir"' EXIT
{
  printf 'out\n'
  printf 'err\n' >&2
} >"$tmp_dir/first" 2>&1
{
  printf 'out\n'
  printf 'err\n' >&2
} 2>&1 >"$tmp_dir/second" 2>"$tmp_dir/second-stderr"
printf 'first='
cat -- "$tmp_dir/first"
printf 'second='
cat -- "$tmp_dir/second"
printf 'second-stderr='
cat -- "$tmp_dir/second-stderr"
```

Captured output:

```text
first=out
err
second=out
second-stderr=err
```

The first block sends both streams to the first file. The next block duplicates the original stdout to stderr, then redirects stdout and stderr separately. Use >/dev/null 2>&1 to discard both streams in that order.

> **Warning** — > truncates a regular file when opened. Use a temp file and rename for important replacement; that atomic pattern appears in Chapter 16.

**Common mistakes:** swapping the redirect order; assuming > /dev/null suppresses stderr; treating redirects as an unordered list.

**Idiomatic way:** put the intended stdout destination before 2>&1 when both streams should converge; test unfamiliar order with separate temp files.

### Interview questions

1. **What differs between >out 2>&1 and 2>&1 >out?** In the first both descriptors end at out. In the second stderr retains the original stdout destination while stdout moves to out.
2. **What does >>log mean?** Open stdout's destination in append mode rather than truncating it.
3. **Does /dev/null change command status?** No, it discards bytes; the program still returns its status.
4. **What does exec 3>file without a command do?** It opens FD 3 in the current shell.

### Task 2 — trace the destination

Use the redirection-order reference and add a separate error file.

- Requirements: keep stdout and stderr separate and print each with a label.
- Example: a command emits data on stdout and problem on stderr; report out=data and err=problem.
- Hint: apply each redirect mentally from left to right.
- Difficulty: Medium.
- Reference: [redirect-order exercise](../../solutions/ch02/tasks/redirect-order.sh).

## 4. Here-documents, here-strings, and tee

A here-document supplies a text block to a command's stdin. Quoting the delimiter disables expansion in its body. The <<- form strips leading tab characters, not spaces. A here-string, <<< "$value", supplies the expanded value followed by a newline. tee reads stdin, writes a copy to one or more files, and forwards the stream to stdout.

### Runnable experiment

```bash
#!/usr/bin/env bash
# snippet: solutions/ch02/examples/heredoc-tee/run.sh
set -uo pipefail
tmp_dir=$(mktemp -d)
trap 'rm -rf -- "$tmp_dir"' EXIT
awk '$2 == "ERROR" { print $3 }' <<'LOGS' | tee "$tmp_dir/errors" | LC_ALL=C sort
2026-01-01 ERROR /api
2026-01-01 INFO /health
2026-01-02 ERROR /login
LOGS
printf 'saved=%s\n' "$(wc -l <"$tmp_dir/errors")"
```

Captured output:

```text
/api
/login
saved=2
```

The quoted LOGS marker makes the sample body literal. awk filters rows; tee saves the matching unsorted stream while forwarding it; sort provides stable lexical output. The temporary output lives in the directory created by mktemp, and the EXIT trap cleans it.

**Common misconceptions** — tee forwards data; it is not a terminal-only viewer. A here-document is shell syntax that supplies stdin, not a command substitution.

**Common mistakes:** expecting spaces to be stripped by <<-; using command substitution to store an arbitrarily large file; forgetting tee's output file is a side effect.

**Idiomatic way:** use a quoted delimiter for literal fixtures and a scoped temp directory for tee output.

**Why the shell works this way:** the shell collects here-document text before executing the command. tee is an ordinary filter process that copies each chunk to outputs as it reads it.

### Interview questions

1. **What does quoting a here-document delimiter change?** It disables parameter, command, and arithmetic expansion of body text.
2. **What does a here-string add?** It supplies one expanded string and a trailing newline as stdin.
3. **Why insert tee in a pipeline?** To save an intermediate stream and still forward it.

### Task 3 — inspect a filter stream

Adapt the linked reference to count the saved filtered rows and ensure the temp directory is always removed.

- Requirements: literal fixture, sorted matching endpoints, private temporary destination.
- Example input has matching endpoints /api and /login; output contains those two lines in order.
- Hint: put tee between filter and sort.
- Difficulty: Medium.
- Reference: [here-document and tee exercise](../../solutions/ch02/tasks/heredoc-filter.sh).

## 5. Pipes, buffering, and concurrent processes

For producer | consumer, Bash creates a kernel pipe and starts both commands. The producer writes bytes and the consumer reads them. The pipe buffer is finite: if the consumer is slow and the buffer fills, the producer blocks until space is available. That flow control is backpressure. If every reader closes while the writer continues, the writer gets SIGPIPE or a failed write. yes | head -n 1 ends because head reads one line and closes its read end.

```text
Bash starts both processes
producer --write--> [bounded kernel pipe] --read--> consumer
    |                    full: writer blocks                  |
    +<------ reader closes: writer sees SIGPIPE --------------+
```

Pipeline stages overlap in time. It is not equivalent to finishing the producer into shell memory and then starting the consumer. Streaming lets tools process data larger than memory, but terminal output from concurrent writers has no guaranteed whole-line ordering unless the program or pipeline provides it.

### Predict the output 4 — component status

```bash
#!/usr/bin/env bash
# snippet: solutions/ch02/examples/puzzle-04/run.sh
set -uo pipefail
false | true
parts=("${PIPESTATUS[@]}")
printf 'parts=%s,%s\n' "${parts[0]}" "${parts[1]}"
```

<details><summary>Answer and step-by-step reasoning</summary>

Output is parts=1,0. false exits 1; true exits 0. PIPESTATUS contains each stage's status immediately after the pipeline. The array assignment copies it before printf can overwrite it. Without pipefail, the overall pipeline status is the final stage's 0.

</details>

### Predict the output 5 — pipefail summary

```bash
#!/usr/bin/env bash
# snippet: solutions/ch02/examples/puzzle-05/run.sh
set -uo pipefail
set -o pipefail
false | true
pipeline_status=$?
printf 'status=%s\n' "$pipeline_status"
```

<details><summary>Answer and step-by-step reasoning</summary>

Output is status=1. false fails and true succeeds. pipefail makes a pipeline return the rightmost nonzero component status, which is 1 here. The assignment saves it before the next command.

</details>

### Predict the output 6 — an early-closing consumer

```bash
#!/usr/bin/env bash
# snippet: solutions/ch02/examples/puzzle-06/run.sh
set -uo pipefail
set +e
yes | head -n 1 >/dev/null
parts=("${PIPESTATUS[@]}")
printf 'parts=%s,%s\n' "${parts[0]}" "${parts[1]}"
```

<details><summary>Answer and step-by-step reasoning</summary>

On the recorded GNU/Linux run the output is parts=141,0. head exits successfully after one line. Its read end closes; yes then receives SIGPIPE, represented as 128 plus signal 13, or 141, on this run. Exact scheduling/platform behavior is not a portable output contract, so this is a Linux experiment rather than a cross-platform assertion.

</details>

**Common misconceptions** — A pipe is a bounded byte queue, not a temporary file. pipefail reports one summary status; PIPESTATUS holds per-command statuses. A producer can be expected to receive SIGPIPE when a consumer intentionally stops early.

**Common mistakes:** piping only stdout when stderr is relevant; reading PIPESTATUS after another command; treating status 141 as automatically an application bug.

**Idiomatic way:** select pipefail when upstream errors matter, copy PIPESTATUS immediately when diagnosing a pipeline, and explicitly account for early-closing consumers.

**Why the shell works this way:** the kernel pipe connects a writer endpoint to a reader endpoint and supplies bounded flow control. Bash starts pipeline commands concurrently and attaches the appropriate endpoints. It does not buffer all data in the shell.

### Interview questions

1. **Why can a writer block in a pipeline?** The bounded pipe buffer can fill until a reader consumes bytes.
2. **Why does yes | head terminate?** head closes the pipe after one line, so the writer encounters SIGPIPE.
3. **What does pipefail change?** The pipeline status is the rightmost nonzero stage status, or zero if all stages succeed.
4. **When do you copy PIPESTATUS?** Immediately after the pipeline, before another command changes it.

### Task 4 — find a failing stage

Report status for each of three stages in a deliberately small pipeline.

- Requirements: enable pipefail, preserve PIPESTATUS before any other command, and report all stage statuses.
- Example: false | true | true yields component statuses 1,0,0 and overall status 1.
- Hint: assignment to an array is itself a command, but it expands PIPESTATUS before the next command.
- Difficulty: Hard.
- Reference: [pipeline-status task](../../solutions/ch02/tasks/pipeline-status.sh).

## 6. Process substitution and /dev/fd

Bash process substitution, <(command) or >(command), exposes a process stream as a filename-like handle. On Linux the path often resembles /dev/fd/63. The handle is not necessarily a regular disk file. It allows a utility that accepts path operands to consume generated output without first writing a named output file. /dev/fd behavior varies by platform, and process substitution is a Bash extension.

### Runnable experiment

```bash
#!/usr/bin/env bash
# snippet: solutions/ch02/examples/process-substitution/run.sh
set -uo pipefail
LC_ALL=C sort -u <(printf 'beta\nalpha\n')
```

Captured output:

```text
alpha
beta
```

The printf process supplies a stream through the path and sort reads it. This differs from $(command), which captures text as a shell word and removes trailing newlines. Status/lifetime handling of a process-substitution producer requires care; its failure is not automatically the principal command's status.

**Common misconceptions** — A /dev/fd path need not persist after the command. Process substitution is not POSIX syntax.

**Common mistakes:** assuming the producer status is the main command status; assuming every operating system exposes Linux /dev/fd in the same way.

**Idiomatic way:** use process substitution when an operand must look like a file; manage status explicitly when the producer's success matters.

**Why the shell works this way:** Bash bridges an internal pipe to a file-like interface for programs whose interface expects path operands.

### Interview questions

1. **How does <(cmd) differ from $(cmd)?** It supplies a stream path; command substitution captures text into a word.
2. **Is the process-substitution path necessarily a regular file?** No, it commonly names a descriptor-backed endpoint.
3. **Is process substitution POSIX?** No; use a portable pipeline or temporary file when required.

## 7. Project: Log-slicing pipeline toolkit

### Overview and learning goals

Build a command-line tool to count endpoints from deterministic access-log fixtures. Practice stdin/file streams, awk filtering, stable sorting, CLI errors, and pipeline status. The format is intentionally four whitespace-delimited fields so the project focuses on streams rather than complex log syntax.

### Functional requirements

1. bin/logslice.sh --help prints usage and exits 0.
2. bin/logslice.sh FILE reads timestamp, level, endpoint, status rows and prints endpoint counts, descending by count, with a lexical endpoint tie-break.
3. bin/logslice.sh --level LEVEL FILE counts only matching second fields.
4. Missing or unreadable input exits 1 and writes a diagnostic to stderr.
5. Unknown options, missing option values, or wrong operand count exit 2 and write usage to stderr.
6. The checked fixture yields /api 3 and /health 2.
7. The implementation streams awk output to sort and uses an explicit pipeline status policy.

### Non-functional requirements

Bash 4.4+, no root, set -uo pipefail, quoted paths, ShellCheck-clean, and shfmt-clean with two-space indent and -ci. Filenames with spaces and a leading dash must work when preceded by --. Stdout remains data; diagnostics go to stderr.

### File tree

```text
solutions/ch02/project/
├── README.md
├── bin/logslice.sh
├── fixtures/access.log
└── tests/
    ├── test_logslice.bats
    └── test_logslice.sh
```

The learner project directory mirrors this exact tree.

### File contracts

| File | Interface and responsibility | Must not contain |
|---|---|---|
| bin/logslice.sh | usage() takes no args and prints usage; die() takes a message, diagnoses on stderr and exits 1; main() accepts CLI argv, emits report, and returns 0/1/2. | eval, privileged host changes, or parsing ls output. |
| fixtures/access.log | Five fixed rows of four whitespace-delimited fields. | Secrets or runtime-generated timestamps. |
| tests/test_logslice.bats | Bats black-box checks for help, output, filters, and invalid input. | Network or host/service dependencies. |
| tests/test_logslice.sh | Black-box test, no args; asserts output and option filtering, then prints one PASS line; nonzero on failure. | Network, host mutation or service dependencies. |
| README.md | Project contract, acceptance commands, and captured output. | Claims not verified by the project tests. |

### Build milestones

1. Write help and argument parsing; verify success and unknown-option status.
2. Add --level and --; reject missing/surplus operands.
3. Check readability and print failures to stderr.
4. Count endpoint fields with awk and sort deterministically.
5. Test the normal and filtered cases; then extend with a file whose name contains spaces and a leading dash.

### Acceptance commands

From the repository root:

```console
$ bash solutions/ch02/project/tests/test_logslice.sh
logslice tests: PASS
$ bash solutions/ch02/project/bin/logslice.sh --help
Usage: logslice.sh [--level LEVEL] FILE
Summarize whitespace-delimited ACCESS logs: timestamp level endpoint status.
```

The test verifies default report and ERROR filtering. Repository verification also runs ShellCheck, shfmt, example-output checks, and snippet equality.

### Stretch goals

- Add a status-code histogram from field four.
- Accept an explicit - operand to read stdin and document its behavior.
- Add an optional filtered-stream tee target.

### Reference solution

The exact reference implementation is [bin/logslice.sh](../../solutions/ch02/project/bin/logslice.sh); its executable acceptance test is [test_logslice.sh](../../solutions/ch02/project/tests/test_logslice.sh).

### Process-substitution predict-the-output puzzles

#### Puzzle 1

```bash
#!/usr/bin/env bash
# snippet: solutions/ch02/examples/puzzle-10/run.sh
set -uo pipefail
LC_ALL=C sort -u <(printf 'pear\napple\npear\n')
```

<details><summary>Answer and step-by-step reasoning</summary>

The output is `apple` followed by `pear`. Bash starts the printf producer and exposes its bytes through a file-like process-substitution path. sort reads that stream, removes duplicate pear, and emits lexical order.

</details>

#### Puzzle 2

```bash
#!/usr/bin/env bash
# snippet: solutions/ch02/examples/puzzle-11/run.sh
set -uo pipefail
if cmp -s <(printf 'same\n') <(printf 'same\n'); then
  printf 'equal\n'
fi
```

<details><summary>Answer and step-by-step reasoning</summary>

The output is `equal`. Each process substitution supplies one path to cmp. cmp reads both streams and exits zero because the bytes match; the branch prints equal.

</details>

#### Puzzle 3

```bash
#!/usr/bin/env bash
# snippet: solutions/ch02/examples/puzzle-12/run.sh
set -uo pipefail
comm -12 <(printf 'a\nb\nc\n') <(printf 'b\nc\nd\n')
```

<details><summary>Answer and step-by-step reasoning</summary>

The output is `b` then `c`. Each process substitution is a sorted stream. comm -12 suppresses columns one and three, leaving only lines present in both inputs.

</details>

**Process-substitution misconceptions** — The path does not mean the producer finished first or that the result is a durable file. The producer's status is not automatically the main command's status.

**Process-substitution interview questions**

1. **Why is `<(cmd)` useful with `diff` or `comm`?** Those utilities accept path operands, so Bash supplies each generated stream as a file-like path without an explicit temporary file.
2. **How should you handle a producer whose failure must fail the overall operation?** Use an explicit temporary file or another design where you can wait for and inspect the producer status; process substitution alone does not provide a simple main status channel.
3. **Why is this not a POSIX sh technique?** Process substitution is a Bash/Korn-style extension; portable sh code uses a pipeline or a named temporary file.

## 8. Recap

- FD 0, 1, and 2 conventionally mean stdin, stdout, and stderr.
- Redirections apply in sequence; 2>&1 copies the current FD 1 destination.
- Bare exec can alter the current shell's descriptors.
- Here-documents supply text, here-strings supply a word and newline, and tee forwards a copy.
- Pipes are finite kernel queues; concurrent readers and writers create backpressure.
- An early-closing consumer can cause SIGPIPE upstream.
- pipefail changes the overall status; PIPESTATUS exposes each stage and must be copied immediately.
- Process substitution exposes a stream through a file-like handle and is Bash-specific.

## 9. Self-check quiz

1. Which FD conventionally carries diagnostics?
2. Predict where output goes with >out 2>&1.
3. What differs in 2>&1 >out?
4. Why can yes | head -n 1 terminate?
5. When must PIPESTATUS be copied?

<details><summary>Quiz answers</summary>

1. FD 2, standard error.
2. FD 1 is directed to out, then FD 2 is duplicated there as well.
3. FD 2 copies the original FD 1 endpoint first; then only FD 1 moves to out.
4. head closes its read end after one line; the producer encounters SIGPIPE or a failed write.
5. In the next shell operation following the pipeline, before another command overwrites it.

</details>

## 10. Further reading

- GNU Bash Reference Manual, “Redirections,” “Pipelines,” and “Process Substitution.”
- POSIX.1-2024 Shell Command Language, “Pipelines” and “Redirection.”
- Bash FAQ and Pitfalls: mywiki.wooledge.org/BashFAQ and mywiki.wooledge.org/BashPitfalls; see pipeline discussions.
- ShellCheck wiki: SC2030 and SC2031 for pipeline subshell state, SC2181 for status checks.
- man 2 pipe, man 2 dup2, man 7 pipe, man 1 tee, man 1 sort, and Bash help exec.

