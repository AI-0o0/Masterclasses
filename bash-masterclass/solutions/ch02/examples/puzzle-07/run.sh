#!/usr/bin/env bash
# snippet: solutions/ch02/examples/puzzle-07/run.sh
set -uo pipefail
LC_ALL=C sort -u <(printf 'beta\nalpha\n')
