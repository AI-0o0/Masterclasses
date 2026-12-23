# Chapter 00: Setup, tools, and what a shell is

## 1. Overview

This chapter establishes the vocabulary and tool setup needed to reason about shell behavior. A shell is only one part of a command-line session: whether it has a terminal, whether it is interactive, and how it was invoked affect startup files and behavior. These distinctions matter in terminals, CI jobs, services, and cron. The examples target Bash 4.4+, and were run here with Bash 5.3.20 on Linux.

## 2. Learning objectives

- Distinguish a shell, terminal emulator, TTY, and system console.
- Determine independently whether Bash is interactive and a login shell.
- Predict the common Bash startup-file selection rules.
- Explain the relationship between sh, Bash, dash, zsh, and POSIX shell.
- Identify when Bash extensions make a script nonportable.
- Find builtins, executables, documentation, and course tooling.

## 3. Concepts

### Topic 1 — Shell, terminal, TTY, and console

A shell is a program that interprets shell language and requests operating-system work. A terminal emulator is a user-facing program that provides a terminal interface. A TTY is the operating-system terminal device interface. A graphical terminal normally uses a pseudo-terminal (PTY). A system console is a physical or virtual machine console. Bash can run without any terminal, with input and output attached to files or pipes.

```mermaid
flowchart LR
  U[User] --> T[Terminal emulator]
  T <-- PTY --> K[Kernel TTY interface]
  K --> B[Bash process]
  B --> C[Commands]
  U -. direct or virtual console .-> K
```

The test [[ -t 0 ]] asks whether stdin is a terminal. It does not ask whether Bash is interactive. The interactive option appears as i in $-. Keep these tests separate.

The runnable shell-context experiment prints the current program identity, interactive state, and stdin terminal state.

```bash
#!/usr/bin/env bash
# snippet: solutions/ch00/examples/shell-context/run.sh
# Description: Observe independent Bash mode and descriptor state.
# Usage: run.sh [--help]
# Exit codes: 0 success; 1 experiment failure; 2 usage error.
usage() {
  printf 'Usage: run.sh [--help]\n'
}
die() {
  printf 'ERROR: %s\n' "$1" >&2
  return 1
}
main() {
  if (($#)); then
    if [[ $# == 1 && $1 == --help ]]; then
      usage
      return 0
    fi
    usage >&2
    return 2
  fi
  printf 'program=bash\n'
  if [[ $- == *i* ]]; then printf 'interactive=yes\n'; else printf 'interactive=no\n'; fi
  # This check inspects stdin, not the controlling terminal.
  if [[ -t 0 ]]; then printf 'stdin-is-tty=yes\n'; else printf 'stdin-is-tty=no\n'; fi </dev/null
}
if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
  set -uo pipefail
  export LC_ALL=C
  main "$@"
fi
```

```text
program=bash
interactive=no
stdin-is-tty=no
```

#### Predict the output 1 — TTY state

Predict the runner’s stdout before opening the answer.

```bash
#!/usr/bin/env bash
# snippet: solutions/ch00/examples/context-p1/run.sh
# Description: Test stdin deliberately redirected away from a terminal.
# Usage: run.sh [--help]
# Exit codes: 0 success; 1 experiment failure; 2 usage error.
usage() {
  printf 'Usage: run.sh [--help]\n'
}
die() {
  printf 'ERROR: %s\n' "$1" >&2
  return 1
}
main() {
  if (($#)); then
    if [[ $# == 1 && $1 == --help ]]; then
      usage
      return 0
    fi
    usage >&2
    return 2
  fi
  if [[ -t 0 ]]; then printf 'stdin=tty\n'; else printf 'stdin=not-tty\n'; fi </dev/null
}
if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
  set -uo pipefail
  export LC_ALL=C
  main "$@"
fi
```

<details>
<summary>Answer and reasoning</summary>

```text
stdin=not-tty
```
</details>

The harness supplies redirected stdin, so file descriptor zero is not a terminal. Bash still executes the script, but [[ -t 0 ]] is false and selects the not-tty branch.

#### Predict the output 2 — Child interactivity

Predict the runner’s stdout before opening the answer.

```bash
#!/usr/bin/env bash
# snippet: solutions/ch00/examples/context-p2/run.sh
# Description: A command-string child is noninteractive.
# Usage: run.sh [--help]
# Exit codes: 0 success; 1 experiment failure; 2 usage error.
usage() {
  printf 'Usage: run.sh [--help]\n'
}
die() {
  printf 'ERROR: %s\n' "$1" >&2
  return 1
}
main() {
  if (($#)); then
    if [[ $# == 1 && $1 == --help ]]; then
      usage
      return 0
    fi
    usage >&2
    return 2
  fi
  # shellcheck disable=SC2016 # Expand option flags in the child, not here.
  "$BASH" --noprofile --norc -c 'if [[ $- == *i* ]]; then printf "child=interactive\n"; else printf "child=noninteractive\n"; fi'
}
if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
  set -uo pipefail
  export LC_ALL=C
  main "$@"
fi
```

