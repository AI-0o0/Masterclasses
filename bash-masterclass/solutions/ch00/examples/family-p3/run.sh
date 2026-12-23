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
