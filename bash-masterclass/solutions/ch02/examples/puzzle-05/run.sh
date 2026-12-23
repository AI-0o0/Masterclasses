#!/usr/bin/env bash
# snippet: solutions/ch02/examples/puzzle-05/run.sh
set -uo pipefail
set -o pipefail
false | true
pipeline_status=$?
printf 'status=%s\n' "$pipeline_status"