<details>
<summary>Answer and reasoning</summary>

```text
child=noninteractive
```
</details>

Bash -c receives a command string instead of reading an interactive prompt session. The child lacks i in its option flags, and prints noninteractive.

#### Predict the output 3 — Distinct shell property

Predict the runner’s stdout before opening the answer.

```bash
#!/usr/bin/env bash
# snippet: solutions/ch00/examples/context-p3/run.sh
# Description: Request interactive mode while redirecting stdin.
# Usage: run.sh [--help]
# Exit codes: 0 success; 1 experiment failure; 2 usage error.
usage() {
  printf 'Usage: run.sh [--help]\n'
}
die() {
  printf 'ERROR: %s\n' "$1" >&2
  return 1
}
main() {
  if (($#)); then
    if [[ $# == 1 && $1 == --help ]]; then
      usage
      return 0
    fi
    usage >&2
    return 2
  fi
  # Without a terminal Bash may warn about job control; hide that diagnostic.
  # shellcheck disable=SC2016 # The child evaluates its own option flags.
  "$BASH" --noprofile --norc -i -c 'if [[ $- == *i* ]]; then printf "interactive=yes\n"; else printf "interactive=no\n"; fi; if [[ -t 0 ]]; then printf "stdin=tty\n"; else printf "stdin=not-tty\n"; fi' </dev/null 2>/dev/null
}
if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
  set -uo pipefail
  export LC_ALL=C
  main "$@"
fi
```

<details>
<summary>Answer and reasoning</summary>

```text
interactive=yes
stdin=not-tty
```
</details>

The parent file is invoked noninteractively, but it explicitly starts a child Bash with `-i`, so the child reports interactive mode. Its standard input is redirected from `/dev/null`, so file descriptor 0 is not a terminal. The two checks describe independent properties.

**Runnable experiment:** run shell-context from a terminal and with input redirected from /dev/null. Compare its independent mode and TTY fields.

**Why it works this way:** Unix terminal devices provide an interface for user input and terminal signals. A PTY lets a terminal emulator use that interface without a physical terminal. Shell interactivity is a separate mode controlling prompts and job-control features.

**Common misconceptions:** A terminal window is not Bash; Bash needs no terminal to run; a TTY does not prove a shell is interactive; a console and emulator are different layers.

**Common mistakes:** Using $- to decide whether stdout is a terminal, or using [[ -t 0 ]] to decide whether prompts should be enabled.

**Idiomatic way:** Test the specific descriptor before terminal-only output, such as [[ -t 1 ]] for colored stdout. Use the shell's interactive flag for interactive-only behavior.

**Interview questions and model answers:**

1. What is a TTY? An operating-system terminal device interface; a PTY is a virtual terminal pair.
2. Can Bash run without a terminal? Yes, reading a script or command string with file or pipe descriptors.
3. Does a terminal mean Bash is interactive? No; descriptor attachment and shell mode are independent.

> **Rule of Thumb** — Ask which descriptor and which shell mode matter; “terminal?” is ambiguous.

### Task 1 — Classify invocations

**Difficulty:** Easy. Predict interactive and login status for bash -c ':', bash --login -c ':', and bash -i -c ':'. **Requirements:** test $- and shopt -q login_shell separately. **Example output:** the first two are noninteractive, and only the second is a login shell. The third requests interactive mode and may warn without a terminal. **Hint:** login and interactive are two dimensions. [Reference solution](../../solutions/ch00/tasks/task-01/run.sh).

### Topic 2 — Login, interactive, and startup files

Login status and interactive status are independent. A common interactive terminal may start a login or non-login shell. bash -c is normally noninteractive and non-login. bash --login -c is login and noninteractive. A noninteractive login Bash can read its login profile and BASH_ENV; the latter applies because the shell remains noninteractive.

| Invocation | /etc/profile | First existing user login file | ~/.bashrc | BASH_ENV |
|---|---:|---:|---:|---:|
| Interactive login | yes | yes | only if sourced by profile | no |
| Interactive non-login | no | no | yes | no |
| Noninteractive login | yes | yes | only if sourced | yes, if set |
| Noninteractive non-login | no | no | no | yes, if set |

For login shells Bash reads the first existing file in this order: ~/.bash_profile, ~/.bash_login, ~/.profile. It does not automatically read all three. ~/.bash_profile often sources ~/.bashrc, but that is user configuration. Noninteractive Bash reads the file named by BASH_ENV in normal Bash invocation. Bash invoked as sh and remote-daemon cases have special rules; check the invocation manual before generalizing.

