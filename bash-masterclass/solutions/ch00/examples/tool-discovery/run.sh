#!/usr/bin/env bash
# snippet: solutions/ch00/examples/tool-discovery/run.sh
# Description: Inspect resolution and builtin documentation.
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
  printf 'cd-kind=%s\n' "$(type -t cd)"
  printf 'printf-kind=%s\n' "$(type -t printf)"
  if help type >/dev/null; then printf 'builtin-help=available\n'; fi
  if command -v awk >/dev/null 2>&1; then printf 'awk=available\n'; else printf 'awk=missing\n'; fi
}
if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
  set -uo pipefail
  export LC_ALL=C
  main "$@"
fi
