#!/usr/bin/env bash
# snippet: solutions/ch00/examples/startup-p3/run.sh
# Description: Noninteractive login Bash reads its profile and BASH_ENV.
# Usage: run.sh [--help]
# Exit codes: 0 success; 1 experiment failure; 2 usage error.
usage() {
  printf 'Usage: run.sh [--help]\n'
}
die() {
  printf 'ERROR: %s\n' "$1" >&2
  return 1
}
# Cleanup is taught in Chapter 13. The EXIT trap uses persistent state.
CH00_TEMP=''
CH00_TEMP_PARENT=${TMPDIR:-/tmp}
make_sandbox() {
  CH00_TEMP=$(mktemp -d -- "$CH00_TEMP_PARENT/bash-course-ch00.XXXXXXXX") || return 1
  trap cleanup EXIT
}
cleanup() {
  if [[ -n $CH00_TEMP && $CH00_TEMP == "$CH00_TEMP_PARENT"/bash-course-ch00.* && -d $CH00_TEMP && ! -L $CH00_TEMP ]]; then
    rm -rf -- "$CH00_TEMP"
  fi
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
  make_sandbox || return 1
  printf 'printf "profile\\n"\n' >"$CH00_TEMP/.bash_profile" || return 1
  printf 'printf "bash-env\\n"\n' >"$CH00_TEMP/env" || return 1
  env -i PATH="$PATH" HOME="$CH00_TEMP" BASH_ENV="$CH00_TEMP/env" "$BASH" --login -c 'printf "body\n"'
}
if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
  set -uo pipefail
  export LC_ALL=C
  main "$@"
fi
