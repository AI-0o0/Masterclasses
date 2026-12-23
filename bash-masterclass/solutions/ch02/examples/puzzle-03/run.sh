#!/usr/bin/env bash
# snippet: solutions/ch02/examples/puzzle-03/run.sh
set -uo pipefail
tmp_dir=$(mktemp -d)
trap 'rm -rf -- "$tmp_dir"' EXIT
exec 3>"$tmp_dir/log"
printf 'one\n' >&3
exec 3>&-
printf 'bytes=%s\n' "$(wc -c <"$tmp_dir/log")"
