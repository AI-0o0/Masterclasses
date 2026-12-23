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
