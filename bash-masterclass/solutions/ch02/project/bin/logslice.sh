#!/usr/bin/env bash
# Log-slicing pipeline toolkit: summarize endpoint and status counts.
# Usage: logslice.sh [--level LEVEL] FILE
# Exit codes: 0 success, 1 input/runtime failure, 2 usage error.
usage() {
  cat <<'USAGE'
Usage: logslice.sh [--level LEVEL] FILE
Summarize whitespace-delimited ACCESS logs: timestamp level endpoint status.
USAGE
}

die() {
  printf 'logslice: %s\n' "$*" >&2
  exit 1
}

main() {
  set -uo pipefail
  local level=''
  while (($# > 0)); do
    case $1 in
      --help)
        usage
        return 0
        ;;
      --level)
        (($# >= 2)) || {
          usage >&2
          return 2
        }
        level=$2
        shift 2
        ;;
      --)
        shift
        break
        ;;
      -*)
        usage >&2
        return 2
        ;;
      *)
        break
        ;;
    esac
  done
  (($# == 1)) || {
    usage >&2
    return 2
  }
  [[ -r $1 ]] || die "cannot read input: $1"
  local input=$1
  if [[ $input == -* ]]; then
    input=./$input
  fi
  printf 'endpoint count\n'
  if [[ -n $level ]]; then
    if ! awk -v wanted="$level" '$2 == wanted { count[$3]++ } END { for (endpoint in count) print endpoint, count[endpoint] }' "$input" | LC_ALL=C sort -k2,2nr -k1,1; then
      printf 'logslice: analysis pipeline failed\n' >&2
      return 1
    fi
  elif ! awk '{ count[$3]++ } END { for (endpoint in count) print endpoint, count[endpoint] }' "$input" | LC_ALL=C sort -k2,2nr -k1,1; then
    printf 'logslice: analysis pipeline failed\n' >&2
    return 1
  fi
}

if [[ "${BASH_SOURCE[0]}" == "$0" ]]; then
  main "$@"
fi
