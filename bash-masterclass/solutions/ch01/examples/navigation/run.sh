#!/usr/bin/env bash
# DESCRIPTION: Demonstrate guarded cd and restoring the saved location.
# USAGE: bash run.sh
# EXIT CODES: 0 on success, 1 if the fixture directory cannot be entered.
# snippet: solutions/ch01/examples/navigation/run.sh
set -uo pipefail

main() {
  local origin fixture_dir
  origin=$PWD
  fixture_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/fixture/working dir" && pwd -P)" || return 1

  cd -- "$fixture_dir" || return 1
  printf 'entered directory named: %s\n' "${PWD##*/}"
  cd -- "$origin" || return 1
  printf 'returned to starting directory\n'
}

if [[ "${BASH_SOURCE[0]}" == "$0" ]]; then
  main "$@"
fi
