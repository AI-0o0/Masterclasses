#!/usr/bin/env bash
# snippet: solutions/ch02/examples/puzzle-12/run.sh
set -uo pipefail
comm -12 <(printf 'a\nb\nc\n') <(printf 'b\nc\nd\n')
