#!/usr/bin/env bash
# snippet: solutions/ch00/examples/extensions-p3/run.sh
# Description: POSIX mode does not reject every Bash extension.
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
  # shellcheck disable=SC2016 # Count the child array after the child creates it.
  "$BASH" --noprofile --norc --posix -c 'items=(alpha beta); printf "count=%s\n" "${#items[@]}"'
}
if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
  set -uo pipefail
  export LC_ALL=C
  main "$@"
fi