The startup-matrix runnable experiment uses a temporary home and distinct markers to demonstrate the login fallback, interactive non-login rc file, and BASH_ENV.

```bash
#!/usr/bin/env bash
# snippet: solutions/ch00/examples/startup-matrix/run.sh
# Description: Prove profile fallback, rc selection, and BASH_ENV.
# Usage: run.sh [--help]
# Exit codes: 0 success; 1 experiment failure; 2 usage error.
usage() {
  printf 'Usage: run.sh [--help]\n'
}
die() {
  printf 'ERROR: %s\n' "$1" >&2
  return 1
}
# Cleanup is taught in Chapter 13. The EXIT trap uses persistent state.
CH00_TEMP=''
CH00_TEMP_PARENT=${TMPDIR:-/tmp}
make_sandbox() {
  CH00_TEMP=$(mktemp -d -- "$CH00_TEMP_PARENT/bash-course-ch00.XXXXXXXX") || return 1
  trap cleanup EXIT
}
cleanup() {
  if [[ -n $CH00_TEMP && $CH00_TEMP == "$CH00_TEMP_PARENT"/bash-course-ch00.* && -d $CH00_TEMP && ! -L $CH00_TEMP ]]; then
    rm -rf -- "$CH00_TEMP"
  fi
}
write_marker() {
  local path=$1 marker=$2
  # shellcheck disable=SC2016 # Expand STARTUP_TRACE in the generated startup file.
  printf 'printf "%%s\\n" "%s" >> "$STARTUP_TRACE"\n' "$marker" >"$path"
}
run_login() {
  local label=$1
  : >"$CH00_TEMP/trace" || return 1
  env -i PATH="$PATH" HOME="$CH00_TEMP" STARTUP_TRACE="$CH00_TEMP/trace" "$BASH" --login -c ':' || return 1
  printf '%s=' "$label"
  cat -- "$CH00_TEMP/trace"
}
main() {
  if (($#)); then
    if [[ $# == 1 && $1 == --help ]]; then
      usage
      return 0
    fi
    usage >&2
    return 2
  fi
  make_sandbox || return 1
  write_marker "$CH00_TEMP/.bash_profile" bash_profile || return 1
  write_marker "$CH00_TEMP/.bash_login" bash_login || return 1
  write_marker "$CH00_TEMP/.profile" profile || return 1
  run_login login-first-file || return 1
  rm -- "$CH00_TEMP/.bash_profile" || return 1
  run_login login-fallback-file || return 1
  rm -- "$CH00_TEMP/.bash_login" || return 1
  run_login login-last-fallback || return 1
  write_marker "$CH00_TEMP/.bashrc" bashrc || return 1
  : >"$CH00_TEMP/trace" || return 1
  env -i PATH="$PATH" HOME="$CH00_TEMP" STARTUP_TRACE="$CH00_TEMP/trace" "$BASH" --rcfile "$CH00_TEMP/.bashrc" -i -c ':' </dev/null 2>/dev/null || return 1
  printf 'interactive-nonlogin-rc='
  cat -- "$CH00_TEMP/trace" || return 1
  write_marker "$CH00_TEMP/bash-env" bash_env || return 1
  : >"$CH00_TEMP/trace" || return 1
  env -i PATH="$PATH" HOME="$CH00_TEMP" STARTUP_TRACE="$CH00_TEMP/trace" BASH_ENV="$CH00_TEMP/bash-env" "$BASH" --noprofile --norc -c ':' || return 1
  printf 'noninteractive-bash-env='
  cat -- "$CH00_TEMP/trace"
}
if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
  set -uo pipefail
  export LC_ALL=C
  main "$@"
fi
```

```text
login-first-file=bash_profile
login-fallback-file=bash_login
login-last-fallback=profile
interactive-nonlogin-rc=bashrc
noninteractive-bash-env=bash_env
```

#### Predict the output 1 — Login without interactivity

Predict the runner’s stdout before opening the answer.

Predict the runner’s stdout before opening the answer.

```bash
#!/usr/bin/env bash
# snippet: solutions/ch00/examples/startup-p1/run.sh
# Description: Login status survives disabling startup files and using -c.
# Usage: run.sh [--help]
# Exit codes: 0 success; 1 experiment failure; 2 usage error.
usage() {
  printf 'Usage: run.sh [--help]\n'
}
die() {
  printf 'ERROR: %s\n' "$1" >&2
  return 1
}
main() {
  if (($#)); then
    if [[ $# == 1 && $1 == --help ]]; then
      usage
      return 0
    fi
    usage >&2
    return 2
  fi
  "$BASH" --noprofile --norc --login -c 'if shopt -q login_shell; then printf "login=yes\n"; else printf "login=no\n"; fi'
}
if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
  set -uo pipefail
  export LC_ALL=C
  main "$@"
fi
```

