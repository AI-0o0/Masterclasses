#!/usr/bin/env bash
# snippet: solutions/ch00/examples/puzzle-02/run.sh
# Description: Compare independent interactive and login modes.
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
  # shellcheck disable=SC2016 # Inspect child option flags.
  "$BASH" --noprofile --norc -c 'if [[ $- == *i* ]]; then printf "interactive=yes "; else printf "interactive=no "; fi; if shopt -q login_shell; then printf "login=yes\n"; else printf "login=no\n"; fi' || return 1
  # shellcheck disable=SC2016 # Inspect child option flags.
  "$BASH" --noprofile --norc --login -c 'if [[ $- == *i* ]]; then printf "interactive=yes "; else printf "interactive=no "; fi; if shopt -q login_shell; then printf "login=yes\n"; else printf "login=no\n"; fi'
}
if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
  set -uo pipefail
  export LC_ALL=C
  main "$@"
fi
