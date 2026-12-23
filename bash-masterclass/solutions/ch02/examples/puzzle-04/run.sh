#!/usr/bin/env bash
# snippet: solutions/ch02/examples/puzzle-04/run.sh
set -uo pipefail
false | true
parts=("${PIPESTATUS[@]}")
printf 'parts=%s,%s\n' "${parts[0]}" "${parts[1]}"
