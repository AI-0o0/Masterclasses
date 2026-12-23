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
