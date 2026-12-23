#!/usr/bin/env bash
# Description: Classify login and interactive Bash invocations.
# Usage: run.sh [--help]
# Exit codes: 0 success; 2 usage error.
set -uo pipefail

if (($# > 0)); then
  printf 'Usage: run.sh [--help]\n' >&2
  exit 2
fi

# shellcheck disable=SC2016 # The child Bash must parse the probe itself.
probe='if [[ $- == *i* ]]; then interactive=yes; else interactive=no; fi; if shopt -q login_shell; then login=yes; else login=no; fi; printf "%s interactive=%s login=%s\\n" "$label" "$interactive" "$login"'
label=plain bash --noprofile --norc -c "$probe"
label=login bash --login --noprofile --norc -c "$probe"
label=interactive bash --noprofile --norc -i -c "$probe" 2>/dev/null
