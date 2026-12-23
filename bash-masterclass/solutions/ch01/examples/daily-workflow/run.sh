#!/usr/bin/env bash
# DESCRIPTION: Demonstrate a safe argument boundary before inspecting a pathname.
# USAGE: bash run.sh
# EXIT CODES: 0 on success, 1 if the file cannot be read.
# snippet: solutions/ch01/examples/daily-workflow/run.sh
set -uo pipefail

main() {
  local file
  file="$(dirname -- "${BASH_SOURCE[0]}")/fixture/working dir/incident log.txt"
  printf 'selected file: %s\n' 'incident log.txt'
  printf 'first line: '
  head -n 1 -- "$file" || return 1
}

if [[ "${BASH_SOURCE[0]}" == "$0" ]]; then
  main "$@"
fi