<details>
<summary>Answer and reasoning</summary>

```text
login=yes
```
</details>

The --login option sets login_shell. The -c option makes the shell noninteractive, but does not clear the login property. shopt succeeds.

#### Predict the output 2 — File precedence

Predict the runner’s stdout before opening the answer.

```bash
#!/usr/bin/env bash
# snippet: solutions/ch00/examples/startup-p2/run.sh
# Description: The first readable user login file wins.
# Usage: run.sh [--help]
# Exit codes: 0 success; 1 experiment failure; 2 usage error.
usage() {
  printf 'Usage: run.sh [--help]\n'
}
die() {
  printf 'ERROR: %s\n' "$1" >&2
  return 1
}
# Cleanup is taught in Chapter 13. The EXIT trap uses persistent state.
CH00_TEMP=''
CH00_TEMP_PARENT=${TMPDIR:-/tmp}
make_sandbox() {
  CH00_TEMP=$(mktemp -d -- "$CH00_TEMP_PARENT/bash-course-ch00.XXXXXXXX") || return 1
  trap cleanup EXIT
}
cleanup() {
  if [[ -n $CH00_TEMP && $CH00_TEMP == "$CH00_TEMP_PARENT"/bash-course-ch00.* && -d $CH00_TEMP && ! -L $CH00_TEMP ]]; then
    rm -rf -- "$CH00_TEMP"
  fi
}
main() {
  if (($#)); then
    if [[ $# == 1 && $1 == --help ]]; then
      usage
      return 0
    fi
    usage >&2
    return 2
  fi
  make_sandbox || return 1
  printf 'printf "first\\n"\n' >"$CH00_TEMP/.bash_profile" || return 1
  printf 'printf "second\\n"\n' >"$CH00_TEMP/.bash_login" || return 1
  env -i PATH="$PATH" HOME="$CH00_TEMP" "$BASH" --login -c ':'
}
if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
  set -uo pipefail
  export LC_ALL=C
  main "$@"
fi
```

<details>
<summary>Answer and reasoning</summary>

```text
first
```
</details>

The temporary home contains both .bash_profile and .bash_login. Bash checks .bash_profile first, reads it, and stops searching the fallback chain.

#### Predict the output 3 — BASH_ENV

Predict the runner’s stdout before opening the answer.

```bash
#!/usr/bin/env bash
# snippet: solutions/ch00/examples/startup-p3/run.sh
# Description: Noninteractive login Bash reads its profile and BASH_ENV.
# Usage: run.sh [--help]
# Exit codes: 0 success; 1 experiment failure; 2 usage error.
usage() {
  printf 'Usage: run.sh [--help]\n'
}
die() {
  printf 'ERROR: %s\n' "$1" >&2
  return 1
}
# Cleanup is taught in Chapter 13. The EXIT trap uses persistent state.
CH00_TEMP=''
CH00_TEMP_PARENT=${TMPDIR:-/tmp}
make_sandbox() {
  CH00_TEMP=$(mktemp -d -- "$CH00_TEMP_PARENT/bash-course-ch00.XXXXXXXX") || return 1
  trap cleanup EXIT
}
cleanup() {
  if [[ -n $CH00_TEMP && $CH00_TEMP == "$CH00_TEMP_PARENT"/bash-course-ch00.* && -d $CH00_TEMP && ! -L $CH00_TEMP ]]; then
    rm -rf -- "$CH00_TEMP"
  fi
}
main() {
  if (($#)); then
    if [[ $# == 1 && $1 == --help ]]; then
      usage
      return 0
    fi
    usage >&2
    return 2
  fi
  make_sandbox || return 1
  printf 'printf "profile\\n"\n' >"$CH00_TEMP/.bash_profile" || return 1
  printf 'printf "bash-env\\n"\n' >"$CH00_TEMP/env" || return 1
  env -i PATH="$PATH" HOME="$CH00_TEMP" BASH_ENV="$CH00_TEMP/env" "$BASH" --login -c 'printf "body\n"'
}
if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
  set -uo pipefail
  export LC_ALL=C
  main "$@"
fi
```

<details>
<summary>Answer and reasoning</summary>

```text
bash-env-read
```
</details>

BASH_ENV is set for a noninteractive child Bash. Bash reads that file before executing the -c command, so the marker appears.

**Runnable experiment:** run startup-matrix repeatedly. It uses controlled startup files and cleans its temporary directory. Its --rcfile case explicitly selects the rc file under test.

