#!/usr/bin/env bash
# DESCRIPTION: Compare unmatched globs, glob options, and a regular-expression test.
# USAGE: bash run.sh
# EXIT CODES: 0 on success; 1 if the failglob experiment behaves unexpectedly.
# snippet: solutions/ch01/examples/globbing/run.sh
set -uo pipefail
export LC_ALL=C

main() {
  local path
  cd -- "$(dirname -- "${BASH_SOURCE[0]}")" || return 1
  shopt -u dotglob failglob nullglob globstar

  printf 'default unmatched: <%s>\n' fixture/missing*
  shopt -s nullglob
  for path in fixture/missing*; do
    printf 'unexpected match: %s\n' "$path"
    return 1
  done
  printf 'nullglob: unmatched loop skipped\n'

  shopt -u nullglob
  shopt -s dotglob
  printf 'dotglob entries:\n'
  for path in fixture/*; do
    printf '  %s\n' "${path##*/}"
  done

  shopt -u dotglob
  shopt -s globstar
  printf 'globstar log files:\n'
  for path in fixture/**/*.log; do
    printf '  %s\n' "$path"
  done

  shopt -u globstar
  bash --noprofile --norc -O extglob -c 'case "$1" in !(*.md)) printf "accepted non-Markdown name";; esac' bash report.log || return 1
  printf 'extglob excluding Markdown:\n'

  if bash --noprofile --norc -O failglob -c 'printf "%s\n" "$1"/missing*' bash fixture >/dev/null 2>&1; then
    printf 'failglob: unexpected success\n' >&2
    return 1
  fi
  printf 'failglob: unmatched pattern rejected\n'

  local sample_name=one.log
  if [[ $sample_name == *.log && $sample_name =~ \\.log$ ]]; then
    printf 'pattern and regex tests both matched\n'
  fi
}

if [[ "${BASH_SOURCE[0]}" == "$0" ]]; then
  main "$@"
fi
