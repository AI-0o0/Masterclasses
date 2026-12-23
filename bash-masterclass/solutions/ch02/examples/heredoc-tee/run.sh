#!/usr/bin/env bash
# snippet: solutions/ch02/examples/heredoc-tee/run.sh
set -uo pipefail
tmp_dir=$(mktemp -d)
trap 'rm -rf -- "$tmp_dir"' EXIT
awk '$2 == "ERROR" { print $3 }' <<'LOGS' | tee "$tmp_dir/errors" | LC_ALL=C sort
2026-01-01 ERROR /api
2026-01-01 INFO /health
2026-01-02 ERROR /login
LOGS
printf 'saved=%s\n' "$(wc -l <"$tmp_dir/errors")"
