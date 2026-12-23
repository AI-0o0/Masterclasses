#!/usr/bin/env bash
# snippet: solutions/ch02/examples/puzzle-10/run.sh
set -uo pipefail
LC_ALL=C sort -u <(printf 'pear\napple\npear\n')
