#!/usr/bin/env bash
set -uo pipefail
set -o pipefail
set +e
false | true
parts=("${PIPESTATUS[@]}")
pipeline_status=${parts[0]}
printf 'pipeline=%s left=%s right=%s\n' "$pipeline_status" "${parts[0]}" "${parts[1]}"
