#!/usr/bin/env bash
# snippet: solutions/ch02/examples/puzzle-09/run.sh
set -uo pipefail
comm -12 <(printf 'alpha\nbeta\n') <(printf 'beta\ngamma\n')