**Why Bash works this way:** Interactive setup supports prompts and user conveniences. Login files set session environment. Noninteractive jobs use BASH_ENV when explicitly configured rather than automatically inheriting terminal configuration.

**Common misconceptions:** Bash always reads .bashrc; login means interactive; all three login candidate files are read; BASH_ENV is an interactive rc file.

**Common mistakes:** Putting required script configuration only in .bashrc; printing banners from a profile used by jobs; assuming a scheduler loads the interactive terminal profile.

**Idiomatic way:** Set service, CI, and scheduled-job environments explicitly. Keep interactive configuration and automation configuration separate.

**Interview questions and model answers:**

1. Which user file is read by an interactive non-login Bash? ~/.bashrc.
2. If .bash_profile and .bash_login both exist, what happens? Bash reads the first and does not continue to the second.
3. What is BASH_ENV? For a normal noninteractive Bash, it names a file read before the command executes.

> **Warning** — Startup files are executable code. Do not load them from untrusted locations.

### Task 2 — Trace profile fallback

**Difficulty:** Medium. Make a temporary home with three login candidates that append distinct labels to a trace. Run Bash twice, removing only the first candidate between runs. **Requirements:** use mktemp -d, child-only HOME, and clean the temp tree. **Example output:** first run prints profile-A, second prints profile-B. **Hint:** make each file write one distinct marker. [Reference solution](../../solutions/ch00/tasks/task-02/run.sh).

### Topic 3 — sh, Bash, dash, zsh, and POSIX shell

The name sh is a conventional shell interface, while /bin/sh is an implementation selected by the operating system. Bash is GNU Bash. dash is a lightweight POSIX-oriented shell used by some distributions. zsh has its own language extensions. POSIX defines a portable baseline, not all features of every shell.

```mermaid
flowchart TD
  P[POSIX shell baseline] --> D[dash]
  P --> B[Bash plus extensions]
  P --> Z[zsh plus extensions]
  S[/bin/sh] --> I[system-selected implementation]
```

Use type and command -v to inspect resolution. which is an external program and may not show a shell alias, function, or builtin. Running sh script asks the sh interpreter to parse it; it does not force Bash based on the filename.

The shell-family experiment reports Bash POSIX mode and whether dash and zsh are installed here. Missing tools are reported as missing, not treated as tested.

```bash
#!/usr/bin/env bash
# snippet: solutions/ch00/examples/shell-family/run.sh
# Description: POSIX mode is a Bash option, not another interpreter.
# Usage: run.sh [--help]
# Exit codes: 0 success; 1 experiment failure; 2 usage error.
usage() {
  printf 'Usage: run.sh [--help]\n'
}
die() {
  printf 'ERROR: %s\n' "$1" >&2
  return 1
}
main() {
  if (($#)); then
    if [[ $# == 1 && $1 == --help ]]; then
      usage
      return 0
    fi
    usage >&2
    return 2
  fi
  "$BASH" --noprofile --norc -c 'if shopt -qo posix; then printf "default-posix=yes\n"; else printf "default-posix=no\n"; fi' || return 1
  "$BASH" --noprofile --norc --posix -c 'if shopt -qo posix; then printf "requested-posix=yes\n"; else printf "requested-posix=no\n"; fi'
}
if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
  set -uo pipefail
  export LC_ALL=C
  main "$@"
fi
```

```text
bash-interactive=no
bash-posix-option=disabled
zsh=available
dash=missing
```

#### Predict the output 1 — Bash POSIX mode

Predict the runner’s stdout before opening the answer.

Predict the runner’s stdout before opening the answer.

```bash
#!/usr/bin/env bash
# snippet: solutions/ch00/examples/family-p1/run.sh
# Description: Bash knows whether a command is a builtin.
# Usage: run.sh [--help]
# Exit codes: 0 success; 1 experiment failure; 2 usage error.
usage() {
  printf 'Usage: run.sh [--help]\n'
}
die() {
  printf 'ERROR: %s\n' "$1" >&2
  return 1
}
main() {
  if (($#)); then
    if [[ $# == 1 && $1 == --help ]]; then
      usage
      return 0
    fi
    usage >&2
    return 2
  fi
  printf 'cd=%s printf=%s\n' "$(type -t cd)" "$(type -t printf)"
}
if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
  set -uo pipefail
  export LC_ALL=C
  main "$@"
fi
```

<details>
<summary>Answer and reasoning</summary>

```text
bash=present
```
</details>

POSIX mode changes selected Bash behavior, not the program into dash. Bash identity state remains present.

#### Predict the output 2 — Command kind

Predict the runner’s stdout before opening the answer.

