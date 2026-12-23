#!/usr/bin/env bash
# snippet: solutions/ch02/examples/puzzle-08/run.sh
set -uo pipefail
if cmp -s <(printf 'one\ntwo\n') <(printf 'one\ntwo\n'); then
  printf 'same\n'
else
  printf 'different\n'
fi
