#!/usr/bin/env bash
# snippet: solutions/ch02/examples/fd-basics/run.sh
set -uo pipefail

tmp_dir=$(mktemp -d)
trap 'rm -rf -- "$tmp_dir"' EXIT
exec 3>"$tmp_dir/audit.log"
printf 'visible\n'
printf 'audit-line\n' >&3
exec 3>&-
printf 'audit='
cat -- "$tmp_dir/audit.log"