```bash
#!/usr/bin/env bash
# snippet: solutions/ch00/examples/family-p2/run.sh
# Description: POSIX mode preserves Bash identity.
# Usage: run.sh [--help]
# Exit codes: 0 success; 1 experiment failure; 2 usage error.
usage() {
  printf 'Usage: run.sh [--help]\n'
}
die() {
  printf 'ERROR: %s\n' "$1" >&2
  return 1
}
main() {
  if (($#)); then
    if [[ $# == 1 && $1 == --help ]]; then
      usage
      return 0
    fi
    usage >&2
    return 2
  fi
  # shellcheck disable=SC2016 # Inspect the child BASH_VERSION.
  "$BASH" --noprofile --norc --posix -c 'if [[ -n $BASH_VERSION ]]; then printf "bash=present\n"; fi; if shopt -qo posix; then printf "posix=yes\n"; fi'
}
if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
  set -uo pipefail
  export LC_ALL=C
  main "$@"
fi
```

<details>
<summary>Answer and reasoning</summary>

```text
cd=builtin printf=builtin
```
</details>

type -t identifies both cd and printf as Bash builtins. A builtin executes within the current shell process.

#### Predict the output 3 — Interpreter identity

Predict the runner’s stdout before opening the answer.

```bash
#!/usr/bin/env bash
# snippet: solutions/ch00/examples/family-p3/run.sh
# Description: SHELL does not select the parser of an already running process.
# Usage: run.sh [--help]
# Exit codes: 0 success; 1 experiment failure; 2 usage error.
usage() {
  printf 'Usage: run.sh [--help]\n'
}
die() {
  printf 'ERROR: %s\n' "$1" >&2
  return 1
}
main() {
  if (($#)); then
    if [[ $# == 1 && $1 == --help ]]; then
      usage
      return 0
    fi
    usage >&2
    return 2
  fi
  # shellcheck disable=SC2016 # Inspect inherited SHELL and child identity.
  env SHELL=/not-the-current-interpreter "$BASH" --noprofile --norc -c 'printf "SHELL=%s\n" "$SHELL"; if [[ -n $BASH_VERSION ]]; then printf "parser=bash\n"; fi'
}
if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
  set -uo pipefail
  export LC_ALL=C
  main "$@"
fi
```

<details>
<summary>Answer and reasoning</summary>

```text
bash-version=present
```
</details>

Bash initializes BASH_VERSION in its process. This identifies the current interpreter, not the implementation behind /bin/sh elsewhere.

**Runnable experiment:** compare the report with command -v bash sh dash zsh on your host. Paths and available shells are host-specific.

**Why shells differ:** POSIX standardizes a common portable baseline. Shell implementations add syntax and features, so selecting an interpreter is part of a script's contract.

**Common misconceptions:** sh is always Bash; Bash POSIX mode becomes another shell; all similar shells share extensions; a filename determines its interpreter even when launched with sh.

**Common mistakes:** Running Bash code as sh script; relying on which to explain function resolution; testing only under one shell while claiming portability.

**Idiomatic way:** State the interpreter in a shebang, document its minimum version, and test with that interpreter. For POSIX compatibility, test a POSIX-only example with an actual POSIX shell.

**Interview questions and model answers:**

1. Does /bin/sh identify one universal implementation? No; the system selects an implementation intended for sh-compatible scripts.
2. Does Bash --posix stop being Bash? No, it enables compatibility behavior within Bash.
3. Why can sh script fail when bash script works? The explicitly selected sh parser may not support Bash extensions.

> **Portability** — The /bin/sh implementation is distribution-specific. Inspect it on the deployment target.

### Topic 4 — POSIX sh and Bash extensions

POSIX sh is the portable language baseline. Bash adds arrays, [[ ]], (( )), process substitution, shopt and more. Bash POSIX mode is not proof of dash compatibility. The course uses Bash 4.4+ when a feature materially helps, and labels POSIX examples separately.

**Common mistakes:** Treating Bash POSIX mode as a portable-shell test, and using arrays in a script declared as `#!/bin/sh`.

**Idiomatic way:** Start with a POSIX subset only when `/bin/sh` compatibility is a real requirement; otherwise state and test the Bash minimum version.

```mermaid
flowchart LR
  P[POSIX subset] --> B[Bash can interpret it]
  P --> D[dash can interpret it]
  B --> E[Bash-only extensions]
  E -. not generally available .-> D
```

Run the canonical array example. It has Bash-specific lines, so the file as a whole requires Bash even though its simple loop resembles POSIX syntax.

