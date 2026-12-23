#!/usr/bin/env bash
# snippet: solutions/ch02/examples/puzzle-11/run.sh
set -uo pipefail
if cmp -s <(printf 'same\n') <(printf 'same\n'); then
  printf 'equal\n'
fi
