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
