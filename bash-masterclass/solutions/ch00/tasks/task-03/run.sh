#!/usr/bin/env bash
# Description: Inspect builtin and external command resolution.
# Usage: run.sh [--help]
# Exit codes: 0 success; 2 usage error.
set -uo pipefail

if (($# > 0)); then
  printf 'Usage: run.sh [--help]\n' >&2
  exit 2
fi

printf 'cd=%s\n' "$(type -t cd)"
printf 'printf=%s\n' "$(type -t printf)"
if command -v awk >/dev/null 2>&1; then
  printf 'awk=present\n'
else
  printf 'awk=missing\n'
fi