```bash
#!/usr/bin/env bash
# snippet: solutions/ch00/examples/posix-extension/run.sh
# Description: Contrast Bash arrays with a portable scalar loop.
# Usage: run.sh [--help]
# Exit codes: 0 success; 1 experiment failure; 2 usage error.
usage() {
  printf 'Usage: run.sh [--help]\n'
}
die() {
  printf 'ERROR: %s\n' "$1" >&2
  return 1
}
main() {
  if (($#)); then
    if [[ $# == 1 && $1 == --help ]]; then
      usage
      return 0
    fi
    usage >&2
    return 2
  fi
  local -a words=(alpha 'two words' gamma)
  local word
  printf 'bash-array-count=%d\n' "${#words[@]}"
  printf 'bash-array-item=%s\n' "${words[1]}"
  printf 'posix-loop='
  for word in alpha beta gamma; do printf '%s,' "$word"; done
  printf '\n'
}
if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
  set -uo pipefail
  export LC_ALL=C
  main "$@"
fi
```

```text
bash-array-count=3
bash-array-item=two words
posix-loop=alpha,beta,gamma,
```

#### Predict the output 1 — Array count

Predict the runner’s stdout before opening the answer.

Predict the runner’s stdout before opening the answer.

```bash
#!/usr/bin/env bash
# snippet: solutions/ch00/examples/extensions-p1/run.sh
# Description: Array count differs from whitespace-separated word count.
# Usage: run.sh [--help]
# Exit codes: 0 success; 1 experiment failure; 2 usage error.
usage() {
  printf 'Usage: run.sh [--help]\n'
}
die() {
  printf 'ERROR: %s\n' "$1" >&2
  return 1
}
main() {
  if (($#)); then
    if [[ $# == 1 && $1 == --help ]]; then
      usage
      return 0
    fi
    usage >&2
    return 2
  fi
  local -a items=(alpha 'two words' gamma)
  printf 'count=%d middle=%s\n' "${#items[@]}" "${items[1]}"
}
if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
  set -uo pipefail
  export LC_ALL=C
  main "$@"
fi
```

<details>
<summary>Answer and reasoning</summary>

```text
count=3 middle=two words
```
</details>

The array contains three elements. Index 1 selects the second element, and quoting keeps its embedded space in one value.

#### Predict the output 2 — Quoted array expansion

Predict the runner’s stdout before opening the answer.

```bash
#!/usr/bin/env bash
# snippet: solutions/ch00/examples/extensions-p2/run.sh
# Description: Quoted array expansion preserves argument boundaries.
# Usage: run.sh [--help]
# Exit codes: 0 success; 1 experiment failure; 2 usage error.
usage() {
  printf 'Usage: run.sh [--help]\n'
}
die() {
  printf 'ERROR: %s\n' "$1" >&2
  return 1
}
main() {
  if (($#)); then
    if [[ $# == 1 && $1 == --help ]]; then
      usage
      return 0
    fi
    usage >&2
    return 2
  fi
  local -a items=(alpha 'two words')
  printf 'item=<%s>\n' "${items[@]}"
}
if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
  set -uo pipefail
  export LC_ALL=C
  main "$@"
fi
```

<details>
<summary>Answer and reasoning</summary>

```text
item=<alpha>
item=<two words>
```
</details>

Quoted array @ expands each array member as its own argument. printf consumes the format once per member, so the second member remains one item.

#### Predict the output 3 — Integer arithmetic

Predict the runner’s stdout before opening the answer.

```bash
#!/usr/bin/env bash
# snippet: solutions/ch00/examples/extensions-p3/run.sh
# Description: POSIX mode does not reject every Bash extension.
# Usage: run.sh [--help]
# Exit codes: 0 success; 1 experiment failure; 2 usage error.
usage() {
  printf 'Usage: run.sh [--help]\n'
}
die() {
  printf 'ERROR: %s\n' "$1" >&2
  return 1
}
main() {
  if (($#)); then
    if [[ $# == 1 && $1 == --help ]]; then
      usage
      return 0
    fi
    usage >&2
    return 2
  fi
  # shellcheck disable=SC2016 # Count the child array after the child creates it.
  "$BASH" --noprofile --norc --posix -c 'items=(alpha beta); printf "count=%s\n" "${#items[@]}"'
}
if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
  set -uo pipefail
  export LC_ALL=C
  main "$@"
fi
```

<details>
<summary>Answer and reasoning</summary>

```text
answer=42
```
</details>

Bash evaluates the arithmetic expansion 7 times 6, stores integer 42, then printf renders it.

**Runnable experiment:** run the array example under Bash. dash is unavailable in this authoring environment, so verifying POSIX examples under dash is written, unverified in this environment; exact commands are in VERIFY_LOCALLY.md.

**Why the boundary matters:** The chosen interpreter parses the script. An extension cannot be made portable by labeling it sh. POSIX syntax maximizes shell compatibility; Bash extensions provide additional capabilities.

**Common misconceptions:** POSIX mode removes every Bash extension; arrays are POSIX; bash -n proves sh portability.

