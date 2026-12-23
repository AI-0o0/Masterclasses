#!/usr/bin/env bash
# snippet: solutions/ch00/examples/startup-matrix/run.sh
# Description: Prove profile fallback, rc selection, and BASH_ENV.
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
write_marker() {
  local path=$1 marker=$2
  # shellcheck disable=SC2016 # Expand STARTUP_TRACE in the generated startup file.
  printf 'printf "%%s\\n" "%s" >> "$STARTUP_TRACE"\n' "$marker" >"$path"
}
run_login() {
  local label=$1
  : >"$CH00_TEMP/trace" || return 1
  env -i PATH="$PATH" HOME="$CH00_TEMP" STARTUP_TRACE="$CH00_TEMP/trace" "$BASH" --login -c ':' || return 1
  printf '%s=' "$label"
  cat -- "$CH00_TEMP/trace"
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
  write_marker "$CH00_TEMP/.bash_profile" bash_profile || return 1
  write_marker "$CH00_TEMP/.bash_login" bash_login || return 1
  write_marker "$CH00_TEMP/.profile" profile || return 1
  run_login login-first-file || return 1
  rm -- "$CH00_TEMP/.bash_profile" || return 1
  run_login login-fallback-file || return 1
  rm -- "$CH00_TEMP/.bash_login" || return 1
  run_login login-last-fallback || return 1
  write_marker "$CH00_TEMP/.bashrc" bashrc || return 1
  : >"$CH00_TEMP/trace" || return 1
  env -i PATH="$PATH" HOME="$CH00_TEMP" STARTUP_TRACE="$CH00_TEMP/trace" "$BASH" --rcfile "$CH00_TEMP/.bashrc" -i -c ':' </dev/null 2>/dev/null || return 1
  printf 'interactive-nonlogin-rc='
  cat -- "$CH00_TEMP/trace" || return 1
  write_marker "$CH00_TEMP/bash-env" bash_env || return 1
  : >"$CH00_TEMP/trace" || return 1
  env -i PATH="$PATH" HOME="$CH00_TEMP" STARTUP_TRACE="$CH00_TEMP/trace" BASH_ENV="$CH00_TEMP/bash-env" "$BASH" --noprofile --norc -c ':' || return 1
  printf 'noninteractive-bash-env='
  cat -- "$CH00_TEMP/trace"
}
if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
  set -uo pipefail
  export LC_ALL=C
  main "$@"
fi
