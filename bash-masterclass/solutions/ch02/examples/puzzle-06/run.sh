#!/usr/bin/env bash
# snippet: solutions/ch02/examples/puzzle-06/run.sh
set -uo pipefail
set +e
yes | head -n 1 >/dev/null
parts=("${PIPESTATUS[@]}")
printf 'parts=%s,%s\n' "${parts[0]}" "${parts[1]}"