**Common mistakes:** A /bin/sh shebang above array syntax; checking only syntax but not running the target interpreter.

**Idiomatic way:** Choose the interpreter contract first, then use only its syntax and test with it.

**Interview questions and model answers:**

1. Name two Bash extensions. Arrays and [[ ]] are examples.
2. How do you verify sh portability? Run a POSIX-only script in a POSIX-oriented implementation such as dash.
3. When is Bash a good choice? When its features improve safety or clarity and the target guarantees the required version.

> **Rule of Thumb** — The shebang, documented version, and test interpreter must agree.

### Task 3 — Inspect command resolution

**Difficulty:** Easy. Identify cd and printf using type -t and report awk availability with command -v. **Requirements:** do not parse which output. **Example output:** see the canonical tool-discovery expected file. **Hint:** builtins may have no executable path. [Reference solution](../../solutions/ch00/tasks/task-03/run.sh).

## 4. Project: Environment report

### Overview and learning goals

Build a sourceable CLI that reports shell mode and optional tool availability without root, network access, or changes to the machine.

### Functional requirements

1. --help prints usage to stdout and exits 0.
2. Unknown options print usage to stderr and exit 2.
3. Normal output contains bash_version, interactive, login_shell, awk, jq, shellcheck, shfmt and bats as key=value records.
4. Interactive derives from i in $-; login_shell derives from shopt -q login_shell.
5. Missing optional tools report missing but do not fail the report.
6. Sourcing defines a helper and produces no output or exit.

### Nonfunctional requirements

Target Bash 4.4+, ShellCheck-clean, shfmt-clean, quoted paths, no root/network/temp writes. Exit 0 for report/help, 2 usage, 1 internal failure.

### File structure

```text
project/
├── README.md
├── bin/environment-report
└── tests/environment-report.bats
```

### File-by-file description

| File | Responsibility, functions, arguments, output/status | Must not contain |
|---|---|---|
| bin/environment-report | Defines usage() (no args, stdout, 0) and main(argv, stdout/stderr, 0/1/2); guarded entrypoint | Privileged work, network, or unconditional top-level output |
| tests/environment-report.bats | Tests help, usage failure, keys, sourcing; Bats status/stdout/stderr assertions | Fixed assumptions about installed versions |
| README.md | Setup, schema, commands and actual acceptance results | Claims for checks not run |

### Build guide

1. Add the header, usage helper and guarded main.
2. Parse help and reject unknown options.
3. Add tool availability without failing when a tool is missing.
4. Detect interactive and login state independently.
5. Add Bats coverage for output, stderr, status and sourcing.
6. Run ShellCheck, shfmt, Bats, and shared course verification.

### Acceptance criteria

Run commands in the solution README. Help returns 0; unknown options return 2; report contains every required key; missing tools are represented; source operation produces no output. Version values are not fixed.

### Stretch goals

- Add JSON output with a parser-backed test.
- Add --require tool and a distinct missing-prerequisite status.
- Add a safe shell inventory that distinguishes current Bash from sh availability.

Reference solution: [solutions/ch00/project](../../solutions/ch00/project/README.md). Its tree matches the specification.

## 5. Recap

- A shell is a command interpreter; a terminal is an I/O interface.
- Login and interactive are independent states.
- Login Bash reads the first existing user profile candidate.
- Interactive non-login Bash reads .bashrc; noninteractive Bash uses BASH_ENV when set.
- sh is a system-selected interface, not a guarantee that Bash runs.
- Bash extensions constrain the interpreter contract.
- Use help, type, and command -v to inspect commands.
- Test the shell and version that the deployment requires.

## 6. Self-check quiz

1. Is an interactive Bash necessarily a login shell?
2. Predict which file is selected if .bash_profile is absent and .bash_login exists.
3. Which variable names a startup file for noninteractive Bash?
4. Why can sh script reject code that succeeds under bash script?
5. What separate properties do $- and [[ -t 0 ]] test?

<details>
<summary>Quiz answers</summary>

1. No; the two shell properties are independent.
2. .bash_login, because it is the next fallback candidate.
3. BASH_ENV.
4. The explicit sh interpreter parses the source and may not implement Bash extensions.
5. $- indicates interactive mode; -t tests whether fd 0 is a terminal.

</details>

## 7. Further reading

- GNU Bash Reference Manual: “Invoking Bash,” “Basic Shell Features,” and “Shell Variables.”
- POSIX.1 Shell Command Language: shell introduction and environment.
- Bash FAQ/Pitfalls at mywiki.wooledge.org: startup files and choosing an interpreter.
- ShellCheck wiki: SC2039 and SC2148.
- man 1 bash, INVOCATION; man 7 pty; man 4 tty; man 1 env.
- Builtin help, help type, command -v, type -a, and each installed tool's --version.
