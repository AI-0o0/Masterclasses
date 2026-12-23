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
