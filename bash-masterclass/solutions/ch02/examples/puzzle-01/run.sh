#!/usr/bin/env bash
# snippet: solutions/ch02/examples/puzzle-01/run.sh
set -uo pipefail
tmp_dir=$(mktemp -d)
trap 'rm -rf -- "$tmp_dir"' EXIT
{
  printf 'A'
  printf 'B' >&2
} >"$tmp_dir/result" 2>&1
printf '%s\n' "$(cat -- "$tmp_dir/result")"
