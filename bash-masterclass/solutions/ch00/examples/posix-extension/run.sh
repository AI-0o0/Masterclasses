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
