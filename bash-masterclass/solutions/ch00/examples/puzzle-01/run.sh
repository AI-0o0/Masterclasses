#!/usr/bin/env bash
# snippet: solutions/ch00/examples/puzzle-01/run.sh
# Description: Compare Bash identity with stdin descriptor type.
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
  if [[ -t 0 ]]; then printf 'stdin-is-tty=yes\n'; else printf 'stdin-is-tty=no\n'; fi </dev/null
  if [[ -v BASH_VERSION ]]; then printf 'bash-variable=present\n'; fi
}
if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
  set -uo pipefail
  export LC_ALL=C
  main "$@"
fi
